package feature_test

import (
	"encoding/base64"
	"encoding/json"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/aitest"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"
	"go.laravel.com/webtest"

	"app/actions"
	"app/database/factories"
	"app/jobs"
	"app/models"
	"app/tests"
)

func voiceEnv() laraveltest.Option {
	return laraveltest.Env(map[string]string{
		"VOICE_ENABLED":      "true",
		"LIVEKIT_URL":        "wss://voice.example.test",
		"LIVEKIT_API_KEY":    "test-key",
		"LIVEKIT_API_SECRET": "test-secret",
	})
}

func TestVoiceTokenEndpointGrantsRoomPermissions(t *testing.T) {
	client := tests.New(t, voiceEnv())
	owner := client.Create(factories.User)
	human := client.Create(factories.User, func(u *models.User) { u.Name = "Voice Player" })
	spectator := client.Create(factories.User)
	gameModel := client.Create(factories.Game.For(owner), func(g *models.Game) {
		g.Status = models.StatusRunning
		g.Phase = models.PhaseDayDiscussion
		g.Round = 1
	})
	client.Create(factories.Player.For(gameModel), func(p *models.Player) {
		p.Controller = models.PlayerControllerHuman
		p.UserID = &human.ID
		p.Provider = ""
		p.ModelName = ""
		p.Personality = ""
	})

	tokenFor := func(user *models.User) map[string]any {
		t.Helper()
		res := client.ActingAs(user).PostJSON("/games/"+gameModel.ID+"/voice-token", map[string]any{}).AssertOK()
		var body struct {
			URL        string `json:"url"`
			Token      string `json:"token"`
			Room       string `json:"room"`
			CanPublish bool   `json:"can_publish"`
		}
		if err := json.Unmarshal([]byte(res.Body), &body); err != nil {
			t.Fatal(err)
		}
		if body.URL != "wss://voice.example.test" || body.Room != "game-"+gameModel.ID || body.Token == "" {
			t.Fatalf("voice token response = %+v", body)
		}
		parts := strings.Split(body.Token, ".")
		if len(parts) != 3 {
			t.Fatalf("token = %q", body.Token)
		}
		payload, err := base64.RawURLEncoding.DecodeString(parts[1])
		if err != nil {
			t.Fatal(err)
		}
		var claims map[string]any
		if err := json.Unmarshal(payload, &claims); err != nil {
			t.Fatal(err)
		}
		return claims
	}

	seatedClaims := tokenFor(&human)
	if seatedClaims["sub"] != "user-"+human.ID {
		t.Fatalf("seated subject = %v", seatedClaims["sub"])
	}
	video, _ := seatedClaims["video"].(map[string]any)
	if video["room"] != "game-"+gameModel.ID || video["roomJoin"] != true || video["canPublish"] != true {
		t.Fatalf("seated video grant = %#v", video)
	}
	spectatorClaims := tokenFor(&spectator)
	spectatorVideo, _ := spectatorClaims["video"].(map[string]any)
	if spectatorVideo["canPublish"] != false || spectatorVideo["canSubscribe"] != true {
		t.Fatalf("spectator video grant = %#v", spectatorVideo)
	}
}

func TestPushToTalkTranscribesAndSubmitsHumanDiscussion(t *testing.T) {
	client := tests.New(t, voiceEnv(), laraveltest.FakeDisk("public"))
	owner := client.Create(factories.User)
	human := client.Create(factories.User)
	queued := queuetest.New(client)
	gameModel := client.Create(factories.Game.For(owner), func(g *models.Game) {
		g.Status = models.StatusRunning
		g.Phase = models.PhaseDayDiscussion
		g.Round = 1
		g.PhaseStep = 0
	})
	role := models.RoleVillager
	seat := client.Create(factories.Player.For(gameModel).State(factories.PlayerOrder(0)), func(p *models.Player) {
		p.Controller = models.PlayerControllerHuman
		p.UserID = &human.ID
		p.Role = &role
		p.Provider = ""
		p.ModelName = ""
		p.Personality = ""
	})
	client.Create(factories.Player.For(gameModel).State(factories.PlayerOrder(1)), func(p *models.Player) {
		p.Role = &role
	})
	planData := dbJSON(map[string]any{"opening_order": []string{seat.ID}, "total_budget": 4})
	plan := models.GameEvent{
		GameID:   gameModel.ID,
		Round:    1,
		Phase:    "day_discussion",
		Type:     "discussion_plan",
		Data:     &planData,
		IsPublic: false,
	}
	if err := model.Create(client.Context(), &plan); err != nil {
		t.Fatal(err)
	}

	fakeTranscriptions := aitest.FakeTranscriptions(client).
		Respond("I suspect Felix is the wolf.").
		PreventStray()

	client.ActingAs(&human).WithoutRedirects().Upload(
		"/games/"+gameModel.ID+"/voice",
		url.Values{},
		webtest.File{
			Field:   "audio",
			Name:    "speech.webm",
			Content: []byte("fake-audio-bytes"),
		},
	).AssertStatus(302)

	event, err := model.Query[models.GameEvent]().
		WhereEq("game_id", gameModel.ID).
		WhereEq("type", "discussion").
		WhereEq("actor_player_id", seat.ID).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if event.Values()["message"] != "I suspect Felix is the wolf." {
		t.Fatalf("discussion message = %v", event.Values()["message"])
	}
	fakeTranscriptions.AssertGenerated(func(req aitest.RecordedTranscription) bool {
		return req.Language == "en"
	})
	client.Refresh(&gameModel)
	if gameModel.PhaseStep != 1 {
		t.Fatalf("phase step = %d, want 1", gameModel.PhaseStep)
	}
	queued.AssertPushed(func(job queuetest.Job[jobs.RunCurrentPhase]) bool {
		return job.Job.GameID == gameModel.ID && job.Job.ExpectedPhaseStep == 1
	})
}

