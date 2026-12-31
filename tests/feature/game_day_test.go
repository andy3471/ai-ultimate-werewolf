package feature_test

import (
	"strings"
	"testing"
	"time"

	"go.laravel.com/aitest"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/agents"
	"app/database/factories"
	"app/game"
	"app/models"
	"app/tests"
)

func TestDayDiscussionRespectsBudgetAndCap(t *testing.T) {
	client := tests.New(t)
	gameModel := client.Create(factories.Game, func(g *models.Game) {
		g.Status = models.StatusRunning
		g.Phase = models.PhaseDayDiscussion
		g.Round = 1
	})
	roles := []models.GameRole{models.RoleWerewolf, models.RoleSeer, models.RoleVillager, models.RoleVillager, models.RoleVillager}
	for i, role := range roles {
		createPlayer(client, gameModel, role, i)
	}

	fake := aitest.New(client).PreventStrayPrompts()
	fake.RespondFunc(func(aitest.RecordedRequest) (aitest.Reply, error) {
		return aitest.Structured(agents.DiscussionResult{
			Thinking:          "test",
			Message:           "Something to say.",
			AddressedPlayerID: 0,
			WantsToSpeak:      true,
		}), nil
	})

	engine := game.NewEngine()
	for steps := 0; steps < 20 && gameModel.Phase == models.PhaseDayDiscussion; steps++ {
		if _, err := engine.RunStep(client.Context(), &gameModel); err != nil {
			t.Fatal(err)
		}
		client.Refresh(&gameModel)
	}
	if gameModel.Phase != models.PhaseDayVoting {
		t.Fatalf("phase = %s, want day_voting", gameModel.Phase)
	}

	events, err := model.Query[models.GameEvent]().
		WhereEq("game_id", gameModel.ID).
		WhereEq("type", "discussion").
		OrderBy("id").
		Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(events) == 0 || len(events) > 10 {
		t.Fatalf("discussion event count = %d, want 1..10", len(events))
	}
	counts := map[string]int{}
	for _, event := range events {
		if event.ActorPlayerID != nil {
			counts[*event.ActorPlayerID]++
		}
	}
	for playerID, count := range counts {
		if count > 3 {
			t.Fatalf("player %s spoke %d times, want <=3", playerID, count)
		}
	}
	// Opening speakers must be unique in the first round.
	seen := map[string]bool{}
	for _, event := range events[:5] {
		if event.ActorPlayerID == nil {
			t.Fatal("discussion event without actor")
		}
		if seen[*event.ActorPlayerID] {
			t.Fatalf("opening speaker %s repeated", *event.ActorPlayerID)
		}
		seen[*event.ActorPlayerID] = true
	}
}

func TestDayDiscussionTransitionsAfterPassStreak(t *testing.T) {
	client := tests.New(t)
	gameModel := client.Create(factories.Game, func(g *models.Game) {
		g.Status = models.StatusRunning
		g.Phase = models.PhaseDayDiscussion
		g.Round = 1
	})
	roles := []models.GameRole{models.RoleWerewolf, models.RoleSeer, models.RoleVillager, models.RoleVillager, models.RoleVillager}
	for i, role := range roles {
		createPlayer(client, gameModel, role, i)
	}

	fake := aitest.New(client).PreventStrayPrompts()
	fake.RespondFunc(func(aitest.RecordedRequest) (aitest.Reply, error) {
		return aitest.Structured(agents.DiscussionResult{
			Thinking:          "nothing to add",
			Message:           "",
			AddressedPlayerID: 0,
			WantsToSpeak:      false,
		}), nil
	})

	engine := game.NewEngine()
	for steps := 0; steps < 15 && gameModel.Phase == models.PhaseDayDiscussion; steps++ {
		if _, err := engine.RunStep(client.Context(), &gameModel); err != nil {
			t.Fatal(err)
		}
		client.Refresh(&gameModel)
	}
	if gameModel.Phase != models.PhaseDayVoting {
		t.Fatalf("phase = %s, want day_voting", gameModel.Phase)
	}
	passes, err := model.Query[models.GameEvent]().WhereEq("game_id", gameModel.ID).WhereEq("type", "discussion_pass").Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if passes == 0 {
		t.Fatal("expected discussion_pass events")
	}
}

