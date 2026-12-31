package table

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"app/settings"
)

const testPassiveRole settings.RoleID = "test_passive"

func testSetting() settings.Setting {
	setting := settings.StarterWerewolves()
	setting.Roles = append(setting.Roles, settings.Role{
		ID: testPassiveRole, Name: "Tester", Team: settings.TeamVillage, Category: "villager",
		Summary: "Test-only passive role.", Ability: "Test-only passive role.", Provenance: "test",
	})
	return setting
}

func newTestGame(t *testing.T, roles []settings.RoleID, keeper Keeper) (*Game, map[string]*Player) {
	t.Helper()
	return newTestGameAtNight(t, roles, keeper, 2)
}

func newTestGameAtNight(t *testing.T, roles []settings.RoleID, keeper Keeper, night int) (*Game, map[string]*Player) {
	t.Helper()
	if keeper == nil {
		keeper = FirstChoiceKeeper{}
	}
	seats := make([]Seat, len(roles))
	for i := range roles {
		seats[i] = Seat{
			ID:         fmt.Sprintf("p%d", i+1),
			Name:       fmt.Sprintf("Player %d", i+1),
			Controller: ControllerHuman,
		}
	}
	game, err := NewGame(context.Background(), "game-1", testSetting(), seats, roles, keeper)
	if err != nil {
		t.Fatalf("NewGame: %v", err)
	}
	if night != game.Night {
		game.Night = night
		game.beginNight()
	}
	byID := map[string]*Player{}
	for _, player := range game.Players {
		byID[player.ID] = player
	}
	return game, byID
}

func submitNightTargets(t *testing.T, game *Game, targets map[string]string) {
	t.Helper()
	for {
		prompt := game.CurrentNightPrompt()
		if prompt == nil {
			return
		}
		if len(prompt.TargetIDs) > 0 {
			if target, ok := targets[prompt.PlayerID]; ok && target != "" {
				if err := game.SubmitNightAction(context.Background(), prompt.PlayerID, target); err != nil {
					t.Fatalf("SubmitNightAction(%s -> %s): %v", prompt.PlayerID, target, err)
				}
				continue
			}
		}
		if prompt.CanSkip {
			if err := game.SkipNightAction(context.Background(), prompt.PlayerID); err != nil {
				t.Fatalf("SkipNightAction(%s): %v", prompt.PlayerID, err)
			}
			continue
		}
		t.Fatalf("missing night target for %s (%s)", prompt.PlayerID, prompt.Role)
	}
}

func TestStarterWerewolvesAmnesiacRoleDecision(t *testing.T) {
	roles := []settings.RoleID{
		settings.RoleWerewolf,
		settings.RoleAmnesiac,
		settings.RoleBodyguard,
		testPassiveRole,
		settings.RoleHunter,
	}
	keeper := KeeperFunc(func(_ context.Context, ruling Ruling) (string, error) {
		if ruling.Kind == "amnesiac_role" {
			for _, option := range ruling.Options {
				if option.Key == string(settings.RoleTracker) {
					return option.Key, nil
				}
			}
			t.Fatalf("tracker not offered for amnesiac: %+v", ruling.Options)
		}
		return ruling.Options[0].Key, nil
	})
	game, players := newTestGame(t, roles, keeper)
	amnesiac := players["p2"]
	if amnesiac.PerceivedRole != settings.RoleTracker {
		t.Fatalf("perceived role = %q, want tracker", amnesiac.PerceivedRole)
	}
	if len(game.Decisions) != 1 || game.Decisions[0].Kind != "amnesiac_role" {
		t.Fatalf("decisions = %+v", game.Decisions)
	}

	var prompt *NightPrompt
	for _, candidate := range game.nightPrompts {
		if candidate.PlayerID == amnesiac.ID {
			copied := candidate
			prompt = &copied
		}
	}
	if prompt == nil || prompt.Role != settings.RoleTracker {
		t.Fatalf("amnesiac night prompt = %+v", prompt)
	}
}

