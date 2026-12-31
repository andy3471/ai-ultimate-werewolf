package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/settings"
	"app/table"
	"app/tests"
)

func playerByRole(t *testing.T, state *table.Game, role settings.RoleID) *table.Player {
	t.Helper()
	for _, player := range state.Players {
		if player.Role == role {
			return player
		}
	}
	t.Fatalf("no player with role %s", role)
	return nil
}

func TestHowlNightFlowPersistsThroughKeeperActions(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	gameModel := client.Create(factories.Game.For(owner), func(g *models.Game) {
		g.SettingID = settings.StarterWerewolvesID
		g.SettingVersion = "1"
		g.RulesetVersion = "v1"
		g.KeeperMode = string(models.KeeperModeHuman)
		g.KeeperUserID = &owner.ID
	})
	for i := 0; i < 5; i++ {
		client.Create(factories.Player.For(gameModel).State(factories.PlayerOrder(i)), func(p *models.Player) {
			p.Controller = models.PlayerControllerHuman
			p.Provider = ""
			p.ModelName = ""
			p.Personality = ""
		})
	}
	roles := db.NewJSON([]string{
		string(settings.RoleWerewolf),
		string(settings.RoleSeer),
		string(settings.RoleBodyguard),
		string(settings.RoleMedium),
		string(settings.RoleAmnesiac),
	})
	gameModel.SetupRoles = &roles
	if err := model.Save(client.Context(), &gameModel); err != nil {
		t.Fatal(err)
	}

	state, err := actions.StartHowlNightGame(client.Context(), &gameModel)
	if err != nil {
		t.Fatalf("StartHowlNightGame: %v", err)
	}
	if gameModel.Status != models.StatusRunning || gameModel.Phase != models.PhaseNight ||
		gameModel.Round != 1 || gameModel.DayState == nil {
		t.Fatalf("started game = %+v", gameModel)
	}
	if len(state.Players) != 5 {
		t.Fatalf("players = %d", len(state.Players))
	}
	wolf := playerByRole(t, state, settings.RoleWerewolf)
	bodyguard := playerByRole(t, state, settings.RoleBodyguard)
	seer := playerByRole(t, state, settings.RoleSeer)
	villager := playerByRole(t, state, settings.RoleMedium)
	amnesiac := playerByRole(t, state, settings.RoleAmnesiac)
	if amnesiac.PerceivedRole == "" {
		t.Fatal("amnesiac should have a perceived role")
	}

	// Drive the three night prompts through the persisted Keeper actions.
	targets := map[string]string{
		wolf.ID:      villager.ID,
		bodyguard.ID: villager.ID,
		seer.ID:      wolf.ID,
		amnesiac.ID:  wolf.ID,
	}
	for {
		loaded, err := actions.LoadHowlNightGame(client.Context(), &gameModel)
		if err != nil {
			t.Fatal(err)
		}
		prompt := loaded.CurrentNightPrompt()
		if prompt == nil {
			break
		}
		target := targets[prompt.PlayerID]
		if len(prompt.TargetIDs) == 0 && prompt.CanSkip {
			if err := actions.SubmitHowlNightAction(client.Context(), &gameModel, prompt.PlayerID, "", true); err != nil {
				t.Fatalf("skip night action: %v", err)
			}
			continue
		}
		if target == "" {
			t.Fatalf("unexpected night prompt for %s (%s)", prompt.PlayerID, prompt.Role)
		}
		if err := actions.SubmitHowlNightAction(client.Context(), &gameModel, prompt.PlayerID, target, false); err != nil {
			t.Fatalf("submit night action: %v", err)
		}
	}
	result, err := actions.ResolveHowlNightNight(client.Context(), &gameModel)
	if err != nil {
		t.Fatalf("resolve night: %v", err)
	}
	if len(result.Deaths) != 0 {
		t.Fatalf("deaths = %v, want bodyguard save", result.Deaths)
	}
	if gameModel.Phase != models.PhaseDawn {
		t.Fatalf("phase = %s, want dawn", gameModel.Phase)
	}
	loaded, err := actions.LoadHowlNightGame(client.Context(), &gameModel)
	if err != nil {
		t.Fatal(err)
	}
	if results := loaded.PrivateResultsFor(amnesiac.ID); len(results) != 1 || !results[0].False {
		t.Fatalf("amnesiac private results = %+v", results)
	}
	if results := loaded.PrivateResultsFor(seer.ID); len(results) != 1 || results[0].False {
		t.Fatalf("seer private results = %+v", results)
	}

	if err := actions.StartHowlNightDay(client.Context(), &gameModel); err != nil {
		t.Fatalf("start day: %v", err)
	}
	if gameModel.Phase != models.PhaseDayDiscussion || gameModel.DayNumber != 1 {
		t.Fatalf("day state = phase:%s day:%d", gameModel.Phase, gameModel.DayNumber)
	}
	if err := actions.HowlNightSpeak(client.Context(), &gameModel, seer.ID, "I think it is the wolf."); err != nil {
		t.Fatalf("speak: %v", err)
	}
	if err := actions.OpenHowlNightCharge(client.Context(), &gameModel, seer.ID, villager.ID); err != nil {
		t.Fatalf("open charge: %v", err)
	}
	if err := actions.DefendHowlNightCharge(client.Context(), &gameModel, villager.ID, "I am not the wolf."); err != nil {
		t.Fatalf("defend charge: %v", err)
	}
	for _, voter := range []string{wolf.ID, bodyguard.ID, seer.ID} {
		if err := actions.CastHowlNightVote(client.Context(), &gameModel, voter, true); err != nil {
			t.Fatalf("cast vote %s: %v", voter, err)
		}
	}
	chargeResult, err := actions.ResolveHowlNightCharge(client.Context(), &gameModel)
	if err != nil {
		t.Fatalf("resolve charge: %v", err)
	}
	if !chargeResult.Passed {
		t.Fatalf("charge result = %+v", chargeResult)
	}
	if gameModel.Phase != models.PhaseDusk || !gameModel.BanishmentUsedToday {
		t.Fatalf("after banishment = phase:%s used:%v", gameModel.Phase, gameModel.BanishmentUsedToday)
	}
	storedVillager, err := model.Find[models.Player](client.Context(), villager.ID)
	if err != nil {
		t.Fatal(err)
	}
	if storedVillager.IsAlive {
		t.Fatal("banished villager should be persisted as dead")
	}
	if err := actions.EndHowlNightDay(client.Context(), &gameModel); err != nil {
		t.Fatalf("end day: %v", err)
	}
	if gameModel.Phase != models.PhaseNight || gameModel.Round != 2 {
		t.Fatalf("next night = phase:%s round:%d", gameModel.Phase, gameModel.Round)
	}
}

