package feature_test

import (
	"strings"
	"testing"

	"go.laravel.com/aitest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/game"
	"app/models"
	"app/tests"
)

func TestVoiceServiceAssignment(t *testing.T) {
	t.Run("deterministic openai voices", func(t *testing.T) {
		client := tests.New(t, laraveltest.Env(map[string]string{
			"OPENAI_API_KEY":     "test-openai-key",
			"ELEVENLABS_API_KEY": "",
		}))
		gameModel := client.Create(factories.Game)
		client.Create(factories.Player.For(gameModel).State(factories.PlayerOrder(0)), func(p *models.Player) { p.Name = "Alpha" })
		client.Create(factories.Player.For(gameModel).State(factories.PlayerOrder(1)), func(p *models.Player) { p.Name = "Beta" })

		service := game.NewVoiceService(game.NewRoleRegistry())
		if err := service.AssignVoices(client.Context(), &gameModel); err != nil {
			t.Fatal(err)
		}
		players, err := model.Query[models.Player]().WhereEq("game_id", gameModel.ID).OrderBy("order").Get(client.Context())
		if err != nil {
			t.Fatal(err)
		}
		seen := map[string]bool{}
		for _, player := range players {
			if player.Voice == nil || !strings.HasPrefix(*player.Voice, "openai:") {
				t.Fatalf("voice = %v", player.Voice)
			}
			if seen[*player.Voice] {
				t.Fatalf("duplicate voice %s", *player.Voice)
			}
			seen[*player.Voice] = true
		}
	})

	t.Run("skips when no provider configured", func(t *testing.T) {
		client := tests.New(t, laraveltest.Env(map[string]string{
			"OPENAI_API_KEY":     "",
			"ELEVENLABS_API_KEY": "",
		}))
		gameModel := client.Create(factories.Game)
		player := client.Create(factories.Player.For(gameModel))

		service := game.NewVoiceService(game.NewRoleRegistry())
		if err := service.AssignVoices(client.Context(), &gameModel); err != nil {
			t.Fatal(err)
		}
		client.Refresh(&player)
		if player.Voice != nil {
			t.Fatalf("expected nil voice, got %v", player.Voice)
		}
	})

	t.Run("availability from configured keys", func(t *testing.T) {
		client := tests.New(t, laraveltest.Env(map[string]string{
			"OPENAI_API_KEY":     "test-openai-key",
			"ELEVENLABS_API_KEY": "",
		}))
		service := game.NewVoiceService(game.NewRoleRegistry())
		if !service.IsAvailable(client.Context()) {
			t.Fatal("expected voice service available")
		}
		client2 := tests.New(t, laraveltest.Env(map[string]string{
			"OPENAI_API_KEY":     "",
			"ELEVENLABS_API_KEY": "",
		}))
		if game.NewVoiceService(game.NewRoleRegistry()).IsAvailable(client2.Context()) {
			t.Fatal("expected voice service unavailable")
		}
	})
}

func TestVoiceServiceGeneratesSpeech(t *testing.T) {
	client := tests.New(t,
		laraveltest.Env(map[string]string{"OPENAI_API_KEY": "test-openai-key", "ELEVENLABS_API_KEY": ""}),
		laraveltest.FakeDisk("public"),
	)
	gameModel := client.Create(factories.Game)
	player := client.Create(factories.Player.For(gameModel), func(p *models.Player) {
		voice := "openai:alloy"
		p.Voice = &voice
	})
	audio := aitest.FakeAudio(client)

	service := game.NewVoiceService(game.NewRoleRegistry())
	result, err := service.GenerateSpeech(client.Context(), &player, "Hello village.", "event-1")
	if err != nil {
		t.Fatal(err)
	}
	if result == nil || result.URL == "" {
		t.Fatalf("expected speech result, got %+v", result)
	}
	audio.AssertGenerated(func(req aitest.RecordedAudio) bool {
		return req.Text == "Hello village." && req.Voice.String() == "alloy"
	})
}

func TestRoleRegistryAndDeckComposition(t *testing.T) {
	registry := game.NewRoleRegistry()
	ordered := []models.GameRole{}
	for _, role := range registry.All() {
		if role.HasNightAction() {
			if _, ok := role.NightActionPipelineOrder(); ok {
				ordered = append(ordered, role.ID())
			}
		}
	}
	if len(ordered) != 3 || ordered[0] != models.RoleWerewolf || ordered[1] != models.RoleSeer || ordered[2] != models.RoleBodyguard {
		t.Fatalf("night order = %v", ordered)
	}

	setup := game.NewGameSetupService(registry, game.NewVoiceService(registry))

	assertDist := func(players int, want map[models.GameRole]int) {
		t.Helper()
		roles := setup.DistributeRoles(players)
		if len(roles) != players {
			t.Fatalf("%d players: got %d roles", players, len(roles))
		}
		counts := map[models.GameRole]int{}
		for _, role := range roles {
			counts[role]++
		}
		for role, count := range want {
			if counts[role] != count {
				t.Fatalf("%d players: %s = %d, want %d (all=%v)", players, role, counts[role], count, counts)
			}
		}
	}
	assertDist(6, map[models.GameRole]int{models.RoleWerewolf: 1, models.RoleVillager: 2, models.RoleTanner: 0, models.RoleSeer: 1, models.RoleBodyguard: 1, models.RoleHunter: 1})
	assertDist(7, map[models.GameRole]int{models.RoleWerewolf: 2, models.RoleVillager: 1, models.RoleTanner: 1})
}

func TestHunterPendingFollowUp(t *testing.T) {
	client := tests.New(t)
	gameModel := client.Create(factories.Game, func(g *models.Game) {
		g.Status = models.StatusRunning
		g.Phase = models.PhaseDayVoting
		g.Round = 2
	})
	hunter := createPlayer(client, gameModel, models.RoleHunter, 0)
	registry := game.NewRoleRegistry()
	role, err := registry.Get(models.RoleHunter)
	if err != nil {
		t.Fatal(err)
	}
	pending, err := role.PendingEliminationFollowUp(client.Context(), &gameModel, &hunter)
	if err != nil || !pending {
		t.Fatalf("pending=%v err=%v", pending, err)
	}
	event := models.GameEvent{GameID: gameModel.ID, Round: 2, Phase: "day_voting", Type: "hunter_shot", ActorPlayerID: &hunter.ID, IsPublic: true}
	if err := model.Create(client.Context(), &event); err != nil {
		t.Fatal(err)
	}
	pending, err = role.PendingEliminationFollowUp(client.Context(), &gameModel, &hunter)
	if err != nil || pending {
		t.Fatalf("expected no pending after shot, got %v err=%v", pending, err)
	}
}