func TestWolvesDoNotKillOnNightOne(t *testing.T) {
	roles := []settings.RoleID{
		settings.RoleWerewolf,
		settings.RoleSeer,
		settings.RoleBodyguard,
		testPassiveRole,
		settings.RoleHunter,
	}
	game, players := newTestGameAtNight(t, roles, nil, 1)
	submitNightTargets(t, game, map[string]string{
		"p1": "p4",
		"p2": "p1",
		"p3": "p4",
	})
	result, err := game.ResolveNight(context.Background())
	if err != nil {
		t.Fatalf("ResolveNight: %v", err)
	}
	if len(result.Deaths) != 0 {
		t.Fatalf("Night 1 deaths = %v, want none", result.Deaths)
	}
	for id, player := range players {
		if !player.Alive {
			t.Fatalf("%s died on Night 1", id)
		}
	}
}

func TestNightProtectionAndPrivateSeerResult(t *testing.T) {
	roles := []settings.RoleID{
		settings.RoleWerewolf,
		settings.RoleSeer,
		settings.RoleBodyguard,
		testPassiveRole,
		settings.RoleHunter,
	}
	game, _ := newTestGame(t, roles, nil)
	submitNightTargets(t, game, map[string]string{
		"p1": "p4",
		"p2": "p1",
		"p3": "p4",
	})
	if immediate := game.PrivateResultsFor("p2"); len(immediate) != 1 {
		t.Fatalf("seer result should be available during the night, got %+v", immediate)
	}
	sawSeerWake, sawBodyguardPick := false, false
	for _, event := range game.KeeperEvents() {
		if event.Type != "keeper_action" {
			continue
		}
		if strings.Contains(event.Message, "woke as Seer") && strings.Contains(event.Message, "A Pack shadow touches your neighbours") && strings.Contains(event.Message, "Player 1") && strings.Contains(event.Message, "Player 3") {
			sawSeerWake = true
		}
		if strings.Contains(event.Message, "woke as Bodyguard") && strings.Contains(event.Message, "chose Player 4") {
			sawBodyguardPick = true
		}
	}
	if !sawSeerWake || !sawBodyguardPick {
		t.Fatalf("keeper wake log = %+v", game.KeeperEvents())
	}
	result, err := game.ResolveNight(context.Background())
	if err != nil {
		t.Fatalf("ResolveNight: %v", err)
	}
	if len(result.Deaths) != 0 {
		t.Fatalf("deaths = %v, want none", result.Deaths)
	}
	if len(result.Protected) != 1 || result.Protected[0] != "p4" {
		t.Fatalf("protected = %v", result.Protected)
	}
	if result.Winner != "" {
		t.Fatalf("winner = %q before day", result.Winner)
	}
	seerResults := game.PrivateResultsFor("p2")
	if len(seerResults) != 1 || seerResults[0].Value != "pack" || seerResults[0].False {
		t.Fatalf("seer results = %+v", seerResults)
	}
	if other := game.PrivateResultsFor("p1"); len(other) != 0 {
		t.Fatalf("private results leaked: %+v", other)
	}
	for _, event := range game.PublicEvents() {
		if event.Type == "seer_investigate" || event.Type == "info_result" {
			t.Fatalf("public event leaked night info: %+v", event)
		}
	}
	if game.RoleReveal() != nil {
		t.Fatal("roles should stay hidden before game over")
	}
}

func TestNightKillHunterShotAndVillageWin(t *testing.T) {
	roles := []settings.RoleID{
		settings.RoleWerewolf,
		settings.RoleHunter,
		settings.RoleSeer,
		settings.RoleBodyguard,
		testPassiveRole,
	}
	game, players := newTestGame(t, roles, nil)
	submitNightTargets(t, game, map[string]string{
		"p1": "p2",
		"p2": "",
		"p3": "p1",
		"p4": "p5",
	})
	result, err := game.ResolveNight(context.Background())
	if err != nil {
		t.Fatalf("ResolveNight: %v", err)
	}
	if len(result.Deaths) != 1 || result.Deaths[0] != "p2" {
		t.Fatalf("deaths = %v", result.Deaths)
	}
	if result.PendingHunterID != "p2" {
		t.Fatalf("pending hunter = %q", result.PendingHunterID)
	}
	if result.GameOver {
		t.Fatal("game should wait for the hunter shot")
	}
	if err := game.ResolveHunterShot(context.Background(), "p1"); err != nil {
		t.Fatalf("ResolveHunterShot: %v", err)
	}
	if game.Status != StatusFinished || game.Phase != PhaseGameOver || game.Winner != settings.TeamVillage {
		t.Fatalf("state = status:%s phase:%s winner:%s", game.Status, game.Phase, game.Winner)
	}
	if players["p1"].Alive {
		t.Fatal("shot werewolf should be dead")
	}
	reveal := game.RoleReveal()
	if len(reveal) != 5 || reveal[1].Role != settings.RoleHunter {
		t.Fatalf("reveal = %+v", reveal)
	}
}

