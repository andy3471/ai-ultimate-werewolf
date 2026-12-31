package gameactions

import (
	"errors"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/game"
	"app/jobs"
	"app/models"
	"app/settings"
)

type ActionRequest struct {
	Type     string `json:"type"`
	Message  string `json:"message"`
	TargetID string `json:"target_id"`
	Vote     string `json:"vote"`
	Pass     bool   `json:"pass"`
	Skip     bool   `json:"skip"`
}

func (f *ActionRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Type, rule.Required, rule.In("discussion", "speak", "nomination", "second", "defense", "vote", "cast_vote", "open_charge", "night_action", "dying_speech", "hunter_shot", "marksman_shot")),
		rule.Field(&f.Message, rule.Max(1000)),
		rule.Field(&f.Vote, rule.When(f.Vote != "", rule.In("yes", "no"))),
	)
}

func Store(r *web.Request) *web.Response {
	gameModel, err := model.FromRoute[models.Game](r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[ActionRequest]()
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	seat, err := model.Query[models.Player]().
		WhereEq("game_id", gameModel.ID).
		WhereEq("user_id", user.ID).
		First(r)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Invalid("action", "You do not have a seat in this game.")
		}
		return web.Fail(err)
	}

	if gameModel.SettingID == settings.StarterWerewolvesID && gameModel.DayState != nil {
		if err := actions.SubmitHowlNightPlayerAction(r, &gameModel, seat.ID, form.Type, form.Message, form.TargetID, form.Vote, form.Skip); err != nil {
			return web.Invalid("action", err.Error())
		}
		if err := actions.AdvanceAIKeeper(r, &gameModel); err != nil {
			return web.Fail(err)
		}
		if err := game.MarkGameViewer(r, gameModel.ID); err != nil {
			return web.Fail(err)
		}
		return web.Back()
	}

	err = game.SubmitHumanAction(r, &gameModel, &seat, game.HumanAction{
		Type:     form.Type,
		Message:  form.Message,
		TargetID: form.TargetID,
		Vote:     form.Vote,
		Pass:     form.Pass,
		Skip:     form.Skip,
	})
	var actionErr *game.ActionError
	if errors.As(err, &actionErr) {
		return web.Invalid("action", actionErr.Message)
	}
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Refresh(r, &gameModel); err != nil {
		return web.Fail(err)
	}
	if err := game.MarkGameViewer(r, gameModel.ID); err != nil {
		return web.Fail(err)
	}
	if _, err := queue.Dispatch(r, jobs.NewRunCurrentPhase(&gameModel)); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
