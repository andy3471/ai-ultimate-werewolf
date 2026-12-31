package feature_test

import (
	"encoding/json"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/settings"
	"app/tests"
)

type keeperPromptResponse struct {
	PlayerID  string   `json:"player_id"`
	Role      string   `json:"role"`
	TargetIDs []string `json:"target_ids"`
}

type keeperActionResponse struct {
	CurrentPrompt *keeperPromptResponse `json:"current_prompt"`
}

func TestKeeperConsoleSetupStartAndActions(t *testing.T) {
	client := tests.New(t)
	fakeHowlAI(client)
	owner := client.Create(factories.User)
	other := client.Create(factories.User)
	gameModel := client.Create(factories.Game.For(owner), func(g *models.Game) {
		g.SettingID = settings.StarterWerewolvesID
		g.SettingVersion = "1"
		g.RulesetVersion = "v1"
		g.KeeperMode = string(models.KeeperModeHuman)
		g.KeeperUserID = &owner.ID
		g.Status = models.StatusPending
		g.Phase = models.PhaseLobby
	})
	for i := 0; i < 5; i++ {
		client.Create(factories.Player.For(gameModel).State(factories.PlayerOrder(i)))
	}

	validRoles := []string{
		string(settings.RoleWerewolf),
		string(settings.RoleSeer),
		string(settings.RoleBodyguard),
		string(settings.RoleMedium),
		string(settings.RoleAmnesiac),
	}
	// Non-keepers cannot use keeper endpoints.
	client.ActingAs(&other).PostJSON("/api/games/"+gameModel.ID+"/keeper/setup", map[string]any{"roles": validRoles}).AssertForbidden()
	client.ActingAs(&other).Get("/api/games/" + gameModel.ID + "/keeper").AssertForbidden()

	// Invalid casts are rejected by the Setting validator.
	invalidRoles := []string{"seer", "bodyguard", "tracker", "medium", "villager"}
	client.ActingAs(&owner).PostJSON("/api/games/"+gameModel.ID+"/keeper/setup", map[string]any{"roles": invalidRoles}).
		AssertStatus(422).
		AssertInvalid("roles")

	client.ActingAs(&owner).PostJSON("/api/games/"+gameModel.ID+"/keeper/setup", map[string]any{"roles": validRoles}).AssertOK()
	client.Refresh(&gameModel)
	if gameModel.SetupRoles == nil || len(gameModel.SetupRoles.V) != 5 {
		t.Fatalf("setup roles = %+v", gameModel.SetupRoles)
	}

	// Keeper console is unavailable before start, then exposes the wake prompt.
	client.ActingAs(&owner).Get("/api/games/"+gameModel.ID+"/keeper").
		AssertOK().
		AssertJSONPath("started", false)
	client.ActingAs(&owner).WithoutRedirects().Post("/games/"+gameModel.ID+"/start", nil).AssertStatus(302)
	client.Refresh(&gameModel)
	if gameModel.Status != models.StatusRunning || gameModel.Phase != models.PhaseNight || gameModel.DayState == nil {
		t.Fatalf("started game = status:%s phase:%s", gameModel.Status, gameModel.Phase)
	}

	// Walk the night prompts using the Keeper action endpoint.
	for steps := 0; steps < 10; steps++ {
		res := client.ActingAs(&owner).Get("/api/games/" + gameModel.ID + "/keeper").AssertOK()
		var state struct {
			Started       bool                  `json:"started"`
			CurrentPrompt *keeperPromptResponse `json:"current_prompt"`
		}
		if err := json.Unmarshal([]byte(res.Body), &state); err != nil {
			t.Fatal(err)
		}
		if !state.Started {
			t.Fatal("expected started game")
		}
		if state.CurrentPrompt == nil {
			break
		}
		payload := map[string]any{
			"type":      "night_action",
			"player_id": state.CurrentPrompt.PlayerID,
		}
		if len(state.CurrentPrompt.TargetIDs) == 0 {
			payload["skip"] = true
		} else {
			payload["target_id"] = state.CurrentPrompt.TargetIDs[0]
		}
		client.ActingAs(&owner).PostJSON("/api/games/"+gameModel.ID+"/keeper/actions", payload).AssertOK()
	}
	res := client.ActingAs(&owner).PostJSON("/api/games/"+gameModel.ID+"/keeper/actions", map[string]any{
		"type": "resolve_night",
	}).AssertOK()
	var resolved keeperActionResponse
	if err := json.Unmarshal([]byte(res.Body), &resolved); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&owner).PostJSON("/api/games/"+gameModel.ID+"/keeper/actions", map[string]any{
		"type": "start_day",
	}).AssertOK()
	client.ActingAs(&owner).PostJSON("/api/games/"+gameModel.ID+"/keeper/actions", map[string]any{
		"type": "keeper_say",
		"text": "Welcome to Howl Night. Speak freely.",
	}).AssertOK()
	client.Refresh(&gameModel)
	if gameModel.Phase != models.PhaseDayDiscussion {
		t.Fatalf("phase = %s, want day", gameModel.Phase)
	}
	state, err := actions.LoadHowlNightGame(client.Context(), &gameModel)
	if err != nil {
		t.Fatal(err)
	}
	foundKeeperSay := false
	for _, event := range state.Events {
		if event.Type == "keeper_say" && event.Message == "Welcome to Howl Night. Speak freely." {
			foundKeeperSay = true
		}
	}
	if !foundKeeperSay {
		t.Fatal("keeper talk should be stored in the Howl Night event log")
	}
	if err := model.Save(client.Context(), &gameModel); err != nil {
		t.Fatal(err)
	}
}

func TestKeeperStepsAIWakeOneByOne(t *testing.T) {
	client := tests.New(t)
	fakeHowlAI(client)
	owner := client.Create(factories.User)
	gameModel := client.Create(factories.Game.For(owner), func(g *models.Game) {
		g.SettingID = settings.StarterWerewolvesID
		g.KeeperMode = string(models.KeeperModeHuman)
		g.KeeperUserID = &owner.ID
	})
	for i := 0; i < 5; i++ {
		client.Create(factories.Player.For(gameModel).State(factories.PlayerOrder(i)))
	}
	roles := []string{"werewolf", "seer", "bodyguard", "brewer", "outcast"}
	rolesJSON := db.NewJSON(roles)
	gameModel.SetupRoles = &rolesJSON
	if err := model.Save(client.Context(), &gameModel); err != nil {
		t.Fatal(err)
	}
	state, err := actions.StartHowlNightGame(client.Context(), &gameModel)
	if err != nil {
		t.Fatal(err)
	}
	if state.CurrentNightPrompt() == nil {
		t.Fatal("human Keeper should start on the first wake prompt, not auto-resolved")
	}
	first := state.CurrentNightPrompt()
	client.ActingAs(&owner).PostJSON("/api/games/"+gameModel.ID+"/keeper/actions", map[string]any{
		"type": "resolve_ai_prompt",
	}).AssertOK()
	client.Refresh(&gameModel)
	next, err := actions.LoadHowlNightGame(client.Context(), &gameModel)
	if err != nil {
		t.Fatal(err)
	}
	if next.CurrentNightPrompt() == nil || next.CurrentNightPrompt().PlayerID == first.PlayerID {
		t.Fatal("resolve_ai_prompt should advance to the next wake prompt")
	}
	if len(next.KeeperEvents()) == 0 {
		t.Fatal("Keeper log should record the wake and chosen target")
	}
}