func TestGameContextDeadRolesAndVotingMemory(t *testing.T) {
	client := tests.New(t)
	gameModel := client.Create(factories.Game, func(g *models.Game) {
		g.Status = models.StatusRunning
		g.Phase = models.PhaseDayDiscussion
		g.Round = 1
	})
	dead := client.Create(factories.Player.For(gameModel).State(factories.Dead, factories.WithRole(models.RoleWerewolf), factories.PlayerOrder(0)))
	createPlayer(client, gameModel, models.RoleVillager, 1)
	voterA := createPlayer(client, gameModel, models.RoleSeer, 2)
	voterB := createPlayer(client, gameModel, models.RoleBodyguard, 3)
	viewer := createPlayer(client, gameModel, models.RoleVillager, 4)

	makeEvent := func(eventType, phase string, actorID, targetID *string, data map[string]any) {
		jsonData := db.NewJSON(data)
		event := models.GameEvent{
			GameID:         gameModel.ID,
			Round:          1,
			Phase:          phase,
			Type:           eventType,
			ActorPlayerID:  actorID,
			TargetPlayerID: targetID,
			Data:           &jsonData,
			IsPublic:       true,
		}
		if err := model.Create(client.Context(), &event); err != nil {
			t.Fatal(err)
		}
	}
	makeEvent("nomination", "day_voting", &voterA.ID, &dead.ID, map[string]any{"public_reasoning": "suspicious"})
	makeEvent("vote", "day_voting", &voterA.ID, &dead.ID, map[string]any{"vote": "yes"})
	makeEvent("vote", "day_voting", &voterB.ID, nil, map[string]any{"vote": "no"})
	makeEvent("no_elimination", "day_voting", nil, &dead.ID, map[string]any{"message": "No elimination."})

	engine := game.NewEngine()
	contextText, err := engine.Context.BuildForPlayer(client.Context(), &gameModel, &viewer)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"Confirmed role: werewolf",
		"Dead players' roles are publicly revealed and confirmed.",
		"## Past Voting Record",
		"trial votes yes/no: 1/1",
		"outcome: no elimination",
		"## Same-day discussion (trial spared — no new night)",
	} {
		if !strings.Contains(contextText, want) {
			t.Fatalf("context missing %q\n%s", want, contextText)
		}
	}
	if strings.Contains(contextText, "Viewer") && strings.Contains(contextText, "ALIVE (Confirmed role:") {
		t.Fatal("context should not label alive players as confirmed roles")
	}
}

func TestNominationResultIgnoresBlockedNominee(t *testing.T) {
	client := tests.New(t)
	gameModel := client.Create(factories.Game, func(g *models.Game) {
		g.Status = models.StatusRunning
		g.Phase = models.PhaseDayVoting
		g.Round = 2
		g.PhaseStep = 4
	})
	first := createPlayer(client, gameModel, models.RoleVillager, 0)
	second := createPlayer(client, gameModel, models.RoleVillager, 1)
	nominator := createPlayer(client, gameModel, models.RoleVillager, 2)
	alive, err := model.Query[models.Player]().WhereEq("game_id", gameModel.ID).Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	makeEvent := func(eventType string, targetID *string, public bool) {
		time.Sleep(time.Millisecond)
		event := models.GameEvent{GameID: gameModel.ID, Round: 2, Phase: "day_voting", Type: eventType, ActorPlayerID: &nominator.ID, TargetPlayerID: targetID, IsPublic: public}
		if err := model.Create(client.Context(), &event); err != nil {
			t.Fatal(err)
		}
	}
	makeEvent("nomination", &first.ID, true)
	makeEvent("nomination_block", &first.ID, false)
	makeEvent("nomination", &second.ID, true)

	engine := game.NewEngine()
	result, err := engine.Nominations.CreateNominationResult(client.Context(), &gameModel, alive)
	if err != nil {
		t.Fatal(err)
	}
	if result == nil || result.Accused.ID != second.ID {
		t.Fatalf("accused = %+v, want second nominee %s", result, second.ID)
	}
}

