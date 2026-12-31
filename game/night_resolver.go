package game

import (
	"context"
	"fmt"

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
		result.Protected = findPlayerOrNil(ctx, *protectTargetID)
	}

	if killTargetID != nil {
		if protectTargetID != nil && *killTargetID == *protectTargetID {
			if err := appendDawnEvent(ctx, game, result, "bodyguard_save", killTargetID, map[string]any{
				"message": "The Bodyguard saved someone during the night!",
			}); err != nil {
				return nil, err
			}
		} else if killed := findPlayerOrNil(ctx, *killTargetID); killed != nil {
			killed.IsAlive = false
			if err := model.Save(ctx, killed); err != nil {
				return nil, err
			}
			result.Killed = killed
			roleValue := roleName(killed)
			message := fmt.Sprintf("%s was killed by the werewolves during the night. Their role is revealed: they were the %s.", killed.Name, roleValue)
			if err := appendDawnEvent(ctx, game, result, "death", &killed.ID, map[string]any{
				"message":       message,
				"role_revealed": roleValue,
			}); err != nil {
				return nil, err
			}
		}
	}

	if result.Killed == nil {
		message := "The village wakes up and everyone is alive!"
		if killTargetID == nil {
			message = "A peaceful night. No one was harmed."
		}
		if err := appendDawnEvent(ctx, game, result, "no_death", nil, map[string]any{"message": message}); err != nil {
			return nil, err
		}
	}

	return result, nil
}

func appendDawnEvent(ctx context.Context, game *models.Game, result *NightResult, eventType string, targetID *string, data map[string]any) error {
	eventModel, err := createEvent(ctx, game, "dawn", eventType, nil, targetID, data, true)
	if err != nil {
		return err
	}
	result.Events = append(result.Events, *eventModel)

	return nil
}