func TestHowlNightRejectsIllegalKeeperChosenSetup(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	gameModel := client.Create(factories.Game.For(owner), func(g *models.Game) {
		g.SettingID = settings.StarterWerewolvesID
	})
	for i := 0; i < 5; i++ {
		client.Create(factories.Player.For(gameModel).State(factories.PlayerOrder(i)))
	}
	badRoles := []string{"seer", "bodyguard", "tracker", "medium", "villager"}
	rolesJSON := db.NewJSON(badRoles)
	gameModel.SetupRoles = &rolesJSON
	if err := model.Save(client.Context(), &gameModel); err != nil {
		t.Fatal(err)
	}
	if _, err := actions.StartHowlNightGame(client.Context(), &gameModel); err == nil {
		t.Fatal("expected illegal keeper setup to be rejected")
	}
}

func TestAIKeeperRunsFullModerationLoop(t *testing.T) {
	client := tests.New(t)
	fakeHowlAI(client)
	owner := client.Create(factories.User)
	gameModel := client.Create(factories.Game.For(owner), func(g *models.Game) {
		g.SettingID = settings.StarterWerewolvesID
		g.KeeperMode = string(models.KeeperModeAI)
		g.AutoFillAI = true
	})
	for i := 0; i < 5; i++ {
		client.Create(factories.Player.For(gameModel).State(factories.PlayerOrder(i)), func(p *models.Player) {
			p.Controller = models.PlayerControllerAI
		})
	}
	roles := db.NewJSON([]string{
		string(settings.RoleWerewolf),
		string(settings.RoleSeer),
		string(settings.RoleBodyguard),
		string(settings.RoleTracker),
		string(settings.RoleAmnesiac),
	})
	gameModel.SetupRoles = &roles
	if err := model.Save(client.Context(), &gameModel); err != nil {
		t.Fatal(err)
	}
	state, err := actions.StartHowlNightGame(client.Context(), &gameModel)
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	for step := 0; step < 500 && state.Status != table.StatusFinished; step++ {
		if err := actions.AdvanceAIKeeper(client.Context(), &gameModel); err != nil {
			t.Fatalf("advance AI Keeper: %v", err)
		}
		client.Refresh(&gameModel)
		state, err = actions.LoadHowlNightGame(client.Context(), &gameModel)
		if err != nil {
			t.Fatal(err)
		}
	}
	if state.Status != table.StatusFinished || state.Phase != table.PhaseGameOver {
		t.Fatalf("phase = %s status = %s, want complete AI moderated game", state.Phase, state.Status)
	}
	if gameModel.Status != models.StatusFinished {
		t.Fatalf("persisted status = %s, want finished", gameModel.Status)
	}
	if state.Winner == "" {
		t.Fatal("finished game should have a winner")
	}
	seen := map[string]bool{}
	for _, event := range state.Events {
		seen[event.Type] = true
	}
	for _, eventType := range []string{"night_started", "day_started", "discussion", "charge_opened", "vote_cast", "charge_result"} {
		if !seen[eventType] {
			t.Errorf("expected AI moderated loop to emit %s; events=%v", eventType, seen)
		}
	}
	persisted, err := model.Query[models.GameEvent]().
		WhereEq("game_id", gameModel.ID).
		WhereEq("type", "discussion").
		Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if persisted == 0 {
		t.Fatal("expected howl events to be persisted for the log")
	}
}

