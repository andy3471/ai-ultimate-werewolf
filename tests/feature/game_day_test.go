package feature_test

import (
	"strings"
	"testing"

	"go.laravel.com/aitest"
	"go.laravel.com/db"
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
		event := models.GameEvent{GameID: gameModel.ID, Round: 2, Phase: "day_voting", Type: eventType, ActorPlayerID: &nominator.ID, TargetPlayerID: targetID, IsPublic: public}
		if err := model.Create(client.Context(), &event); err != nil {
			t.Fatal(err)
		}
	}
	makeEvent("nomination", &first.ID, true)
	makeEvent("nomination_block", &first.ID, false)
	makeEvent("nomination", &second.ID, true)

	engine := game.NewEngine()
	result, err := engine.Day.CreateNominationResult(client.Context(), &gameModel, alive)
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
	outcome, err := engine.Day.CreateTrialOutcome(client.Context(), &gameModel, &accused, engine)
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
	if err := engine.Day.CreateTrialVote(client.Context(), &gameModel, &voter, &accused, engine); err != nil {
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
