package gamekeeper

import (
	"fmt"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/settings"
)

type SetupRequest struct {
	Roles []string `json:"roles"`
}

func (f *SetupRequest) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Roles, rule.Required))
}

type ActionRequest struct {
	Type      string `json:"type"`
	PlayerID  string `json:"player_id"`
	TargetID  string `json:"target_id"`
	AccuserID string `json:"accuser_id"`
	AccusedID string `json:"accused_id"`
	VoterID   string `json:"voter_id"`
	Text      string `json:"text"`
	Vote      string `json:"vote"`
	Skip      bool   `json:"skip"`
}

func (f *ActionRequest) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Type, rule.Required))
}

func Show(r *web.Request) *web.Response {
	gameModel, err := loadManagerGame(r)
	if err != nil {
		return web.Fail(err)
	}
	if gameModel.DayState == nil {
		return web.JSON(map[string]any{
			"started":     false,
			"setup_roles": gameModel.SetupRoles,
		})
	}
	state, err := actions.LoadHowlNightGame(r, &gameModel)
	if err != nil {
		return web.Invalid("keeper", err.Error())
	}
	return web.JSON(map[string]any{
		"started":        true,
		"state":          state.ViewerSnapshot("", true),
		"current_prompt": state.CurrentNightPrompt(),
	})
}

func Setup(r *web.Request) *web.Response {
	gameModel, err := loadManagerGame(r)
	if err != nil {
		return web.Fail(err)
	}
	if gameModel.Status != models.StatusPending || gameModel.Phase != models.PhaseLobby {
		return web.Invalid("setup", "The cast can only be chosen in the lobby.")
	}
	form, err := r.Validate[SetupRequest]()
	if err != nil {
		return web.Fail(err)
	}
	players, err := model.Query[models.Player]().WhereEq("game_id", gameModel.ID).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	setting, _ := settings.Get(settings.StarterWerewolvesID)
	if len(form.Roles) != len(players) {
		return web.Invalid("roles", fmt.Sprintf("Choose exactly %d roles for %d players.", len(players), len(players)))
	}
	roleIDs := make([]settings.RoleID, 0, len(form.Roles))
	for _, raw := range form.Roles {
		roleIDs = append(roleIDs, settings.RoleID(raw))
	}
	if err := setting.ValidateSetup(roleIDs); err != nil {
		return web.Invalid("roles", err.Error())
	}
	roles := db.NewJSON(form.Roles)
	gameModel.SetupRoles = &roles
	if err := model.Save(r, &gameModel); err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"setup_roles": form.Roles})
}

func Action(r *web.Request) *web.Response {
	gameModel, err := loadManagerGame(r)
	if err != nil {
		return web.Fail(err)
	}
	if gameModel.Status != models.StatusRunning || gameModel.DayState == nil {
		return web.Invalid("keeper", "The Howl Night game is not running.")
	}
	form, err := r.Validate[ActionRequest]()
	if err != nil {
		return web.Fail(err)
	}

	var result any
	switch form.Type {
	case "night_action":
		err = actions.SubmitHowlNightAction(r, &gameModel, form.PlayerID, form.TargetID, form.Skip)
	case "resolve_ai_prompt":
		err = actions.ResolveAIHowlNightPrompt(r, &gameModel)
	case "resolve_ai_hunter":
		err = actions.ResolveAIHowlNightHunter(r, &gameModel)
	case "resolve_night":
		result, err = actions.ResolveHowlNightNight(r, &gameModel)
	case "start_day":
		err = actions.StartHowlNightDay(r, &gameModel)
	case "end_day":
		err = actions.EndHowlNightDay(r, &gameModel)
	case "speak":
		err = actions.HowlNightSpeak(r, &gameModel, form.PlayerID, form.Text)
	case "keeper_say":
		err = actions.HowlNightKeeperSpeak(r, &gameModel, form.Text)
	case "open_charge":
		err = actions.OpenHowlNightCharge(r, &gameModel, form.AccuserID, form.AccusedID)
	case "cast_vote":
		if form.Vote != "yes" && form.Vote != "no" {
			return web.Invalid("vote", "Vote must be yes or no.")
		}
		err = actions.CastHowlNightVote(r, &gameModel, form.VoterID, form.Vote == "yes")
	case "resolve_charge":
		result, err = actions.ResolveHowlNightCharge(r, &gameModel)
	case "hunter_shot":
		err = actions.ResolveHowlNightHunterShot(r, &gameModel, form.TargetID)
	default:
		return web.Invalid("type", "Unknown keeper action.")
	}
	if err != nil {
		return web.Invalid("keeper", err.Error())
	}
	if err := actions.AdvanceAIKeeper(r, &gameModel); err != nil {
		return web.Fail(err)
	}

	state, err := actions.LoadHowlNightGame(r, &gameModel)
	if err != nil {
		return web.Fail(err)
	}
	response := map[string]any{
		"state":          state.ViewerSnapshot("", true),
		"current_prompt": state.CurrentNightPrompt(),
	}
	if result != nil {
		response["result"] = result
	}
	return web.JSON(response)
}

func loadManagerGame(r *web.Request) (models.Game, error) {
	gameModel, err := model.FromRoute[models.Game](r)
	if err != nil {
		return models.Game{}, err
	}
	if err := auth.Authorize(r, models.KeepGame(&gameModel)); err != nil {
		return models.Game{}, err
	}
	if gameModel.SettingID != settings.StarterWerewolvesID {
		return models.Game{}, web.Errorf(http.StatusUnprocessableEntity, "This game does not use the Howl Night Setting.")
	}
	return gameModel, nil
}
