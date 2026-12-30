package game

import (
	"context"

	"go.laravel.com/model"

	"app/models"
)

type NightResult struct {
	Killed    *models.Player
	Protected *models.Player
	Events    []models.GameEvent
}

type NightResolver struct {
	roles *RoleRegistry
}

func NewNightResolver(roles *RoleRegistry) *NightResolver {
	return &NightResolver{roles: roles}
}

func (r *NightResolver) Resolve(ctx context.Context, game *models.Game) (*NightResult, error) {
	round := game.Round
	var killTargetID *string
	var protectTargetID *string

	for _, role := range r.roles.All() {
		contribution, err := role.ReadNightResolutionContribution(ctx, game, round)
		if err != nil {
			return nil, err
		}
		if value, ok := contribution["kill_target"]; ok && value != nil {
			killTargetID = value
		}
		if value, ok := contribution["protect_target"]; ok && value != nil {
			protectTargetID = value
		}
	}

	result := &NightResult{}
	if protectTargetID != nil {
		if player, err := findPlayer(ctx, *protectTargetID); err == nil {
			result.Protected = player
		}
	}

	targetID := killTargetID
	protectedID := protectTargetID
	if targetID != nil {
		if protectedID != nil && *targetID == *protectedID {
			eventModel, err := createEvent(ctx, game, "dawn", "bodyguard_save", nil, targetID, map[string]any{
				"message": "The Bodyguard saved someone during the night!",
			}, true)
			if err != nil {
				return nil, err
			}
			result.Events = append(result.Events, *eventModel)
		} else {
			killed, err := findPlayer(ctx, *targetID)
			if err == nil {
				killed.IsAlive = false
				if err := model.Save(ctx, killed); err != nil {
					return nil, err
				}
				result.Killed = killed
				roleValue := ""
				if killed.Role != nil {
					roleValue = string(*killed.Role)
				}
				message := killed.Name + " was killed by the werewolves during the night. Their role is revealed: they were the " + roleValue + "."
				eventModel, err := createEvent(ctx, game, "dawn", "death", nil, &killed.ID, map[string]any{
					"message":       message,
					"role_revealed": roleValue,
				}, true)
				if err != nil {
					return nil, err
				}
				result.Events = append(result.Events, *eventModel)
			}
		}
	}

	if result.Killed == nil && targetID != nil {
		eventModel, err := createEvent(ctx, game, "dawn", "no_death", nil, nil, map[string]any{
			"message": "The village wakes up and everyone is alive!",
		}, true)
		if err != nil {
			return nil, err
		}
		result.Events = append(result.Events, *eventModel)
	} else if targetID == nil {
		eventModel, err := createEvent(ctx, game, "dawn", "no_death", nil, nil, map[string]any{
			"message": "A peaceful night. No one was harmed.",
		}, true)
		if err != nil {
			return nil, err
		}
		result.Events = append(result.Events, *eventModel)
	}

	return result, nil
}
