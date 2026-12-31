package feature_test

import (
	"testing"

	"go.laravel.com/aitest"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/database/factories"
	"app/game"
	"app/jobs"
	"app/models"
	"app/tests"
)

func TestHumanLobbyCanStartOnceSeatsClaimedAndReady(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	other := client.Create(factories.User)
	queued := queuetest.New(client)
	gameModel := client.Create(factories.Game.For(owner), func(g *models.Game) {
		g.Status = models.StatusPending
		g.Phase = models.PhaseLobby
	})
	humanOne := client.Create(factories.Player.For(gameModel).State(factories.PlayerOrder(0)), func(p *models.Player) {
		p.Controller = models.PlayerControllerHuman
		p.Provider = ""
		p.ModelName = ""
		p.Personality = ""
	})
	humanTwo := client.Create(factories.Player.For(gameModel).State(factories.PlayerOrder(1)), func(p *models.Player) {
		p.Controller = models.PlayerControllerHuman
		p.Provider = ""
		p.ModelName = ""
		p.Personality = ""
	})
	for i := 0; i < 3; i++ {
		client.Create(factories.Player.For(gameModel).State(factories.PlayerOrder(i + 2)))
	}

	// Unclaimed seats block start.
	client.ActingAs(&owner).From("/games/"+gameModel.ID).
		Post("/games/"+gameModel.ID+"/start", nil).
		AssertInvalid("players")
	queued.AssertNothingPushed()

	client.ActingAs(&owner).Post("/games/"+gameModel.ID+"/join", nil)
	client.ActingAs(&other).Post("/games/"+gameModel.ID+"/join", nil)
	// Claimed but not ready still blocks start.
	client.ActingAs(&owner).From("/games/"+gameModel.ID).
		Post("/games/"+gameModel.ID+"/start", nil).
		AssertInvalid("players")
	queued.AssertNothingPushed()

	client.ActingAs(&owner).WithoutRedirects().PostJSON("/games/"+gameModel.ID+"/ready", map[string]any{"ready": true})
	client.ActingAs(&other).WithoutRedirects().PostJSON("/games/"+gameModel.ID+"/ready", map[string]any{"ready": true})
	client.ActingAs(&owner).WithoutRedirects().Post("/games/"+gameModel.ID+"/start", nil).AssertStatus(302)

	queued.AssertPushed(func(job queuetest.Job[jobs.RunGame]) bool {
		return job.Job.GameID == gameModel.ID
	})
	client.Refresh(&humanOne)
	client.Refresh(&humanTwo)
}

func TestHumanNightActionWaitsThenResumesWhenSubmitted(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	human := client.Create(factories.User)
	gameModel := client.Create(factories.Game.For(owner), func(g *models.Game) {
		g.Status = models.StatusRunning
		g.Phase = models.PhaseNight
		g.Round = 2
		g.PhaseStep = 0
	})
	seerRole := models.RoleSeer
	seer := client.Create(factories.Player.For(gameModel).State(factories.PlayerOrder(0)), func(p *models.Player) {
		p.Controller = models.PlayerControllerHuman
		p.UserID = &human.ID
		p.Role = &seerRole
		p.Provider = ""
		p.ModelName = ""
		p.Personality = ""
	})
	villagerRole := models.RoleVillager
	villager := client.Create(factories.Player.For(gameModel).State(factories.PlayerOrder(1)), func(p *models.Player) {
		p.Role = &villagerRole
	})

	engine := game.NewEngine()
	delay, err := engine.RunStep(client.Context(), &gameModel)
	if err != nil {
		t.Fatal(err)
	}
	if !engine.Waiting || delay != 0 {
		t.Fatalf("waiting=%v delay=%d, want waiting human turn", engine.Waiting, delay)
	}
	if gameModel.PhaseStep != 0 {
		t.Fatalf("phase step = %d, want 0 while waiting", gameModel.PhaseStep)
	}

	if err := game.SubmitHumanAction(client.Context(), &gameModel, &seer, game.HumanAction{
		Type:     "night_action",
		TargetID: villager.ID,
	}); err != nil {
		t.Fatal(err)
	}
	delay, err = engine.RunStep(client.Context(), &gameModel)
	if err != nil {
		t.Fatal(err)
	}
	if engine.Waiting {
		t.Fatal("engine should advance after human night action")
	}
	if delay == 0 {
		t.Fatal("expected delay after resolving night")
	}
	client.Refresh(&gameModel)
	if gameModel.Phase != models.PhaseDawn {
		t.Fatalf("phase = %s, want dawn", gameModel.Phase)
	}
	event, err := model.Query[models.GameEvent]().
		WhereEq("game_id", gameModel.ID).
		WhereEq("type", "seer_investigate").
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if event.ActorPlayerID == nil || *event.ActorPlayerID != seer.ID {
		t.Fatal("seer action actor mismatch")
	}
	if event.TargetPlayerID == nil || *event.TargetPlayerID != villager.ID {
		t.Fatal("seer action target mismatch")
	}
}

