package gamevoices

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/livekit/protocol/auth"
	"go.laravel.com/ai"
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
	"app/services"
	"app/settings"
)

type VoiceInput struct {
	Audio *web.Upload `json:"audio"`
}

func (f *VoiceInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Audio, rule.Required, rule.File, rule.Max(10240)),
	)
}

func Token(r *web.Request) *web.Response {
	gameModel, err := model.FromRoute[models.Game](r)
	if err != nil {
		return web.Fail(err)
	}
	svc := services.From(r)
	if !svc.Voice.Enabled {
		return web.Invalid("voice", "Voice chat is disabled.")
	}
	if !svc.Voice.LiveKitReady() {
		return web.Invalid("voice", "Voice chat is not configured.")
	}
	if gameModel.Status.IsTerminal() {
		return web.Invalid("voice", "This game has ended.")
	}

	user := models.CurrentUser(r)
	seat, err := model.Query[models.Player]().
		WhereEq("game_id", gameModel.ID).
		WhereEq("user_id", user.ID).
		First(r)
	seated := err == nil
	if err != nil && !db.IsNotFound(err) {
		return web.Fail(err)
	}

	canPublish := seated && seat.IsHuman() && seat.IsAlive && gameModel.Phase == models.PhaseDayDiscussion
	canSubscribe := true
	canPublishData := false
	metadata, err := json.Marshal(map[string]any{
		"user_id":   user.ID,
		"player_id": seatID(seat, seated),
		"seated":    seated,
	})
	if err != nil {
		return web.Fail(err)
	}

	room := "game-" + gameModel.ID
	access := auth.NewAccessToken(svc.Voice.LiveKitAPIKey, svc.Voice.LiveKitAPISecret).
		SetIdentity("user-" + user.ID).
		SetName(user.Name).
		SetMetadata(string(metadata)).
		SetValidFor(2 * time.Hour).
		SetVideoGrant(&auth.VideoGrant{
			RoomJoin:       true,
			Room:           room,
			CanPublish:     &canPublish,
			CanSubscribe:   &canSubscribe,
			CanPublishData: &canPublishData,
		})
	token, err := access.ToJWT()
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"url":         svc.Voice.LiveKitURL,
		"token":       token,
		"room":        room,
		"can_publish": canPublish,
	})
}

func seatID(seat models.Player, seated bool) any {
	if !seated {
		return nil
	}
	return seat.ID
}

func Store(r *web.Request) *web.Response {
	gameModel, err := model.FromRoute[models.Game](r)
	if err != nil {
		return web.Fail(err)
	}
	svc := services.From(r)
	if !svc.Voice.Enabled {
		return web.Invalid("voice", "Voice input is disabled.")
	}
	form, err := r.Validate[VoiceInput]()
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
			return web.Invalid("voice", "You do not have a seat in this game.")
		}
		return web.Fail(err)
	}
	if gameModel.Status != models.StatusRunning || gameModel.Phase != models.PhaseDayDiscussion {
		return web.Invalid("voice", "Voice input is only available during day discussion.")
	}

	transcript, err := ai.TranscribeUpload(form.Audio).
		Language("en").
		Timeout(60 * time.Second).
		Run(r)
	if err != nil {
		return web.Fail(err)
	}
	text := transcript.Text
	if text == "" {
		return web.Invalid("voice", "I could not hear anything. Try again.")
	}

	if gameModel.SettingID == settings.StarterWerewolvesID && gameModel.DayState != nil {
		if err := actions.HowlNightSpeak(r, &gameModel, seat.ID, text); err != nil {
			return web.Invalid("voice", err.Error())
		}
		if err := actions.AdvanceAIKeeper(r, &gameModel); err != nil {
			return web.Fail(err)
		}
		return web.Back()
	}

	err = game.SubmitHumanAction(r, &gameModel, &seat, game.HumanAction{
		Type:      "discussion",
		Message:   text,
		Interrupt: true,
	})
	var actionErr *game.ActionError
	if errors.As(err, &actionErr) {
		return web.Invalid("voice", actionErr.Message)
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
