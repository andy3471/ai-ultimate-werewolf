package game

import (
	"context"
	"log/slog"

	"go.laravel.com/event"
	"go.laravel.com/model"

	"app/events"
	"app/models"
)

type WinConditionResolver struct {
	roles *RoleRegistry
}

func NewWinConditionResolver(roles *RoleRegistry) *WinConditionResolver {
	return &WinConditionResolver{roles: roles}
}

func (r *WinConditionResolver) Resolve(ctx context.Context, game *models.Game, eliminatedByVillage *models.Player) (bool, error) {
	if err := refreshGame(ctx, game); err != nil {
		return false, err
	}

	if eliminatedByVillage != nil && eliminatedByVillage.Role != nil {
		role, err := r.roles.Get(*eliminatedByVillage.Role)
		if err != nil {
			return false, err
		}
		if outcome := role.VillageEliminationWinOutcome(game, eliminatedByVillage); outcome != nil {
			if err := r.finalizeGame(ctx, game, outcome.Team, outcome.Message); err != nil {
				return false, err
			}
			if err := event.Dispatch(ctx, events.GameEnded{
				GameID:  game.ID,
				Winner:  string(outcome.Team),
				Message: outcome.BroadcastMessage,
			}); err != nil {
				slog.WarnContext(ctx, "game ended broadcast failed", "error", err)
			}
			return true, nil
		}
	}

	alive, err := alivePlayers(ctx, game.ID)
	if err != nil {
		return false, err
	}
	werewolvesAlive := 0
	villagersAlive := 0
	for _, player := range alive {
		if player.Role == nil {
			continue
		}
		role, err := r.roles.Get(*player.Role)
		if err != nil {
			continue
		}
		if role.Team() == models.TeamWerewolves {
			werewolvesAlive++
		} else {
			villagersAlive++
		}
	}

	if werewolvesAlive == 0 {
		message := "All werewolves have been eliminated! The village wins!"
		if err := r.finalizeGame(ctx, game, models.TeamVillage, message); err != nil {
			return false, err
		}
		if err := event.Dispatch(ctx, events.GameEnded{GameID: game.ID, Winner: string(models.TeamVillage), Message: message}); err != nil {
			slog.WarnContext(ctx, "game ended broadcast failed", "error", err)
		}
		return true, nil
	}

	if werewolvesAlive >= villagersAlive {
		message := "The werewolves have taken over the village! Werewolves win!"
		if err := r.finalizeGame(ctx, game, models.TeamWerewolves, message); err != nil {
			return false, err
		}
		if err := event.Dispatch(ctx, events.GameEnded{GameID: game.ID, Winner: string(models.TeamWerewolves), Message: message}); err != nil {
			slog.WarnContext(ctx, "game ended broadcast failed", "error", err)
		}
		return true, nil
	}

	return false, nil
}

func (r *WinConditionResolver) finalizeGame(ctx context.Context, game *models.Game, winner models.GameTeam, message string) error {
	game.Winner = &winner
	game.PhaseStep = 0
	game.Phase = models.PhaseGameOver
	game.Status = models.StatusFinished
	if err := model.Save(ctx, game); err != nil {
		return err
	}

	_, err := createEvent(ctx, game, "game_over", "game_end", nil, nil, map[string]any{
		"winner":  string(winner),
		"message": message,
	}, true)

	return err
}