func TestTrialOutcomeContracts(t *testing.T) {
	client := tests.New(t)
	gameModel := client.Create(factories.Game, func(g *models.Game) {
		g.Status = models.StatusRunning
		g.Phase = models.PhaseDayVoting
		g.Round = 2
	})
	accused := createPlayer(client, gameModel, models.RoleVillager, 0)
	voterYes := createPlayer(client, gameModel, models.RoleVillager, 1)
	voterNo := createPlayer(client, gameModel, models.RoleSeer, 2)
	for _, vote := range []struct {
		actor  *models.Player
		target *string
		value  string
	}{
		{&voterYes, &accused.ID, "yes"},
		{&voterNo, nil, "no"},
	} {
		jsonData := db.NewJSON(map[string]any{"vote": vote.value})
		event := models.GameEvent{GameID: gameModel.ID, Round: 2, Phase: "day_voting", Type: "vote", ActorPlayerID: &vote.actor.ID, TargetPlayerID: vote.target, Data: &jsonData, IsPublic: true}
		if err := model.Create(client.Context(), &event); err != nil {
			t.Fatal(err)
		}
	}

	engine := game.NewEngine()
	outcome, err := engine.Trial.CreateTrialOutcome(client.Context(), &gameModel, &accused, engine)
	if err != nil {
		t.Fatal(err)
	}
	if outcome.EliminatedID != nil {
		t.Fatal("expected no elimination with only 1 yes vote of 2 required")
	}
	tally, err := model.Query[models.GameEvent]().WhereEq("game_id", gameModel.ID).WhereEq("type", "vote_tally").OrderByDesc("id").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"message", "yes", "no", "required_yes"} {
		if _, ok := tally.Values()[key]; !ok {
			t.Fatalf("vote_tally missing %s: %v", key, tally.Values())
		}
	}
	outcomeEvent, err := model.Query[models.GameEvent]().WhereEq("game_id", gameModel.ID).WhereEq("type", "vote_outcome").OrderByDesc("id").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := outcomeEvent.Values()["eliminated_id"]; !ok {
		t.Fatalf("vote_outcome missing eliminated_id: %v", outcomeEvent.Values())
	}
}

