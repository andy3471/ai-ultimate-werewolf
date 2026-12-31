package game

import (
	"context"
	"fmt"
	"strings"

	"go.laravel.com/model"

	"app/models"
)

type Seer struct{ roleBase }

const seerNightActionPrompt = `You are the Seer. It is night time and you may investigate one player to learn their true allegiance.
Choose a player you are suspicious of. You will learn whether they are a Werewolf or a Villager (aligned with the village).
Use this information wisely during the day — but be careful about revealing yourself, or the werewolves will target you.
Important: Do NOT infer role from model/provider/name metadata. Those are not game signals.
If evidence is weak (especially on night 1), make an uncertainty-aware pick rather than overconfident certainty.`

func NewSeer() *Seer                                { return &Seer{roleBase{id: models.RoleSeer}} }
func (*Seer) Name() string                          { return "Seer" }
func (*Seer) Team() models.GameTeam                 { return models.TeamVillage }
func (*Seer) HasNightAction() bool                  { return true }
func (*Seer) NightActionPipelineOrder() (int, bool) { return 20, true }

func (*Seer) NightActionPrompt() string {
	return seerNightActionPrompt
}

func (*Seer) BaseInstructions() string {
	return `You are the Seer in a game of Ultimate Werewolf. Your goal is to identify the werewolves and help the village eliminate them.
Each night, you can investigate one player to learn their true allegiance (Werewolf or Village).
During the day, you must decide how to use this information. You can share it openly, hint at it subtly,
or keep it secret to avoid being targeted by the werewolves. Balance information sharing with self-preservation.
The village uses a nomination → trial → vote system. Help guide nominations toward confirmed werewolves.
Never treat a player's model name, provider name, or formatting style as evidence of role alignment.`
}

func (*Seer) RulesPrompt() string {
	return "Seer (Village team): Investigates one player each night and learns whether they are Werewolves-aligned or Village-aligned. Wins when all werewolves are eliminated."
}

func (*Seer) DescribeNightResult(ctx context.Context, actor, target *models.Player, game *models.Game) (string, bool) {
	if target == nil {
		return "", false
	}

	result, ok := investigationResult(target, NewRoleRegistry())
	if !ok {
		return "", false
	}

	return result, true
}

func (*Seer) SecretKnowledge(ctx context.Context, game *models.Game, player *models.Player) (string, error) {
	events, err := model.Query[models.GameEvent]().
		WhereEq("game_id", game.ID).
		WhereEq("actor_player_id", player.ID).
		WhereEq("type", "seer_investigate").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return "", err
	}
	if len(events) == 0 {
		return "", nil
	}

	lines := []string{"## Your Investigation Results"}
	for _, event := range events {
		result := stringData(event.Values(), "result")
		if result == "" {
			result = "Unknown"
		}
		lines = append(lines, fmt.Sprintf("- Round %d: %s", event.Round, result))
	}

	return strings.Join(lines, "\n"), nil
}

func (*Seer) OnNightAction(ctx context.Context, execution *RoleExecutionContext) error {
	return performNightAction(ctx, execution, nightActionOptions{
		actionPrompt: seerNightActionPrompt,
		userPrompt:   "Choose a player to investigate.",
		eventType:    "seer_investigate",
		excludeActor: true,
		buildExtraData: func(targetID *string, actor *models.Player, nightResult agentsNightResult) (map[string]any, error) {
			var target *models.Player
			if targetID != nil {
				found, err := findPlayer(ctx, *targetID)
				if err == nil {
					target = found
				}
			}

			verdict := "The investigation revealed nothing."
			if target != nil {
				if result, ok := investigationResult(target, execution.Engine.Roles); ok {
					verdict = result
				}
			}

			return map[string]any{
				"result":              verdict,
				"requested_target_id": nightResult.TargetID,
				"resolved_target_id":  targetIDValue(targetID),
			}, nil
		},
	})
}

func investigationResult(target *models.Player, roles *RoleRegistry) (string, bool) {
	if target == nil || target.Role == nil {
		return "", false
	}
	role, err := roles.Get(*target.Role)
	if err != nil {
		return "", false
	}

	alignment := "Village"
	if role.Team() == models.TeamWerewolves {
		alignment = "Werewolves"
	}

	return fmt.Sprintf("%s is aligned with the %s.", target.Name, alignment), true
}

func (*Seer) StandardDeckCopies(int) int        { return 1 }
func (*Seer) StandardDeckCompositionOrder() int { return 20 }
