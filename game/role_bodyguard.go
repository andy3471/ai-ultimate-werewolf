package game

import (
	"context"
	"fmt"

	"go.laravel.com/model"

	"app/models"
)

type Bodyguard struct{ roleBase }

const bodyguardNightActionPrompt = `You are the Bodyguard. It is night time and you may protect one player from being killed by the werewolves.
Choose a player you think the werewolves might target. If the werewolves target the player you protect, they will survive.
You may also choose to protect yourself.
IMPORTANT: You CANNOT protect the same player two nights in a row. If you protected someone last night, you must choose a different player tonight.`

func NewBodyguard() *Bodyguard                           { return &Bodyguard{roleBase{id: models.RoleBodyguard}} }
func (*Bodyguard) Name() string                          { return "Bodyguard" }
func (*Bodyguard) Team() models.GameTeam                 { return models.TeamVillage }
func (*Bodyguard) HasNightAction() bool                  { return true }
func (*Bodyguard) NightActionPipelineOrder() (int, bool) { return 30, true }

func (*Bodyguard) NightActionPrompt() string {
	return bodyguardNightActionPrompt
}

func (*Bodyguard) BaseInstructions() string {
	return `You are the Bodyguard in a game of Ultimate Werewolf. Your goal is to protect villagers from werewolf attacks.
Each night, you can choose one player to protect. If the werewolves target that player, they will survive.
CRITICAL RULE: You cannot protect the same player two consecutive nights. You must switch your protection each night.
During the day, be careful about revealing your role — if the werewolves know who you are, they may try to eliminate you.
Use your protection wisely: protect players who seem valuable to the village (like a suspected Seer).`
}

func (*Bodyguard) RulesPrompt() string {
	return "Bodyguard (Village team): Protects one player each night from werewolf kill. Cannot protect the same player on consecutive nights (self-protection allowed). Wins when all werewolves are eliminated."
}

func (*Bodyguard) OnNightAction(ctx context.Context, execution *RoleExecutionContext) error {
	guard := execution.Actor
	if guard == nil {
		return nil
	}

	lastProtected, err := lastProtectedPlayerID(ctx, execution.Game, guard)
	if err != nil {
		return err
	}

	contextSuffix := ""
	if lastProtected != nil {
		name := "Unknown"
		if lastPlayer, findErr := findPlayer(ctx, *lastProtected); findErr == nil {
			name = lastPlayer.Name
		}
		contextSuffix = fmt.Sprintf("\n\n## Bodyguard Restriction\nYou protected **%s** (ID: %s) last night. You CANNOT protect them again tonight. You must choose a different player.", name, *lastProtected)
	}

	return performNightAction(ctx, execution, nightActionOptions{
		actionPrompt:  bodyguardNightActionPrompt,
		userPrompt:    "Choose a player to protect tonight.",
		eventType:     "bodyguard_protect",
		contextSuffix: contextSuffix,
		adjustTargetID: func(targetID *string) (*string, error) {
			if targetID == nil || lastProtected == nil || *targetID != *lastProtected {
				return targetID, nil
			}
			fallback, err := model.Query[models.Player]().
				WhereEq("game_id", execution.Game.ID).
				WhereEq("is_alive", true).
				WhereNe("id", *lastProtected).
				InRandomOrder().
				First(ctx)
			if err != nil {
				return nil, nil
			}
			return &fallback.ID, nil
		},
	})
}

func lastProtectedPlayerID(ctx context.Context, game *models.Game, guard *models.Player) (*string, error) {
	lastEvent, err := model.Query[models.GameEvent]().
		WhereEq("game_id", game.ID).
		WhereEq("type", "bodyguard_protect").
		WhereEq("actor_player_id", guard.ID).
		WhereEq("round", game.Round-1).
		OrderBy("id").
		First(ctx)
	if err != nil {
		if isNotFound(err) {
			return nil, nil
		}
		return nil, err
	}

	return lastEvent.TargetPlayerID, nil
}

func (*Bodyguard) SkipNightPhase(game *models.Game) bool { return game.Round == 1 }

func (*Bodyguard) ReadNightResolutionContribution(ctx context.Context, game *models.Game, round int) (map[string]*string, error) {
	event, err := model.Query[models.GameEvent]().
		WhereEq("game_id", game.ID).
		WhereEq("round", round).
		WhereEq("type", "bodyguard_protect").
		OrderBy("id").
		First(ctx)
	if err != nil {
		if isNotFound(err) {
			return map[string]*string{"protect_target": nil}, nil
		}
		return nil, err
	}

	return map[string]*string{"protect_target": event.TargetPlayerID}, nil
}

func (*Bodyguard) StandardDeckCopies(int) int        { return 1 }
func (*Bodyguard) StandardDeckCompositionOrder() int { return 30 }
