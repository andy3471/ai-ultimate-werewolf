package game

import (
	"context"
	"fmt"
	"strings"

	"go.laravel.com/model"

	"app/models"
)

type Werewolf struct{ roleBase }

const werewolfNightActionPrompt = `IMPORTANT RULE: On Round/Night 1, werewolves do NOT kill anyone. The first werewolf kill starts on Round/Night 2.
You are a Werewolf. It is night time and you must choose a player to kill.
You know who the other werewolves are — coordinate with them to eliminate villagers strategically.
Choose a player who you think is dangerous to your team (e.g., the Seer or Doctor).
You cannot target another werewolf or yourself.`

func NewWerewolf() *Werewolf                            { return &Werewolf{roleBase{id: models.RoleWerewolf}} }
func (*Werewolf) Name() string                          { return "Werewolf" }
func (*Werewolf) Team() models.GameTeam                 { return models.TeamWerewolves }
func (*Werewolf) HasNightAction() bool                  { return true }
func (*Werewolf) NightActionPipelineOrder() (int, bool) { return 10, true }
func (*Werewolf) RequiresAllActorsBeforeResolve() bool  { return true }
func (*Werewolf) MaxPerGame() int                       { return 2 }

func (*Werewolf) NightActionPrompt() string {
	return werewolfNightActionPrompt
}

func (*Werewolf) BaseInstructions() string {
	return `You are a Werewolf in a game of Ultimate Werewolf. Your goal is to eliminate all villagers without being discovered.
IMPORTANT RULE: There is NO werewolf kill on Night 1. Werewolf kills begin on Night 2.
During the day, you must blend in with the villagers and deflect suspicion away from yourself and your fellow werewolves.
You can accuse others, defend yourself, and try to manipulate nominations and votes to eliminate villagers.
At night, you and your fellow werewolves coordinate to choose a victim to eliminate.
Remember: if the villagers discover you, they will nominate and vote to eliminate you.
The village uses a nomination → trial → vote system. Players nominate suspects, the most-nominated goes on trial, and a majority vote is needed to eliminate.`
}

func (*Werewolf) RulesPrompt() string {
	return "Werewolf (Werewolves team): Knows fellow werewolves. On Night 1 there is no kill. From Night 2 onward, werewolves choose a victim each night. Wins when werewolves equal or outnumber the village."
}

func (*Werewolf) SecretKnowledge(ctx context.Context, game *models.Game, player *models.Player) (string, error) {
	fellowWolves, err := model.Query[models.Player]().
		WhereEq("game_id", game.ID).
		WhereEq("role", string(models.RoleWerewolf)).
		WhereNe("id", player.ID).
		OrderBy("order").
		Get(ctx)
	if err != nil {
		return "", err
	}
	if len(fellowWolves) == 0 {
		return "", nil
	}

	wolfList := make([]string, 0, len(fellowWolves))
	for _, werewolf := range fellowWolves {
		wolfList = append(wolfList, fmt.Sprintf("%s (target_id: %d)", werewolf.Name, werewolf.Order+1))
	}

	return fmt.Sprintf("## Secret Knowledge\nYour fellow werewolf(s): %s. Coordinate to eliminate villagers without being discovered.", strings.Join(wolfList, ", ")), nil
}

func (*Werewolf) OnNightAction(ctx context.Context, execution *RoleExecutionContext) error {
	return performNightAction(ctx, execution, nightActionOptions{
		actionPrompt: werewolfNightActionPrompt,
		userPrompt:   "Choose your target for tonight.",
		eventType:    "werewolf_kill",
		excludeActor: true,
	})
}

func (*Werewolf) SkipNightPhase(game *models.Game) bool { return game.Round == 1 }

func (*Werewolf) ResolveNightPhase(ctx context.Context, game *models.Game) error {
	events, err := phaseEvents(ctx, game, "werewolf_kill")
	if err != nil {
		return err
	}
	if len(events) == 0 {
		return nil
	}

	counts := map[string]int{}
	order := []string{}
	for _, event := range events {
		if event.TargetPlayerID == nil {
			continue
		}
		id := *event.TargetPlayerID
		if counts[id] == 0 {
			order = append(order, id)
		}
		counts[id]++
	}
	if len(order) == 0 {
		return nil
	}
	finalTarget := order[0]
	for _, id := range order {
		if counts[id] > counts[finalTarget] {
			finalTarget = id
		}
	}

	_, err = model.Query[models.GameEvent]().
		WhereEq("game_id", game.ID).
		WhereEq("round", game.Round).
		WhereEq("phase", string(game.Phase)).
		WhereEq("type", "werewolf_kill").
		Update(ctx, map[string]any{"target_player_id": finalTarget})

	return err
}

func (*Werewolf) ReadNightResolutionContribution(ctx context.Context, game *models.Game, round int) (map[string]*string, error) {
	event, err := model.Query[models.GameEvent]().
		WhereEq("game_id", game.ID).
		WhereEq("round", round).
		WhereEq("type", "werewolf_kill").
		OrderBy("id").
		First(ctx)
	if err != nil {
		if isNotFound(err) {
			return map[string]*string{"kill_target": nil}, nil
		}
		return nil, err
	}

	return map[string]*string{"kill_target": event.TargetPlayerID}, nil
}

func (*Werewolf) StandardDeckCopies(playerCount int) int {
	switch {
	case playerCount <= 6:
		return 1
	case playerCount <= 11:
		return 2
	default:
		return 3
	}
}

func (*Werewolf) StandardDeckCompositionOrder() int { return 10 }