func TestHumanDiscussionWaitsThenAcceptsText(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	human := client.Create(factories.User)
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
		p.Provider = "openai"
		p.ModelName = "gpt-6.2-sol"
	})
	planData := map[string]any{"opening_order": []string{seat.ID}, "total_budget": 4}
	jsonData := db.NewJSON(planData)
	plan := models.GameEvent{
		GameID:   gameModel.ID,
		Round:    1,
		Phase:    "day_discussion",
		Type:     "discussion_plan",
		Data:     &jsonData,
		IsPublic: false,
	}
	if err := model.Create(client.Context(), &plan); err != nil {
		t.Fatal(err)
	}
	aitest.New(client).PreventStrayPrompts()

	engine := game.NewEngine()
	delay, err := engine.RunStep(client.Context(), &gameModel)
	if err != nil {
		t.Fatal(err)
	}
	if !engine.Waiting || delay != 0 {
		t.Fatalf("waiting=%v delay=%d, want waiting human turn", engine.Waiting, delay)
	}
	if err := game.SubmitHumanAction(client.Context(), &gameModel, &seat, game.HumanAction{
		Type:    "discussion",
		Message: "I think we should look closely at the quiet players.",
	}); err != nil {
		t.Fatal(err)
	}
	client.Refresh(&gameModel)
	if gameModel.PhaseStep != 1 {
		t.Fatalf("phase step = %d, want 1", gameModel.PhaseStep)
	}
	event, err := model.Query[models.GameEvent]().
		WhereEq("game_id", gameModel.ID).
		WhereEq("type", "discussion").
		WhereEq("actor_player_id", seat.ID).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if event.Values()["message"] != "I think we should look closely at the quiet players." {
		t.Fatalf("discussion message = %v", event.Values()["message"])
	}
}

func TestHumanDayVotingFlowResumesAtEachTurn(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	gameModel := client.Create(factories.Game.For(owner), func(g *models.Game) {
		g.Status = models.StatusRunning
		g.Phase = models.PhaseDayVoting
		g.Round = 1
		g.PhaseStep = 0
	})
	roles := []models.GameRole{models.RoleWerewolf, models.RoleVillager, models.RoleVillager}
	players := make([]models.Player, 0, len(roles))
	for i, role := range roles {
		user := client.Create(factories.User)
		players = append(players, client.Create(factories.Player.For(gameModel).State(factories.PlayerOrder(i)), func(p *models.Player) {
			p.Controller = models.PlayerControllerHuman
			p.UserID = &user.ID
			p.Role = &role
			p.Provider = ""
			p.ModelName = ""
			p.Personality = ""
		}))
	}
	engine := game.NewEngine()
	step := func(wantWait bool) {
		t.Helper()
		delay, err := engine.RunStep(client.Context(), &gameModel)
		if err != nil {
			t.Fatal(err)
		}
		client.Refresh(&gameModel)
		if engine.Waiting != wantWait {
			t.Fatalf("waiting=%v delay=%d phase=%s step=%d, want waiting=%v", engine.Waiting, delay, gameModel.Phase, gameModel.PhaseStep, wantWait)
		}
	}
	act := func(player *models.Player, action game.HumanAction) {
		t.Helper()
		if err := game.SubmitHumanAction(client.Context(), &gameModel, player, action); err != nil {
			t.Fatalf("%s action %s: %v", player.Name, action.Type, err)
		}
		client.Refresh(&gameModel)
	}

	// p0 nominates p1.
	step(true)
	act(&players[0], game.HumanAction{Type: "nomination", TargetID: players[1].ID})
	// Build nomination result.
	step(false)
	// Nominator cannot second; their step advances automatically.
	step(false)
	// p1 seconds.
	step(true)
	act(&players[1], game.HumanAction{Type: "second"})
	// Accused defense, then responder defense.
	step(true)
	act(&players[1], game.HumanAction{Type: "defense", Message: "I am innocent."})
	step(true)
	act(&players[0], game.HumanAction{Type: "defense", Message: "I still have doubts."})
	// All three vote: p0 and p1 yes, p2 no -> p1 eliminated (2 of 3 required).
	step(true)
	act(&players[0], game.HumanAction{Type: "vote", Vote: "yes"})
	step(true)
	act(&players[1], game.HumanAction{Type: "vote", Vote: "yes"})
	step(true)
	act(&players[2], game.HumanAction{Type: "vote", Vote: "no"})
	// Outcome resolution step.
	step(false)
	// Dying speech.
	step(true)
	act(&players[1], game.HumanAction{Type: "dying_speech", Message: "Good luck, village."})
	step(false)
	client.Refresh(&gameModel)
	if gameModel.Status != models.StatusFinished || gameModel.Phase != models.PhaseGameOver {
		t.Fatalf("game = status:%s phase:%s, want finished/game_over", gameModel.Status, gameModel.Phase)
	}
}

