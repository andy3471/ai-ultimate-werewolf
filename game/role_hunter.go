package game

import (
	"context"
	"fmt"
	"log/slog"

	"go.laravel.com/event"
	"go.laravel.com/model"

	"app/events"
	"app/models"
)

type Hunter struct{ roleBase }

func NewHunter() *Hunter              { return &Hunter{roleBase{id: models.RoleHunter}} }
func (*Hunter) Name() string          { return "Hunter" }
func (*Hunter) Team() models.GameTeam { return models.RoleHunter.Team() }

func (*Hunter) BaseInstructions() string {
	return `You are the Hunter in a game of Ultimate Werewolf. You are on the Village team.
Your goal is to identify and eliminate the werewolves through discussion and voting.

**Your special ability:** When you are eliminated (whether by werewolf attack at night or
by village vote during the day), you get to take one other player down with you.
You will choose someone to "shoot" with your dying action.

Strategy tips:
- Pay close attention to who seems suspicious — if you die, your revenge shot is powerful.
- You can reveal you are the Hunter to deter werewolves from targeting you (risky but effective).
- If you are on trial, reminding people you will shoot someone if eliminated can be persuasive.
- Your shot should ideally target someone you believe is a werewolf.
- The village uses a nomination → trial → vote system. Participate actively in discussions.`
}

func (*Hunter) RulesPrompt() string {
	return "Hunter (Village team): If eliminated (day or night), immediately shoots one player, eliminating them as well. Wins when all werewolves are eliminated."
}

func (*Hunter) PendingEliminationFollowUp(ctx context.Context, game *models.Game, eliminated *models.Player) (bool, error) {
	exists, err := hasEvent(ctx, game.ID, game.Round, string(game.Phase), "hunter_shot")
	if err != nil {
		return false, err
	}

	return !exists, nil
}

func (*Hunter) StandardDeckCopies(int) int        { return 1 }
func (*Hunter) StandardDeckCompositionOrder() int { return 40 }

func (*Hunter) OnElimination(ctx context.Context, game *models.Game, eliminated *models.Player, engine *Engine) error {
	if eliminated.IsHuman() {
		acted, err := hasEventForActor(ctx, game, eliminated.ID, "hunter_shot")
		if err != nil {
			return err
		}
		if !acted {
			engine.WaitFor(eliminated.ID, "hunter_shot")
		}
		return nil
	}
	contextText, err := engine.Context.BuildForPlayer(ctx, game, eliminated)
	if err != nil {
		return err
	}
	contextText += "\n\n## HUNTER'S REVENGE\nYou have been eliminated, but as the Hunter, you get to take one player down with you! Choose wisely — target who you believe is a werewolf."

	role := engine.Roles.mustGet(models.RoleHunter)
	result, err := executeNightActionAgent(ctx, role, eliminated, contextText, "You are the Hunter. Choose one alive player to shoot with your dying action. Pick who you believe is a werewolf.", "Choose a player to take down with you.")
	if err != nil {
		slog.WarnContext(ctx, "failed to process hunter revenge", "player_id", eliminated.ID, "error", err)
		return nil
	}

	targetID, err := engine.ResolveTargetID(ctx, game, result.TargetID, &eliminated.ID)
	if err != nil {
		return err
	}
	var target *models.Player
	if targetID != nil {
		target, err = findPlayer(ctx, *targetID)
		if err != nil {
			target = nil
		}
	}
	if target == nil || !target.IsAlive {
		return nil
	}

	target.IsAlive = false
	if err := model.Save(ctx, target); err != nil {
		return err
	}

	roleValue := roleName(target)
	hunterMessage := fmt.Sprintf("%s was the Hunter and shoots %s with their dying breath! %s was a %s.", eliminated.Name, target.Name, target.Name, roleValue)
	gameEvent, err := createEvent(ctx, game, string(game.Phase), "hunter_shot", &eliminated.ID, &target.ID, map[string]any{
		"thinking":         result.Thinking,
		"public_reasoning": sanitizePlayerNumberReferences(ctx, game, result.PublicReasoning),
		"message":          hunterMessage,
		"role_revealed":    roleValue,
	}, true)
	if err != nil {
		return err
	}
	if err := engine.Narration.GenerateAndAttachAudio(ctx, gameEvent, eliminated, hunterMessage); err != nil {
		return err
	}
	if refreshed, err := loadEvent(ctx, gameEvent.ID); err == nil {
		gameEvent = refreshed
	}
	if err := event.Dispatch(ctx, events.PlayerEliminated{
		GameID:   game.ID,
		Event:    gameEvent.ToData(),
		PlayerID: target.ID,
		Role:     roleValue,
	}); err != nil {
		slog.WarnContext(ctx, "broadcast player eliminated failed", "error", err)
	}
	engine.AddDelaySeconds(engine.Narration.ConsumeWaitDelaySeconds(ctx))

	return nil
}
