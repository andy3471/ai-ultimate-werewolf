package feature_test

import (
	"testing"

	"go.laravel.com/aitest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/agents"
	"app/database/factories"
	"app/game"
	"app/models"
	"app/tests"
)

func makeGame(client interface{}, t *testing.T) models.Game {
	t.Helper()
	return models.Game{}
}

func TestGameReference(t *testing.T) {
	game := models.Game{ID: "01a1a673-19f7-72ea-9f12-cb616bd9dd39"}
	if game.Reference() != "01a1a673" {
		t.Fatalf("reference = %q", game.Reference())
	}
	if game.DisplayName() == "" {
		t.Fatal("expected a fallback display name")
	}
	game.Name = "Moonlit Hollow"
	if game.DisplayName() != "Moonlit Hollow" {
		t.Fatalf("display name = %q", game.DisplayName())
	}
}

func TestRunStepReturnsProviderErrorInsteadOfContinuing(t *testing.T) {
	client := tests.New(t)
	gameModel := client.Create(factories.Game, func(g *models.Game) {
		g.Status = models.StatusRunning
		g.Phase = models.PhaseDayDiscussion
		g.Round = 1
		g.PhaseStep = 0
	})
	createPlayer(client, gameModel, models.RoleVillager, 0)
	aitest.New(client).PreventStrayPrompts()

	engine := game.NewEngine()
	if _, err := engine.RunStep(client.Context(), &gameModel); err == nil {
		t.Fatal("expected provider error from RunStep")
	}

	count, err := model.Query[models.GameEvent]().
		WhereEq("game_id", gameModel.ID).
		WhereEq("type", "error").
		Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("error events = %d, want 1", count)
	}
}

func TestNightOneSkipsWerewolfAndBodyguard(t *testing.T) {
	client := tests.New(t)
	gameModel := client.Create(factories.Game, func(g *models.Game) {
		g.Status = models.StatusRunning
		g.Phase = models.PhaseNight
		g.Round = 1
		g.PhaseStep = 0
	})

	engine := game.NewEngine()
	delay, err := engine.RunStep(client.Context(), &gameModel)
	if err != nil {
		t.Fatal(err)
	}
	if delay < 2 {
		t.Fatalf("expected delay >= 2, got %d", delay)
	}
	client.Refresh(&gameModel)
	if gameModel.Phase != models.PhaseDawn {
		t.Fatalf("phase = %s, want dawn", gameModel.Phase)
	}
	for _, eventType := range []string{"werewolf_kill", "bodyguard_protect"} {
		count, err := model.Query[models.GameEvent]().WhereEq("game_id", gameModel.ID).WhereEq("type", eventType).Count(client.Context())
		if err != nil {
			t.Fatal(err)
		}
		if count != 0 {
			t.Fatalf("expected no %s events, got %d", eventType, count)
		}
	}
}

func TestNightRolePipelineCreatesEvents(t *testing.T) {
	client := tests.New(t)
	gameModel := client.Create(factories.Game, func(g *models.Game) {
		g.Status = models.StatusRunning
		g.Phase = models.PhaseNight
		g.Round = 2
		g.PhaseStep = 0
	})
	wolf := createPlayer(client, gameModel, models.RoleWerewolf, 0)
	createPlayer(client, gameModel, models.RoleVillager, 1)
	createPlayer(client, gameModel, models.RoleSeer, 2)
	createPlayer(client, gameModel, models.RoleBodyguard, 3)

	fake := aitest.New(client).PreventStrayPrompts()
	fake.Respond(
		aitest.Structured(agents.NightActionResult{Thinking: "wolf", TargetID: 2, PublicReasoning: "suspicious"}),
		aitest.Structured(agents.NightActionResult{Thinking: "seer", TargetID: 2, PublicReasoning: "investigate"}),
		aitest.Structured(agents.NightActionResult{Thinking: "guard", TargetID: 2, PublicReasoning: "protect"}),
	)

	engine := game.NewEngine()
	steps := 0
	for gameModel.Phase == models.PhaseNight && steps < 10 {
		if _, err := engine.RunStep(client.Context(), &gameModel); err != nil {
			t.Fatal(err)
		}
		client.Refresh(&gameModel)
		steps++
	}
	if gameModel.Phase != models.PhaseDawn {
		t.Fatalf("phase = %s, want dawn after %d steps", gameModel.Phase, steps)
	}

	events, err := model.Query[models.GameEvent]().WhereEq("game_id", gameModel.ID).OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	byType := map[string]models.GameEvent{}
	for _, event := range events {
		byType[event.Type] = event
	}
	for _, eventType := range []string{"werewolf_kill", "seer_investigate", "bodyguard_protect"} {
		event, ok := byType[eventType]
		if !ok {
			t.Fatalf("missing event %s", eventType)
		}
		if _, ok := event.Values()["thinking"]; !ok {
			t.Fatalf("%s missing thinking", eventType)
		}
		if _, ok := event.Values()["public_reasoning"]; !ok {
			t.Fatalf("%s missing public_reasoning", eventType)
		}
	}
	if byType["werewolf_kill"].ActorPlayerID == nil || *byType["werewolf_kill"].ActorPlayerID != wolf.ID {
		t.Fatal("werewolf event actor mismatch")
	}
	if byType["seer_investigate"].TargetPlayerID != nil && byType["seer_investigate"].ActorPlayerID != nil && *byType["seer_investigate"].TargetPlayerID == *byType["seer_investigate"].ActorPlayerID {
		t.Fatal("seer should not investigate self")
	}
	if _, ok := byType["seer_investigate"].Values()["result"]; !ok {
		t.Fatal("seer event missing result")
	}
	fake.AssertPromptedCount(3)
}