func TestTrialVoteRecordsThinkingAndBroadcasts(t *testing.T) {
	client := tests.New(t)
	gameModel := client.Create(factories.Game, func(g *models.Game) {
		g.Status = models.StatusRunning
		g.Phase = models.PhaseDayVoting
		g.Round = 2
	})
	accused := createPlayer(client, gameModel, models.RoleVillager, 0)
	voter := createPlayer(client, gameModel, models.RoleSeer, 1)
	fake := aitest.New(client).PreventStrayPrompts()
	fake.Respond(aitest.Structured(agents.VoteResult{Thinking: "They seem guilty.", PublicReasoning: "Suspicious answers.", TargetID: 1}))

	engine := game.NewEngine()
	if err := engine.Trial.CreateTrialVote(client.Context(), &gameModel, &voter, &accused, engine); err != nil {
		t.Fatal(err)
	}
	vote, err := model.Query[models.GameEvent]().WhereEq("game_id", gameModel.ID).WhereEq("type", "vote").WhereEq("actor_player_id", voter.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := vote.Values()["thinking"]; !ok {
		t.Fatal("vote missing thinking")
	}
	if vote.TargetPlayerID == nil || *vote.TargetPlayerID != accused.ID {
		t.Fatal("vote should target accused")
	}
}

func TestAddressedPassClearsPendingTarget(t *testing.T) {
	client := tests.New(t)
	gameModel := client.Create(factories.Game, func(g *models.Game) {
		g.Status = models.StatusRunning
		g.Phase = models.PhaseDayDiscussion
		g.Round = 1
	})
	players := make([]models.Player, 0, 3)
	for i, role := range []models.GameRole{models.RoleWerewolf, models.RoleSeer, models.RoleVillager} {
		players = append(players, createPlayer(client, gameModel, role, i))
	}

	planData := db.NewJSON(map[string]any{
		"opening_order": []string{},
		"total_budget":  10,
	})
	plan := models.GameEvent{
		GameID:   gameModel.ID,
		Round:    gameModel.Round,
		Phase:    string(gameModel.Phase),
		Type:     "discussion_plan",
		Data:     &planData,
		IsPublic: false,
	}
	if err := model.Create(client.Context(), &plan); err != nil {
		t.Fatal(err)
	}

	responses := []agents.DiscussionResult{
		{Thinking: "ask", Message: "Player 2, what do you think?", AddressedPlayerID: 2, WantsToSpeak: true},
		{Thinking: "pass", WantsToSpeak: false},
		{Thinking: "next", Message: "I will take it from here.", AddressedPlayerID: 0, WantsToSpeak: true},
	}
	call := 0
	fake := aitest.New(client).PreventStrayPrompts()
	fake.RespondFunc(func(aitest.RecordedRequest) (aitest.Reply, error) {
		result := responses[call]
		call++
		return aitest.Structured(result), nil
	})

	engine := game.NewEngine()
	for i := 0; i < 3; i++ {
		if _, err := engine.RunStep(client.Context(), &gameModel); err != nil {
			t.Fatal(err)
		}
		client.Refresh(&gameModel)
	}

	passes, err := model.Query[models.GameEvent]().
		WhereEq("game_id", gameModel.ID).
		WhereEq("type", "discussion_pass").
		Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(passes) != 1 || passes[0].ActorPlayerID == nil || *passes[0].ActorPlayerID != players[1].ID {
		t.Fatalf("expected one pass by player 2, got %+v", passes)
	}

	discussions, err := model.Query[models.GameEvent]().
		WhereEq("game_id", gameModel.ID).
		WhereEq("type", "discussion").
		OrderBy("id").
		Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(discussions) != 2 {
		t.Fatalf("discussion events = %d, want 2", len(discussions))
	}
	if discussions[1].ActorPlayerID == nil || *discussions[1].ActorPlayerID == players[1].ID {
		t.Fatalf("expected a different player after the addressed player passed, got %+v", discussions[1].ActorPlayerID)
	}
}

func TestSparingTrialStartsFreshVotingSessionAfterBoundary(t *testing.T) {
	client := tests.New(t)
	gameModel := client.Create(factories.Game, func(g *models.Game) {
		g.Status = models.StatusRunning
		g.Phase = models.PhaseDayVoting
		g.Round = 1
		g.PhaseStep = 0
	})
	roles := []models.GameRole{models.RoleWerewolf, models.RoleSeer, models.RoleVillager, models.RoleVillager, models.RoleVillager}
	players := make([]models.Player, 0, len(roles))
	for i, role := range roles {
		players = append(players, createPlayer(client, gameModel, role, i))
	}
	accused := players[1]

	makeEvent := func(eventType string, targetID *string, data map[string]any) {
		t.Helper()
		time.Sleep(time.Millisecond)
		jsonData := db.NewJSON(data)
		event := models.GameEvent{
			GameID:         gameModel.ID,
			Round:          gameModel.Round,
			Phase:          string(gameModel.Phase),
			Type:           eventType,
			TargetPlayerID: targetID,
			Data:           &jsonData,
			IsPublic:       true,
		}
		if err := model.Create(client.Context(), &event); err != nil {
			t.Fatal(err)
		}
	}

	// Previous trial session that spared the accused.
	makeEvent("nomination_result", &accused.ID, map[string]any{"nominator_id": players[0].ID, "nomination_result_step": 0})
	makeEvent("nomination_second", &accused.ID, map[string]any{})
	makeEvent("defense_speech", nil, map[string]any{"message": "defense"})
	makeEvent("defense_speech", nil, map[string]any{"message": "response"})
	for range players {
		makeEvent("vote", &accused.ID, map[string]any{"vote": "no"})
	}
	makeEvent("vote_tally", &accused.ID, map[string]any{"yes": 0, "no": 5, "required_yes": 3})
	makeEvent("no_elimination", &accused.ID, map[string]any{"message": "spared"})
	makeEvent("vote_outcome", nil, map[string]any{"eliminated_id": nil})
	makeEvent("nomination_block", &accused.ID, nil)
	makeEvent("discussion_extension", nil, map[string]any{"extra_budget": 2})

	aitest.New(client).PreventStrayPrompts().Respond(aitest.Structured(agents.VoteResult{
		Thinking:        "nominate",
		TargetID:        3,
		PublicReasoning: "new session nomination",
	}))

	engine := game.NewEngine()
	if _, err := engine.RunStep(client.Context(), &gameModel); err != nil {
		t.Fatal(err)
	}
	client.Refresh(&gameModel)
	if gameModel.Phase != models.PhaseDayVoting {
		t.Fatalf("phase = %s, want day_voting", gameModel.Phase)
	}
	events, err := model.Query[models.GameEvent]().
		WhereEq("game_id", gameModel.ID).
		WhereEq("type", "nomination").
		Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 1 {
		t.Fatalf("new session nominations = %d, want 1", len(events))
	}
}

func TestUnsecondedNominationMovesToNightWithoutElimination(t *testing.T) {
	client := tests.New(t)
	gameModel := client.Create(factories.Game, func(g *models.Game) {
		g.Status = models.StatusRunning
		g.Phase = models.PhaseDayVoting
		g.Round = 1
		g.PhaseStep = 1
	})
	roles := []models.GameRole{models.RoleWerewolf, models.RoleSeer, models.RoleVillager, models.RoleVillager, models.RoleVillager}
	players := make([]models.Player, 0, len(roles))
	for i, role := range roles {
		players = append(players, createPlayer(client, gameModel, role, i))
	}
	nominationData := db.NewJSON(map[string]any{"public_reasoning": "suspicious"})
	nomination := models.GameEvent{
		GameID:         gameModel.ID,
		Round:          1,
		Phase:          "day_voting",
		Type:           "nomination",
		ActorPlayerID:  &players[0].ID,
		TargetPlayerID: &players[1].ID,
		Data:           &nominationData,
		IsPublic:       true,
	}
	if err := model.Create(client.Context(), &nomination); err != nil {
		t.Fatal(err)
	}

	fake := aitest.New(client).PreventStrayPrompts()
	fake.RespondFunc(func(aitest.RecordedRequest) (aitest.Reply, error) {
		return aitest.Structured(agents.VoteResult{Thinking: "no second", TargetID: 0}), nil
	})

	engine := game.NewEngine()
	for steps := 0; steps < 20 && (gameModel.Phase != models.PhaseNight || gameModel.Round != 2); steps++ {
		if _, err := engine.RunStep(client.Context(), &gameModel); err != nil {
			t.Fatal(err)
		}
		client.Refresh(&gameModel)
	}
	client.Refresh(&gameModel)
	if gameModel.Phase != models.PhaseNight || gameModel.Round != 2 {
		t.Fatalf("phase=%s round=%d, want night round 2", gameModel.Phase, gameModel.Round)
	}
	for _, eventType := range []string{"elimination", "no_elimination"} {
		count, err := model.Query[models.GameEvent]().
			WhereEq("game_id", gameModel.ID).
			WhereEq("type", eventType).
			Count(client.Context())
		if err != nil {
			t.Fatal(err)
		}
		if count != 0 {
			t.Fatalf("%s events = %d, want 0", eventType, count)
		}
	}
}

func TestSparedTrialDoesNotRenarrateDiscussionOnResume(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"OPENAI_API_KEY":     "test-openai-key",
		"ELEVENLABS_API_KEY": "",
	}))
	gameModel := client.Create(factories.Game, func(g *models.Game) {
		g.Status = models.StatusRunning
		g.Phase = models.PhaseDayVoting
		g.Round = 1
	})
	roles := []models.GameRole{models.RoleWerewolf, models.RoleVillager, models.RoleVillager}
	players := make([]models.Player, 0, len(roles))
	for i, role := range roles {
		players = append(players, createPlayer(client, gameModel, role, i))
	}
	accused := players[1]

	makeEvent := func(eventType string, actorID, targetID *string, data map[string]any) {
		t.Helper()
		time.Sleep(time.Millisecond)
		jsonData := db.NewJSON(data)
		event := models.GameEvent{
			GameID:         gameModel.ID,
			Round:          1,
			Phase:          "day_voting",
			Type:           eventType,
			ActorPlayerID:  actorID,
			TargetPlayerID: targetID,
			Data:           &jsonData,
			IsPublic:       true,
		}
		if err := model.Create(client.Context(), &event); err != nil {
			t.Fatal(err)
		}
	}
	makeEvent("nomination_result", nil, &accused.ID, map[string]any{"nominator_id": players[0].ID, "nomination_result_step": 1})
	makeEvent("nomination_second", &players[2].ID, &accused.ID, map[string]any{})
	makeEvent("defense_speech", &accused.ID, nil, map[string]any{"message": "defense"})
	makeEvent("defense_speech", &players[0].ID, nil, map[string]any{"message": "response"})
	for i := range players {
		makeEvent("vote", &players[i].ID, nil, map[string]any{"vote": "no"})
	}
	makeEvent("vote_tally", nil, &accused.ID, map[string]any{"yes": 0, "no": 3, "required_yes": 2})
	makeEvent("no_elimination", nil, &accused.ID, map[string]any{"message": "spared"})
	makeEvent("vote_outcome", nil, nil, map[string]any{"eliminated_id": nil})

	fake := aitest.New(client).PreventStrayPrompts()
	engine := game.NewEngine()
	if _, err := engine.RunStep(client.Context(), &gameModel); err != nil {
		t.Fatal(err)
	}
	client.Refresh(&gameModel)
	if gameModel.Phase != models.PhaseDayDiscussion {
		t.Fatalf("phase = %s, want day_discussion", gameModel.Phase)
	}
	fake.AssertPromptedCount(0)
	narrationCount, err := model.Query[models.GameEvent]().
		WhereEq("game_id", gameModel.ID).
		WhereEq("type", "narration").
		Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if narrationCount != 0 {
		t.Fatalf("narration events = %d, want 0", narrationCount)
	}
}