func TestDeadPlayersSpeakAndFinalVoteIsSpentOnce(t *testing.T) {
	roles := []settings.RoleID{
		settings.RoleWerewolf,
		settings.RoleSeer,
		settings.RoleBodyguard,
		settings.RoleTracker,
		testPassiveRole,
	}
	game, players := newTestGame(t, roles, nil)
	submitNightTargets(t, game, map[string]string{
		"p1": "p5",
		"p2": "p1",
		"p3": "p4",
		"p4": "p1",
	})
	if _, err := game.ResolveNight(context.Background()); err != nil {
		t.Fatalf("ResolveNight: %v", err)
	}
	if players["p5"].Alive {
		t.Fatal("p5 should be dead")
	}
	if err := game.StartDay(context.Background()); err != nil {
		t.Fatalf("StartDay: %v", err)
	}
	if err := game.Speak("p5", "I am dead and still talking."); err != nil {
		t.Fatalf("dead speech: %v", err)
	}
	if err := game.OpenCharge(context.Background(), "p1", "p2"); err != nil {
		t.Fatalf("OpenCharge: %v", err)
	}
	if err := game.DefendCharge(context.Background(), "p2", "I was asleep all night."); err != nil {
		t.Fatalf("DefendCharge: %v", err)
	}
	if err := game.OpenCharge(context.Background(), "p3", "p4"); err == nil {
		t.Fatal("expected second open charge to fail")
	}
	if err := game.CastVote(context.Background(), "p5", false); err != nil {
		t.Fatalf("dead final vote: %v", err)
	}
	if !players["p5"].FinalVoteUsed {
		t.Fatal("final vote token should be spent")
	}
	// 4 living players, required 3; only one yes so the charge fails.
	if err := game.CastVote(context.Background(), "p1", true); err != nil {
		t.Fatal(err)
	}
	result, err := game.ResolveCharge(context.Background())
	if err != nil {
		t.Fatalf("ResolveCharge: %v", err)
	}
	if result.Passed {
		t.Fatalf("charge passed unexpectedly: %+v", result)
	}
	if game.Phase != PhaseDay {
		t.Fatalf("phase = %s after failed charge, want day", game.Phase)
	}
	if err := game.OpenCharge(context.Background(), "p1", "p3"); err == nil {
		t.Fatal("accuser should not be able to charge twice in one day")
	}
	if err := game.OpenCharge(context.Background(), "p3", "p4"); err != nil {
		t.Fatalf("second accuser should be able to charge: %v", err)
	}
	if err := game.DefendCharge(context.Background(), "p4", "I can explain."); err != nil {
		t.Fatalf("DefendCharge: %v", err)
	}
	if err := game.CastVote(context.Background(), "p5", true); err == nil {
		t.Fatal("dead player should not be able to spend a second final vote")
	}
	if err := game.CastVote(context.Background(), "p1", true); err != nil {
		t.Fatal(err)
	}
}