func TestDawnResolutionBodyguardSaveAndDeath(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"OPENAI_API_KEY": "", "ANTHROPIC_API_KEY": "", "GEMINI_API_KEY": "", "ELEVENLABS_API_KEY": ""}))
	gameModel := client.Create(factories.Game, func(g *models.Game) {
		g.Status = models.StatusRunning
		g.Phase = models.PhaseNight
		g.Round = 2
	})
	victim := createPlayer(client, gameModel, models.RoleVillager, 0)
	createPlayer(client, gameModel, models.RoleWerewolf, 1)
	bodyguard := createPlayer(client, gameModel, models.RoleBodyguard, 2)

	engine := game.NewEngine()
	killData := map[string]any{}
	killEvent := models.GameEvent{GameID: gameModel.ID, Round: 2, Phase: "night", Type: "werewolf_kill", TargetPlayerID: &victim.ID, IsPublic: false}
	_ = killData
	if err := model.Create(client.Context(), &killEvent); err != nil {
		t.Fatal(err)
	}
	protectEvent := models.GameEvent{GameID: gameModel.ID, Round: 2, Phase: "night", Type: "bodyguard_protect", ActorPlayerID: &bodyguard.ID, TargetPlayerID: &victim.ID, IsPublic: false}
	if err := model.Create(client.Context(), &protectEvent); err != nil {
		t.Fatal(err)
	}

	result, err := engine.Night.Resolve(client.Context(), &gameModel)
	if err != nil {
		t.Fatal(err)
	}
	if result.Killed != nil {
		t.Fatal("expected no kill when bodyguard protects")
	}
	types := map[string]bool{}
	for _, event := range result.Events {
		types[event.Type] = true
	}
	if !types["bodyguard_save"] {
		t.Fatalf("expected bodyguard_save event, got %v", types)
	}
	client.Refresh(&victim)
	if !victim.IsAlive {
		t.Fatal("victim should be alive")
	}
}

func TestWinConditions(t *testing.T) {
	client := tests.New(t)

	t.Run("tanner wins when voted out", func(t *testing.T) {
		gameModel := client.Create(factories.Game, func(g *models.Game) {
			g.Status = models.StatusRunning
			g.Phase = models.PhaseDayVoting
			g.Round = 2
		})
		tanner := createPlayer(client, gameModel, models.RoleTanner, 0)
		createPlayer(client, gameModel, models.RoleWerewolf, 0)

		engine := game.NewEngine()
		resolved, err := engine.Win.Resolve(client.Context(), &gameModel, &tanner)
		if err != nil {
			t.Fatal(err)
		}
		if !resolved {
			t.Fatal("expected resolved")
		}
		client.Refresh(&gameModel)
		if gameModel.Winner == nil || *gameModel.Winner != models.TeamNeutral {
			t.Fatalf("winner = %v, want neutral", gameModel.Winner)
		}
	})

	t.Run("village wins when all werewolves dead", func(t *testing.T) {
		gameModel := client.Create(factories.Game, func(g *models.Game) {
			g.Status = models.StatusRunning
			g.Phase = models.PhaseDayVoting
			g.Round = 2
		})
		createPlayer(client, gameModel, models.RoleVillager, 0)

		engine := game.NewEngine()
		resolved, err := engine.Win.Resolve(client.Context(), &gameModel, nil)
		if err != nil || !resolved {
			t.Fatalf("resolved=%v err=%v", resolved, err)
		}
		client.Refresh(&gameModel)
		if gameModel.Winner == nil || *gameModel.Winner != models.TeamVillage {
			t.Fatalf("winner = %v, want village", gameModel.Winner)
		}
	})

	t.Run("werewolves win at parity with neutral alive", func(t *testing.T) {
		gameModel := client.Create(factories.Game, func(g *models.Game) {
			g.Status = models.StatusRunning
			g.Phase = models.PhaseNight
			g.Round = 3
		})
		createPlayer(client, gameModel, models.RoleWerewolf, 0)
		createPlayer(client, gameModel, models.RoleTanner, 0)

		engine := game.NewEngine()
		resolved, err := engine.Win.Resolve(client.Context(), &gameModel, nil)
		if err != nil || !resolved {
			t.Fatalf("resolved=%v err=%v", resolved, err)
		}
		client.Refresh(&gameModel)
		if gameModel.Winner == nil || *gameModel.Winner != models.TeamWerewolves {
			t.Fatalf("winner = %v, want werewolves", gameModel.Winner)
		}
	})
}
