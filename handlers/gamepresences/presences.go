package gamepresences

import (
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/web"

	"app/game"
	"app/jobs"
	"app/models"
	"app/services"
)

func Store(r *web.Request) *web.Response {
	gameModel, err := model.FromRoute[models.Game](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := game.MarkGameViewer(r, gameModel.ID); err != nil {
		return web.Fail(err)
	}

	if services.From(r).AutoPauseGames && gameModel.Status == models.StatusRunning && !gameModel.Status.IsTerminal() {
		paused, err := game.GameIsPaused(r, gameModel.ID)
		if err != nil {
			return web.Fail(err)
		}
		if paused {
			if err := game.ClearGamePaused(r, gameModel.ID); err != nil {
				return web.Fail(err)
			}
			if _, err := queue.Dispatch(r, jobs.RunCurrentPhase{
				GameID:            gameModel.ID,
				ExpectedRound:     gameModel.Round,
				ExpectedPhase:     string(gameModel.Phase),
				ExpectedPhaseStep: gameModel.PhaseStep,
			}); err != nil {
				return web.Fail(err)
			}
		}
	}

	return web.JSON(map[string]any{"ok": true})
}

func Destroy(r *web.Request) *web.Response {
	gameModel, err := model.FromRoute[models.Game](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := game.ClearGameViewer(r, gameModel.ID); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"ok": true})
}