func TestAIKeeperWaitsForHumanInsteadOfInstantCharge(t *testing.T) {
	client := tests.New(t)
	fakeHowlAI(client)
	owner := client.Create(factories.User)
	gameModel := client.Create(factories.Game.For(owner), func(g *models.Game) {
		g.SettingID = settings.StarterWerewolvesID
		g.KeeperMode = string(models.KeeperModeAI)
		g.AutoFillAI = true
	})
	client.Create(factories.Player.For(gameModel).State(factories.PlayerOrder(0)), func(p *models.Player) {
		p.Controller = models.PlayerControllerHuman
		p.UserID = &owner.ID
		p.Provider = ""
		p.ModelName = ""
		p.Personality = ""
	})
	for i := 1; i < 5; i++ {
		client.Create(factories.Player.For(gameModel).State(factories.PlayerOrder(i)))
	}
	state, err := actions.StartHowlNightGame(client.Context(), &gameModel)
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	if state.Phase != table.PhaseNight || state.CurrentNightPrompt() == nil {
		t.Fatalf("human seat should start on an active night sequence, phase=%s", state.Phase)
	}
	for steps := 0; steps < 30 && state.Phase == table.PhaseNight; steps++ {
		prompt := state.CurrentNightPrompt()
		if prompt == nil {
			break
		}
		actor := playerByID(t, state, prompt.PlayerID)
		if actor.Controller == table.ControllerAI {
			if err := actions.AdvanceAIKeeper(client.Context(), &gameModel); err != nil {
				t.Fatal(err)
			}
		} else {
			target := ""
			if len(prompt.TargetIDs) > 0 {
				target = prompt.TargetIDs[0]
			}
			if err := actions.SubmitHowlNightAction(client.Context(), &gameModel, prompt.PlayerID, target, target == ""); err != nil {
				t.Fatal(err)
			}
			if err := actions.AdvanceAIKeeper(client.Context(), &gameModel); err != nil {
				t.Fatal(err)
			}
		}
		client.Refresh(&gameModel)
		state, err = actions.LoadHowlNightGame(client.Context(), &gameModel)
		if err != nil {
			t.Fatal(err)
		}
	}
	for steps := 0; steps < 30 && state.Phase != table.PhaseDay; steps++ {
		if err := actions.AdvanceAIKeeper(client.Context(), &gameModel); err != nil {
			t.Fatal(err)
		}
		client.Refresh(&gameModel)
		state, err = actions.LoadHowlNightGame(client.Context(), &gameModel)
		if err != nil {
			t.Fatal(err)
		}
	}
	if state.Phase != table.PhaseDay && state.Phase != table.PhaseDusk {
		t.Fatalf("phase = %s, want day/dusk", state.Phase)
	}
	for steps := 0; steps < 10; steps++ {
		if err := actions.AdvanceAIKeeper(client.Context(), &gameModel); err != nil {
			t.Fatal(err)
		}
		client.Refresh(&gameModel)
		state, err = actions.LoadHowlNightGame(client.Context(), &gameModel)
		if err != nil {
			t.Fatal(err)
		}
	}
	if state.ActiveCharge != nil {
		t.Fatal("AI Keeper should not instantly open a charge while a human is alive and has not acted")
	}

	human := playerByID(t, state, state.Players[0].ID)
	for _, player := range state.Players {
		if player.Controller == table.ControllerHuman {
			human = player
			break
		}
	}
	if err := actions.HowlNightSpeak(client.Context(), &gameModel, human.ID, "I believe Mara is safe."); err != nil {
		t.Fatalf("human speak: %v", err)
	}
	client.Refresh(&gameModel)
	state, err = actions.LoadHowlNightGame(client.Context(), &gameModel)
	if err != nil {
		t.Fatal(err)
	}
	before := len(state.Events)
	if err := actions.AdvanceAIKeeper(client.Context(), &gameModel); err != nil {
		t.Fatalf("advance after human speech: %v", err)
	}
	client.Refresh(&gameModel)
	state, err = actions.LoadHowlNightGame(client.Context(), &gameModel)
	if err != nil {
		t.Fatal(err)
	}
	replied := false
	for _, event := range state.Events[before:] {
		if event.Type == "discussion" && event.ActorID != human.ID && event.Data["reply_to_sequence"] != nil {
			replied = true
		}
	}
	if !replied {
		t.Fatal("an AI seat should respond after a human day message")
	}
	// Once an AI message is aimed at the human, other AI seats wait for a reply.
	beforePause := len(state.Events)
	for steps := 0; steps < 3; steps++ {
		if err := actions.AdvanceAIKeeper(client.Context(), &gameModel); err != nil {
			t.Fatal(err)
		}
	}
	client.Refresh(&gameModel)
	state, err = actions.LoadHowlNightGame(client.Context(), &gameModel)
	if err != nil {
		t.Fatal(err)
	}
	if len(state.Events) != beforePause {
		t.Fatalf("AI seats jumped in before the addressed human replied: %d -> %d events", beforePause, len(state.Events))
	}
	// Replying clears the pause, and naming an AI seat targets that seat for the reply.
	var targetedAI *table.Player
	for _, player := range state.Players {
		if player.Controller == table.ControllerAI {
			targetedAI = player
			break
		}
	}
	if targetedAI == nil {
		t.Fatal("no AI seat available")
	}
	if err := actions.HowlNightSpeak(client.Context(), &gameModel, human.ID, targetedAI.Name+", what do you think?"); err != nil {
		t.Fatalf("human follow-up: %v", err)
	}
	client.Refresh(&gameModel)
	state, err = actions.LoadHowlNightGame(client.Context(), &gameModel)
	if err != nil {
		t.Fatal(err)
	}
	beforeReply := len(state.Events)
	if err := actions.AdvanceAIKeeper(client.Context(), &gameModel); err != nil {
		t.Fatal(err)
	}
	client.Refresh(&gameModel)
	state, err = actions.LoadHowlNightGame(client.Context(), &gameModel)
	if err != nil {
		t.Fatal(err)
	}
	if len(state.Events) <= beforeReply {
		t.Fatal("AI seats should resume after the human replies")
	}
	respondedByTarget := false
	for _, event := range state.Events[beforeReply:] {
		if event.Type == "discussion" && event.ActorID == targetedAI.ID {
			respondedByTarget = true
		}
	}
	if !respondedByTarget {
		t.Fatalf("named AI seat %s should be the one to reply", targetedAI.Name)
	}
}

func playerByID(t *testing.T, state *table.Game, id string) *table.Player {
	t.Helper()
	for _, player := range state.Players {
		if player.ID == id {
			return player
		}
	}
	t.Fatalf("no player %s", id)
	return nil
}
