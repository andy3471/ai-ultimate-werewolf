package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/database/factories"
	"app/jobs"
	"app/models"
	"app/tests"
)

func gamePayload(playerCount int) map[string]any {
	players := make([]map[string]string, 0, playerCount)
	for i := 0; i < playerCount; i++ {
		players = append(players, map[string]string{
			"name":        "Player",
			"provider":    "openai",
			"model":       "gpt-4o",
			"personality": "Calm",
		})
	}

	return map[string]any{"players": players}
}

func TestGuestsAreRedirectedToLogin(t *testing.T) {
	client := tests.New(t)
	game := client.Create(factories.Game)

	client.WithoutRedirects().Get("/games").AssertRedirect("/login")
	client.WithoutRedirects().Get("/games/create").AssertRedirect("/login")
	client.WithoutRedirects().Post("/games", nil).AssertRedirect("/login")
	client.WithoutRedirects().Get("/games/" + game.ID).AssertRedirect("/login")
	client.WithoutRedirects().Post("/games/"+game.ID+"/start", nil).AssertRedirect("/login")
	client.WithoutRedirects().Get("/api/games/" + game.ID + "/state").AssertRedirect("/login")
}

func TestGameIndexCreateAndStore(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"OPENAI_API_KEY":    "test-openai-key",
		"ANTHROPIC_API_KEY": "",
		"GEMINI_API_KEY":    "",
	}))
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/games").
		AssertOK().
		AssertInertia("games/Index").
		AssertProp("quota.limit", 5).
		AssertProp("quota.remaining", 5)
	client.ActingAs(&user).Get("/games/create").AssertOK().AssertInertia("games/Create").
		AssertPropCount("availableProviders", 1).
		AssertProp("availableProviders.0.id", "openai")

	res := client.ActingAs(&user).WithoutRedirects().PostJSON("/games", gamePayload(5))
	res.AssertStatus(302)
	games, err := model.Query[models.Game]().Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(games) != 1 {
		t.Fatalf("expected 1 game, got %d", len(games))
	}
	if games[0].UserID != user.ID {
		t.Fatalf("expected user id %s, got %s", user.ID, games[0].UserID)
	}
	players, err := model.Query[models.Player]().WhereEq("game_id", games[0].ID).Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(players) != 5 {
		t.Fatalf("expected 5 players, got %d", len(players))
	}
}

func TestStoreRejectsTooFewPlayers(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.From("/games/create").ActingAs(&user).Post("/games", url.Values{}).
		AssertRedirect("/games/create").
		AssertInvalid("players")
}

func TestCreatePageShowsNoProvidersWithoutKeys(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"OPENAI_API_KEY":    "",
		"ANTHROPIC_API_KEY": "",
		"GEMINI_API_KEY":    "",
	}))
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/games/create").
		AssertOK().
		AssertInertia("games/Create").
		AssertPropCount("availableProviders", 0)
}

func TestGameShowAndState(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	game := client.Create(factories.Game.For(user))
	client.Create(factories.Player.For(game), func(p *models.Player) {
		role := models.RoleWerewolf
		p.Role = &role
	})

	client.ActingAs(&user).Get("/games/"+game.ID).
		AssertOK().
		AssertInertia("games/Show").
		AssertProp("canStart", true).
		AssertProp("game.id", game.ID).
		AssertProp("game.reference", game.Reference())

	client.ActingAs(&user).Get("/api/games/"+game.ID+"/state").
		AssertOK().
		AssertJSONPath("id", game.ID).
		AssertJSONPath("reference", game.Reference())
}

func TestNonOwnerCannotStartGame(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	other := client.Create(factories.User)
	game := client.Create(factories.Game.For(owner))

	client.ActingAs(&other).Get("/games/"+game.ID).
		AssertOK().
		AssertInertia("games/Show").
		AssertProp("canStart", false)

	client.ActingAs(&other).Post("/games/"+game.ID+"/start", nil).AssertForbidden()
}

func TestOwnerCanStartGame(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	game := client.Create(factories.Game.For(user))
	queued := queuetest.New(client)

	client.ActingAs(&user).WithoutRedirects().Post("/games/"+game.ID+"/start", nil).AssertStatus(302)

	queued.AssertPushed(func(job queuetest.Job[jobs.RunGame]) bool {
		return job.Job.GameID == game.ID
	})
}

func TestGameStoreEnforcesMonthlyLimit(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"OPENAI_API_KEY":     "test-openai-key",
		"ANTHROPIC_API_KEY":  "",
		"GEMINI_API_KEY":     "",
		"GAME_MONTHLY_LIMIT": "2",
	}))
	user := client.Create(factories.User)
	client.Create(factories.Game.For(user))
	client.Create(factories.Game.For(user))

	client.From("/games/create").
		ActingAs(&user).
		PostJSON("/games", gamePayload(5)).
		AssertStatus(422).
		AssertInvalid("limit")

	client.ActingAs(&user).Get("/games/create").
		AssertOK().
		AssertInertia("games/Create").
		AssertProp("quota.limit", 2).
		AssertProp("quota.used", 2).
		AssertProp("quota.remaining", 0)

	count, err := model.Query[models.Game]().WhereEq("user_id", user.ID).Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if count != 2 {
		t.Fatalf("expected monthly limit to keep 2 games, got %d", count)
	}
}

func TestOwnerCanEndGameManually(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	game := client.Create(factories.Game.For(owner), func(g *models.Game) {
		g.Status = models.StatusRunning
		g.Phase = models.PhaseDayDiscussion
		g.Round = 2
	})
	other := client.Create(factories.User)

	client.ActingAs(&other).Post("/games/"+game.ID+"/end", nil).AssertForbidden()

	client.ActingAs(&owner).WithoutRedirects().Post("/games/"+game.ID+"/end", nil).AssertStatus(302)
	client.Refresh(&game)
	if game.Status != models.StatusEnded || game.Phase != models.PhaseGameOver {
		t.Fatalf("game = status:%s phase:%s, want ended/game_over", game.Status, game.Phase)
	}
	event, err := model.Query[models.GameEvent]().
		WhereEq("game_id", game.ID).
		WhereEq("type", "game_end").
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if event.Values()["manual"] != true {
		t.Fatalf("manual end event data = %#v", event.Values())
	}
}

func TestGameStoreRejectsTooManyExpensiveModels(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"OPENAI_API_KEY":             "test-openai-key",
		"ANTHROPIC_API_KEY":          "",
		"GEMINI_API_KEY":             "",
		"GAME_EXPENSIVE_MODEL_LIMIT": "1",
	}))
	user := client.Create(factories.User)

	payload := gamePayload(5)
	players := payload["players"].([]map[string]string)
	players[0]["model"] = "gpt-6.3-astra"
	players[1]["model"] = "gpt-6.3-astra"

	client.From("/games/create").
		ActingAs(&user).
		PostJSON("/games", payload).
		AssertStatus(422).
		AssertInvalid("players")

	client.ActingAs(&user).Get("/games/create").
		AssertOK().
		AssertProp("expensiveModelLimit", 1)
}

func TestGameCreateAllowsWhenLimitDisabled(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"OPENAI_API_KEY":     "test-openai-key",
		"ANTHROPIC_API_KEY":  "",
		"GEMINI_API_KEY":     "",
		"GAME_MONTHLY_LIMIT": "0",
	}))
	user := client.Create(factories.User)
	for range 3 {
		client.Create(factories.Game.For(user))
	}

	client.ActingAs(&user).WithoutRedirects().PostJSON("/games", gamePayload(5)).AssertStatus(302)
}