func dbJSON(value any) db.JSON[map[string]any] {
	return db.NewJSON(value.(map[string]any))
}

func TestPushToTalkTranscribesIntoHowlNightDiscussion(t *testing.T) {
	client := tests.New(t, voiceEnv(), laraveltest.FakeDisk("public"))
	owner := client.Create(factories.User)
	human := client.Create(factories.User)
	gameModel := client.Create(factories.Game.For(owner), func(g *models.Game) {
		g.SettingID = "starter-werewolves"
		g.SettingVersion = "1"
		g.RulesetVersion = "v1"
		g.KeeperMode = string(models.KeeperModeHuman)
		g.KeeperUserID = &owner.ID
	})
	var humanSeat models.Player
	for i := 0; i < 5; i++ {
		seat := client.Create(factories.Player.For(gameModel).State(factories.PlayerOrder(i)), func(p *models.Player) {
			p.Controller = models.PlayerControllerHuman
			p.Provider = ""
			p.ModelName = ""
			p.Personality = ""
		})
		if i == 0 {
			seat.UserID = &human.ID
			if err := model.Save(client.Context(), &seat); err != nil {
				t.Fatal(err)
			}
			humanSeat = seat
		}
	}
	roles := db.NewJSON([]string{"werewolf", "seer", "bodyguard", "tracker", "amnesiac"})
	gameModel.SetupRoles = &roles
	if err := model.Save(client.Context(), &gameModel); err != nil {
		t.Fatal(err)
	}
	state, err := actions.StartHowlNightGame(client.Context(), &gameModel)
	if err != nil {
		t.Fatal(err)
	}
	for {
		state, err = actions.LoadHowlNightGame(client.Context(), &gameModel)
		if err != nil {
			t.Fatal(err)
		}
		prompt := state.CurrentNightPrompt()
		if prompt == nil {
			break
		}
		target := ""
		if prompt.Role == "werewolf" {
			for _, candidate := range prompt.TargetIDs {
				if candidate != humanSeat.ID {
					target = candidate
					break
				}
			}
		} else if prompt.Role == "bodyguard" && prompt.PlayerID != humanSeat.ID {
			target = humanSeat.ID
		} else if len(prompt.TargetIDs) > 0 {
			target = prompt.TargetIDs[0]
		}
		if target == "" {
			if err := actions.SubmitHowlNightAction(client.Context(), &gameModel, prompt.PlayerID, "", true); err != nil {
				t.Fatal(err)
			}
		} else if err := actions.SubmitHowlNightAction(client.Context(), &gameModel, prompt.PlayerID, target, false); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := actions.ResolveHowlNightNight(client.Context(), &gameModel); err != nil {
		t.Fatal(err)
	}
	if err := actions.StartHowlNightDay(client.Context(), &gameModel); err != nil {
		t.Fatal(err)
	}

	aitest.FakeTranscriptions(client).Respond("I heard something in the night.").PreventStray()
	res := client.ActingAs(&human).WithoutRedirects().Upload(
		"/games/"+gameModel.ID+"/voice",
		url.Values{},
		webtest.File{Field: "audio", Name: "speech.webm", Content: []byte("fake-audio-bytes")},
	)
	res.AssertStatus(302).AssertValid("voice")

	client.Refresh(&gameModel)
	state, err = actions.LoadHowlNightGame(client.Context(), &gameModel)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, event := range state.Events {
		if event.Type == "discussion" && event.ActorID == humanSeat.ID && event.Message == "I heard something in the night." {
			found = true
		}
	}
	if !found {
		t.Fatalf("voice transcript should be recorded as a Howl Night discussion event: phase=%s humanAlive=%v events=%+v", state.Phase, func() bool {
			for _, player := range state.Players {
				if player.ID == humanSeat.ID {
					return player.Alive
				}
			}
			return false
		}(), state.Events)
	}
}