func TestHumanActionEndpointCreatesEventAndDispatchesResume(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	human := client.Create(factories.User)
	other := client.Create(factories.User)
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
	jsonData := db.NewJSON(map[string]any{"opening_order": []string{seat.ID}, "total_budget": 4})
	plan := models.GameEvent{
		GameID:   gameModel.ID,
		Round:    1,
		Phase:    "day_discussion",
		Type:     "discussion_plan",
		Data:     &jsonData,
		IsPublic: false,
	}
	if err := model.Create(client.Context(), &plan); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&other).PostJSON("/games/"+gameModel.ID+"/actions", map[string]any{
		"type":    "discussion",
		"message": "Not my seat.",
	}).AssertStatus(422).AssertInvalid("action")

	client.ActingAs(&human).WithoutRedirects().PostJSON("/games/"+gameModel.ID+"/actions", map[string]any{
		"type":    "discussion",
		"message": "Hello from the human seat.",
	}).AssertStatus(302)

	event, err := model.Query[models.GameEvent]().
		WhereEq("game_id", gameModel.ID).
		WhereEq("type", "discussion").
		WhereEq("actor_player_id", seat.ID).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if event.Values()["message"] != "Hello from the human seat." {
		t.Fatalf("message = %v", event.Values()["message"])
	}
	client.Refresh(&gameModel)
	if gameModel.PhaseStep != 1 {
		t.Fatalf("phase step = %d, want 1", gameModel.PhaseStep)
	}
	queued.AssertPushed(func(job queuetest.Job[jobs.RunCurrentPhase]) bool {
		return job.Job.GameID == gameModel.ID && job.Job.ExpectedPhaseStep == 1
	})
}

func TestHumanTurnTimeoutProducesSafeFallbackAction(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	human := client.Create(factories.User)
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
	planData := db.NewJSON(map[string]any{"opening_order": []string{seat.ID}, "total_budget": 4})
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

	engine := game.NewEngine()
	_, err := engine.RunStep(client.Context(), &gameModel)
	if err != nil {
		t.Fatal(err)
	}
	if !engine.Waiting || engine.WaitingPlayerID != seat.ID || engine.WaitingAction != "discussion" {
		t.Fatalf("waiting=%v player=%q action=%q", engine.Waiting, engine.WaitingPlayerID, engine.WaitingAction)
	}
	if err := game.SubmitHumanActionTimeout(client.Context(), &gameModel, &seat, engine.WaitingAction); err != nil {
		t.Fatal(err)
	}
	client.Refresh(&gameModel)
	if gameModel.PhaseStep != 1 {
		t.Fatalf("phase step = %d, want 1", gameModel.PhaseStep)
	}
	pass, err := model.Query[models.GameEvent]().
		WhereEq("game_id", gameModel.ID).
		WhereEq("type", "discussion_pass").
		WhereEq("actor_player_id", seat.ID).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if pass.Type != "discussion_pass" {
		t.Fatalf("event type = %s", pass.Type)
	}
}

func TestHumanDiscussionIsFreeFlowAndPassRemainsTurnBased(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	humanUser := client.Create(factories.User)
	gameModel := client.Create(factories.Game.For(owner), func(g *models.Game) {
		g.Status = models.StatusRunning
		g.Phase = models.PhaseDayDiscussion
		g.Round = 1
		g.PhaseStep = 0
	})
	role := models.RoleVillager
	human := client.Create(factories.Player.For(gameModel).State(factories.PlayerOrder(0)), func(p *models.Player) {
		p.Controller = models.PlayerControllerHuman
		p.UserID = &humanUser.ID
		p.Role = &role
		p.Provider = ""
		p.ModelName = ""
		p.Personality = ""
	})
	ai := client.Create(factories.Player.For(gameModel).State(factories.PlayerOrder(1)), func(p *models.Player) {
		p.Role = &role
	})
	planData := db.NewJSON(map[string]any{"opening_order": []string{ai.ID}, "total_budget": 4})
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

	// Passing out of turn is still rejected.
	err := game.SubmitHumanAction(client.Context(), &gameModel, &human, game.HumanAction{
		Type: "discussion",
		Pass: true,
	})
	if err == nil {
		t.Fatal("expected out-of-turn pass to be rejected")
	}

	// Speaking is free-flowing even while an AI is expected to speak.
	err = game.SubmitHumanAction(client.Context(), &gameModel, &human, game.HumanAction{
		Type:      "discussion",
		Message:   "Wait, I want to interrupt that point.",
		Interrupt: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	client.Refresh(&gameModel)
	if gameModel.PhaseStep != 1 {
		t.Fatalf("phase step = %d, want 1", gameModel.PhaseStep)
	}
	event, err := model.Query[models.GameEvent]().
		WhereEq("game_id", gameModel.ID).
		WhereEq("type", "discussion").
		WhereEq("actor_player_id", human.ID).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if event.Values()["message"] != "Wait, I want to interrupt that point." {
		t.Fatalf("message = %v", event.Values()["message"])
	}
}