func TestPlayerCanOnlyBeChargedOncePerDay(t *testing.T) {
	roles := []settings.RoleID{
		settings.RoleWerewolf,
		settings.RoleSeer,
		settings.RoleBodyguard,
		settings.RoleHunter,
		testPassiveRole,
	}
	game, _ := newTestGameAtNight(t, roles, nil, 1)
	submitNightTargets(t, game, map[string]string{
		"p1": "",
		"p2": "",
		"p3": "p4",
	})
	if _, err := game.ResolveNight(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := game.StartDay(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := game.OpenCharge(context.Background(), "p1", "p2"); err != nil {
		t.Fatal(err)
	}
	if err := game.DefendCharge(context.Background(), "p2", "I can explain."); err != nil {
		t.Fatal(err)
	}
	if _, err := game.ResolveCharge(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := game.OpenCharge(context.Background(), "p3", "p2"); err == nil {
		t.Fatal("same accused should not be chargeable twice in one day")
	}
	if err := game.OpenCharge(context.Background(), "p3", "p4"); err != nil {
		t.Fatalf("different accused should still be chargeable: %v", err)
	}
}

func TestChargeRequiresDefenseBeforeVoting(t *testing.T) {
	roles := []settings.RoleID{
		settings.RoleWerewolf,
		settings.RoleSeer,
		settings.RoleBodyguard,
		settings.RoleHunter,
		testPassiveRole,
	}
	game, _ := newTestGameAtNight(t, roles, nil, 1)
	submitNightTargets(t, game, map[string]string{
		"p1": "",
		"p2": "",
		"p3": "p4",
	})
	if _, err := game.ResolveNight(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := game.StartDay(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := game.OpenCharge(context.Background(), "p1", "p2"); err != nil {
		t.Fatal(err)
	}
	if err := game.Speak("p3", "Let's hear what p2 has to say before we vote."); err != nil {
		t.Fatalf("discussion during charge should stay open: %v", err)
	}
	tagged := false
	for _, event := range game.Events {
		if event.Type == "discussion" && event.ActorID == "p3" && event.Data["charge_sequence"] == 1 {
			tagged = true
		}
	}
	if !tagged {
		t.Fatal("discussion during charge should be tagged with the charge sequence")
	}
	if err := game.CastVote(context.Background(), "p3", true); err == nil {
		t.Fatal("votes must wait for the accused to defend themselves")
	}
	if _, err := game.ResolveCharge(context.Background()); err == nil {
		t.Fatal("charge cannot be resolved before defense")
	}
	if err := game.DefendCharge(context.Background(), "p2", "I was with the Bodyguard."); err != nil {
		t.Fatal(err)
	}
	if err := game.CastVote(context.Background(), "p3", false); err != nil {
		t.Fatalf("vote after defense: %v", err)
	}
	foundDefense := false
	for _, event := range game.Events {
		if event.Type == "defense" && event.ActorID == "p2" && event.Message == "I was with the Bodyguard." {
			foundDefense = true
		}
	}
	if !foundDefense {
		t.Fatal("defense event missing")
	}
}

func TestSuccessfulChargeBanishesAndEndsDay(t *testing.T) {
	roles := []settings.RoleID{
		settings.RoleWerewolf,
		settings.RoleAlphaWolf,
		settings.RoleBodyguard,
		settings.RoleSeer,
		testPassiveRole,
	}
	game, players := newTestGame(t, roles, nil)
	submitNightTargets(t, game, map[string]string{
		"p1": "p5",
		"p2": "p5",
		"p3": "p5",
		"p4": "p1",
	})
	if _, err := game.ResolveNight(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := game.StartDay(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := game.OpenCharge(context.Background(), "p1", "p5"); err != nil {
		t.Fatalf("OpenCharge: %v", err)
	}
	if err := game.DefendCharge(context.Background(), "p5", "I am not Pack."); err != nil {
		t.Fatalf("DefendCharge: %v", err)
	}
	for _, voter := range []string{"p1", "p2", "p3"} {
		if err := game.CastVote(context.Background(), voter, true); err != nil {
			t.Fatalf("CastVote(%s): %v", voter, err)
		}
	}
	if err := game.CastVote(context.Background(), "p4", false); err != nil {
		t.Fatal(err)
	}
	result, err := game.ResolveCharge(context.Background())
	if err != nil {
		t.Fatalf("ResolveCharge: %v", err)
	}
	if !result.Passed || result.PendingHunterID != "" {
		t.Fatalf("result = %+v", result)
	}
	if players["p5"].Alive {
		t.Fatal("p5 should be banished")
	}
	if game.Phase != PhaseDusk || !game.BanishmentUsedToday {
		t.Fatalf("phase = %s banishmentUsed = %v", game.Phase, game.BanishmentUsedToday)
	}
	if err := game.OpenCharge(context.Background(), "p2", "p3"); err == nil {
		t.Fatal("expected charge after banishment to fail")
	}
	if err := game.EndDay(context.Background()); err != nil {
		t.Fatalf("EndDay: %v", err)
	}
	if game.Phase != PhaseNight || game.Night != 3 {
		t.Fatalf("phase = %s night = %d", game.Phase, game.Night)
	}
}

func TestTrackerAndMediumActions(t *testing.T) {
	roles := []settings.RoleID{
		settings.RoleWerewolf,
		settings.RoleTracker,
		settings.RoleMedium,
		settings.RoleBodyguard,
		testPassiveRole,
	}
	game, players := newTestGame(t, roles, nil)
	if len(game.nightPrompts) != 3 {
		t.Fatalf("night 1 prompts = %+v, want wolf, bodyguard, tracker", game.nightPrompts)
	}
	for _, prompt := range game.nightPrompts {
		if prompt.PlayerID == "p3" {
			t.Fatal("medium should not wake when no one is dead")
		}
	}
	submitNightTargets(t, game, map[string]string{
		"p1": "p5",
		"p2": "p5",
		"p4": "p1",
	})
	if _, err := game.ResolveNight(context.Background()); err != nil {
		t.Fatal(err)
	}
	trackerNight1 := game.PrivateResultsFor("p2")
	if len(trackerNight1) != 1 || trackerNight1[0].Value != "did_not_wake" {
		t.Fatalf("tracker night 1 = %+v", trackerNight1)
	}
	if err := game.StartDay(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := game.EndDay(context.Background()); err != nil {
		t.Fatal(err)
	}
	submitNightTargets(t, game, map[string]string{
		"p1": "p4",
		"p2": "p3",
		"p3": "p5",
		"p4": "p3",
	})
	if _, err := game.ResolveNight(context.Background()); err != nil {
		t.Fatal(err)
	}
	if !players["p3"].MediumUsed {
		t.Fatal("medium use should be consumed")
	}
	results := game.PrivateResultsFor("p3")
	last := results[len(results)-1]
	if last.Value != "quiet" || last.Label != "They rested quietly" {
		t.Fatalf("medium hint = %+v", last)
	}
	trackerNight2 := game.PrivateResultsFor("p2")
	if len(trackerNight2) != 2 || trackerNight2[1].Value != "woke" {
		t.Fatalf("tracker night 2 = %+v", trackerNight2)
	}
	if err := game.StartDay(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := game.EndDay(context.Background()); err != nil {
		t.Fatal(err)
	}
	for _, prompt := range game.nightPrompts {
		if prompt.PlayerID == "p3" && prompt.Role == settings.RoleMedium {
			t.Fatal("medium should not wake again after using the ability")
		}
	}
}

func TestAlphaWolfCanBlockInfoAndProtection(t *testing.T) {
	t.Run("blocks seer info with keeper ruling", func(t *testing.T) {
		roles := []settings.RoleID{
			settings.RoleWerewolf,
			settings.RoleAlphaWolf,
			settings.RoleSeer,
			settings.RoleBodyguard,
			testPassiveRole,
		}
		keeperCalls := 0
		keeper := KeeperFunc(func(_ context.Context, ruling Ruling) (string, error) {
			if ruling.Kind == "info_result" {
				keeperCalls++
				return "village", nil
			}
			return ruling.Options[0].Key, nil
		})
		game, _ := newTestGame(t, roles, keeper)
		submitNightTargets(t, game, map[string]string{
			"p1": "p5",
			"p2": "p3",
			"p3": "p1",
			"p4": "p5",
		})
		result, err := game.ResolveNight(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		if len(result.Deaths) != 0 {
			t.Fatalf("deaths = %v", result.Deaths)
		}
		if len(result.Blocked) != 1 || result.Blocked[0] != "p3" {
			t.Fatalf("blocked = %v", result.Blocked)
		}
		results := game.PrivateResultsFor("p3")
		if len(results) != 1 || !results[0].False || results[0].Value != "village" {
			t.Fatalf("seer result = %+v", results)
		}
		if keeperCalls != 1 {
			t.Fatalf("keeper calls = %d, want 1", keeperCalls)
		}
		if len(game.Decisions) != 1 || game.Decisions[0].Kind != "info_result" {
			t.Fatalf("decisions = %+v", game.Decisions)
		}
	})

	t.Run("blocks bodyguard protection", func(t *testing.T) {
		roles := []settings.RoleID{
			settings.RoleWerewolf,
			settings.RoleAlphaWolf,
			settings.RoleSeer,
			settings.RoleBodyguard,
			testPassiveRole,
		}
		game, players := newTestGame(t, roles, nil)
		submitNightTargets(t, game, map[string]string{
			"p1": "p5",
			"p2": "p4",
			"p3": "p1",
			"p4": "p5",
		})
		result, err := game.ResolveNight(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		if len(result.Deaths) != 1 || result.Deaths[0] != "p5" {
			t.Fatalf("deaths = %v", result.Deaths)
		}
		if players["p5"].Alive {
			t.Fatal("blocked bodyguard should not save p5")
		}
		seer := game.PrivateResultsFor("p3")
		if len(seer) != 1 || seer[0].False || seer[0].Value != "pack" {
			t.Fatalf("unblocked seer result = %+v", seer)
		}
	})
}

func TestAmnesiacReceivesKeeperFalseInfo(t *testing.T) {
	roles := []settings.RoleID{
		settings.RoleWerewolf,
		settings.RoleAmnesiac,
		settings.RoleBodyguard,
		settings.RoleHunter,
		testPassiveRole,
	}
	keeper := KeeperFunc(func(_ context.Context, ruling Ruling) (string, error) {
		switch ruling.Kind {
		case "amnesiac_role":
			return string(settings.RoleTracker), nil
		case "info_result":
			return "did_not_wake", nil
		default:
			return ruling.Options[0].Key, nil
		}
	})
	game, _ := newTestGame(t, roles, keeper)
	submitNightTargets(t, game, map[string]string{
		"p1": "p5",
		"p2": "p1",
		"p3": "p5",
	})
	if _, err := game.ResolveNight(context.Background()); err != nil {
		t.Fatal(err)
	}
	results := game.PrivateResultsFor("p2")
	if len(results) != 1 || !results[0].False || results[0].Value != "did_not_wake" {
		t.Fatalf("amnesiac result = %+v", results)
	}
	infoDecisionFound := false
	for _, decision := range game.Decisions {
		if decision.Kind == "info_result" {
			infoDecisionFound = true
		}
	}
	if !infoDecisionFound {
		t.Fatalf("decisions = %+v", game.Decisions)
	}
}

func TestPackWinsOnlyWhenNoVillageRemain(t *testing.T) {
	roles := []settings.RoleID{
		settings.RoleWerewolf,
		settings.RoleBodyguard,
		settings.RoleSeer,
		testPassiveRole,
		testPassiveRole,
	}
	game, _ := newTestGame(t, roles, nil)
	submitNightTargets(t, game, map[string]string{
		"p1": "p4",
		"p2": "p1",
		"p3": "p1",
	})
	if _, err := game.ResolveNight(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := game.StartDay(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := game.OpenCharge(context.Background(), "p1", "p5"); err != nil {
		t.Fatal(err)
	}
	if err := game.DefendCharge(context.Background(), "p5", "I can explain."); err != nil {
		t.Fatal(err)
	}
	for _, voter := range []string{"p1", "p2", "p3"} {
		if err := game.CastVote(context.Background(), voter, true); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := game.ResolveCharge(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := game.EndDay(context.Background()); err != nil {
		t.Fatal(err)
	}
	prompt := game.CurrentNightPrompt()
	if prompt == nil {
		t.Fatal("night 2 prompts missing")
	}
	bodyguardTargetIDs := []string{}
	for _, nightPrompt := range game.nightPrompts {
		if nightPrompt.PlayerID == "p2" {
			bodyguardTargetIDs = nightPrompt.TargetIDs
		}
	}
	if containsString(bodyguardTargetIDs, "p1") {
		t.Fatalf("bodyguard repeated protected target p1: %v", bodyguardTargetIDs)
	}
	submitNightTargets(t, game, map[string]string{
		"p1": "p2",
		"p2": "p3",
		"p3": "p1",
	})
	result, err := game.ResolveNight(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if result.GameOver || game.Status == StatusFinished {
		t.Fatalf("one Pack and one Village alive should continue, got result=%+v", result)
	}
	if err := game.StartDay(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := game.EndDay(context.Background()); err != nil {
		t.Fatal(err)
	}
	submitNightTargets(t, game, map[string]string{
		"p1": "p3",
		"p3": "p1",
	})
	result, err = game.ResolveNight(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if result.Winner != settings.TeamPack || !result.GameOver {
		t.Fatalf("result = %+v", result)
	}
	if game.Status != StatusFinished || game.Phase != PhaseGameOver || game.Winner != settings.TeamPack {
		t.Fatalf("game state = %s %s %s", game.Status, game.Phase, game.Winner)
	}
}

func TestBrewerDrunkBlocksInformationWithKeeperRuling(t *testing.T) {
	roles := []settings.RoleID{
		settings.RoleWerewolf,
		settings.RoleSeer,
		settings.RoleBodyguard,
		settings.RoleBrewer,
		settings.RoleOutcast,
	}
	keeperCalls := 0
	keeper := KeeperFunc(func(_ context.Context, ruling Ruling) (string, error) {
		if ruling.Kind == "info_result" {
			keeperCalls++
			return "pack", nil
		}
		return ruling.Options[0].Key, nil
	})
	game, players := newTestGame(t, roles, keeper)
	submitNightTargets(t, game, map[string]string{
		"p1": "p4",
		"p2": "p3",
		"p3": "p5",
		"p4": "p2",
	})
	if _, err := game.ResolveNight(context.Background()); err != nil {
		t.Fatalf("ResolveNight: %v", err)
	}
	if !game.playerHasActiveEffect(players["p2"]) {
		t.Fatal("brewer target should be drunk")
	}
	if len(players["p2"].Effects) != 1 || players["p2"].Effects[0].Kind != EffectDrunk || players["p2"].Effects[0].Permanent {
		t.Fatalf("seer effects = %+v", players["p2"].Effects)
	}
	results := game.PrivateResultsFor("p2")
	if len(results) != 1 || !results[0].False || results[0].Kind != "seer" {
		t.Fatalf("drunk seer result = %+v", results)
	}
	if keeperCalls != 1 {
		t.Fatalf("keeper calls = %d, want 1", keeperCalls)
	}
}

func TestVenomfangPoisonBlocksBodyguardAndBrewerStacks(t *testing.T) {
	roles := []settings.RoleID{
		settings.RoleWerewolf,
		settings.RoleVenomfang,
		settings.RoleBodyguard,
		settings.RoleBrewer,
		settings.RoleSeer,
	}
	game, players := newTestGame(t, roles, nil)
	submitNightTargets(t, game, map[string]string{
		"p1": "p4",
		"p2": "p3",
		"p3": "p4",
		"p4": "p5",
		"p5": "p1",
	})
	if _, err := game.ResolveNight(context.Background()); err != nil {
		t.Fatalf("ResolveNight: %v", err)
	}
	if !game.playerHasActiveEffect(players["p3"]) {
		t.Fatal("bodyguard should be poisoned")
	}
	if players["p4"].Alive {
		t.Fatal("poisoned bodyguard should not save the brewer")
	}
	if players["p5"].Effects[0].Kind != EffectDrunk {
		t.Fatalf("seer effects = %+v", players["p5"].Effects)
	}
}

func TestWretchDeathSecretlyCursesOneLivingPlayerPermanently(t *testing.T) {
	roles := []settings.RoleID{
		settings.RoleWerewolf,
		settings.RoleSeer,
		settings.RoleBodyguard,
		settings.RoleWretch,
		settings.RoleHunter,
	}
	game, players := newTestGame(t, roles, nil)
	submitNightTargets(t, game, map[string]string{
		"p1": "p4",
		"p2": "p1",
		"p3": "p2",
	})
	if _, err := game.ResolveNight(context.Background()); err != nil {
		t.Fatalf("ResolveNight: %v", err)
	}
	if players["p4"].Alive {
		t.Fatal("wretch should be dead")
	}
	cursed := 0
	for id, player := range players {
		if id == "p4" || !player.Alive {
			continue
		}
		if len(player.Effects) == 0 {
			continue
		}
		cursed++
		if player.Effects[0].Kind != EffectDrunk || !player.Effects[0].Permanent {
			t.Fatalf("curse effects on %s = %+v", id, player.Effects)
		}
	}
	if cursed != 1 {
		t.Fatalf("cursed living players = %d, want exactly 1 secret target", cursed)
	}
}

func TestSeerNeighbourShadowAndTrackerHint(t *testing.T) {
	roles := []settings.RoleID{
		settings.RoleOutcast,
		settings.RoleSeer,
		settings.RoleTracker,
		settings.RoleBodyguard,
		settings.RoleWerewolf,
	}
	game, players := newTestGame(t, roles, nil)
	submitNightTargets(t, game, map[string]string{
		"p1": "",
		"p2": "",
		"p3": "p1",
		"p4": "p2",
		"p5": "p4",
	})
	if _, err := game.ResolveNight(context.Background()); err != nil {
		t.Fatalf("ResolveNight: %v", err)
	}
	seer := game.PrivateResultsFor("p2")
	if len(seer) != 1 || seer[0].Value != "pack" || seer[0].Label != "A Pack shadow touches your neighbours" {
		t.Fatalf("seer neighbour hint = %+v", seer)
	}
	tracker := game.PrivateResultsFor("p3")
	if len(tracker) != 1 || tracker[0].Value != "unclear" || tracker[0].Label != "The trail is hard to read" {
		t.Fatalf("tracker outcast hint = %+v", tracker)
	}
	if !game.isPackReading(players["p1"]) {
		t.Fatal("outcast should read as Pack")
	}
}

func TestMarksmanShotMissesVillageOncePerGame(t *testing.T) {
	roles := []settings.RoleID{
		settings.RoleWerewolf,
		settings.RoleMarksman,
		settings.RoleSeer,
		settings.RoleBodyguard,
		settings.RoleWretch,
	}
	game, players := newTestGame(t, roles, nil)
	submitNightTargets(t, game, map[string]string{
		"p1": "p4",
		"p2": "",
		"p3": "p1",
		"p4": "p1",
	})
	if _, err := game.ResolveNight(context.Background()); err != nil {
		t.Fatalf("ResolveNight: %v", err)
	}
	if game.PendingHunterID != "" {
		t.Fatalf("unexpected pending hunter %q", game.PendingHunterID)
	}
	if err := game.StartDay(context.Background()); err != nil {
		t.Fatalf("StartDay: %v", err)
	}
	if err := game.MarksmanShot(context.Background(), "p2", "p3"); err != nil {
		t.Fatalf("MarksmanShot miss: %v", err)
	}
	if !players["p2"].MarksmanUsed {
		t.Fatal("shot should be spent")
	}
	if !players["p3"].Alive {
		t.Fatal("village target should survive the miss")
	}
	if err := game.MarksmanShot(context.Background(), "p2", "p1"); err == nil {
		t.Fatal("second marksman shot should fail")
	}
}

func TestSaintBanishedHandsPackWin(t *testing.T) {
	roles := []settings.RoleID{
		settings.RoleWerewolf,
		settings.RoleSaint,
		settings.RoleSeer,
		settings.RoleBodyguard,
		settings.RoleWretch,
	}
	game, _ := newTestGame(t, roles, nil)
	submitNightTargets(t, game, map[string]string{
		"p1": "p4",
		"p2": "",
		"p3": "p1",
		"p4": "p1",
	})
	if _, err := game.ResolveNight(context.Background()); err != nil {
		t.Fatalf("ResolveNight: %v", err)
	}
	if err := game.StartDay(context.Background()); err != nil {
		t.Fatalf("StartDay: %v", err)
	}
	if err := game.OpenCharge(context.Background(), "p3", "p2"); err != nil {
		t.Fatalf("OpenCharge: %v", err)
	}
	if err := game.DefendCharge(context.Background(), "p2", "I am on your side."); err != nil {
		t.Fatalf("DefendCharge: %v", err)
	}
	for _, voter := range []string{"p1", "p3", "p5"} {
		if err := game.CastVote(context.Background(), voter, true); err != nil {
			t.Fatalf("CastVote: %v", err)
		}
	}
	result, err := game.ResolveCharge(context.Background())
	if err != nil {
		t.Fatalf("ResolveCharge: %v", err)
	}
	if !result.Passed || result.Winner != settings.TeamPack || !result.GameOver {
		t.Fatalf("saint result = %+v", result)
	}
	if game.Status != StatusFinished || game.Phase != PhaseGameOver || game.Winner != settings.TeamPack {
		t.Fatalf("state = %s/%s/%s", game.Status, game.Phase, game.Winner)
	}
}
