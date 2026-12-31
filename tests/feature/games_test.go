package feature_test

import (
	"net/url"
	"testing"
	"time"

	"go.laravel.com/db"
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
			"controller":  "ai",
			"provider":    "openai",
			"model":       "gpt-4o",
			"personality": "Calm",
		})
	}

	return map[string]any{"players": players}
}

func TestGuestsCanViewGamesButCannotCreateOrControlThem(t *testing.T) {
	client := tests.New(t)
	game := client.Create(factories.Game)

	client.Get("/games").AssertOK().AssertInertia("games/Index")
	client.Get("/games/"+game.ID).
		AssertOK().
		AssertInertia("games/Show").
		AssertProp("canStart", false).
		AssertProp("canEnd", false)
	client.Get("/api/games/"+game.ID+"/state").
		AssertOK().
		AssertJSONPath("id", game.ID)

	client.WithoutRedirects().Get("/games/create").AssertRedirect("/login")
	client.WithoutRedirects().Post("/games", nil).AssertRedirect("/login")
	client.WithoutRedirects().Post("/games/"+game.ID+"/start", nil).AssertRedirect("/login")
	client.WithoutRedirects().Post("/games/"+game.ID+"/end", nil).AssertRedirect("/login")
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
		AssertProp("quota.limit", 3).
		AssertProp("quota.remaining", 3)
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
	if games[0].Name == "" {
		t.Fatal("expected the game to be created with a name")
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
		AssertProp("game.name", game.DisplayName()).
		AssertProp("game.reference", game.Reference())

	client.ActingAs(&user).Get("/api/games/"+game.ID+"/state").
		AssertOK().
		AssertJSONPath("id", game.ID).
		AssertJSONPath("name", game.DisplayName()).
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

func TestHomepageShowsPublicStatsAndGames(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	finished := client.Create(factories.Game.For(user), func(g *models.Game) {
		g.Name = "Moonlit Hollow"
		g.Status = models.StatusFinished
		winner := models.TeamVillage
		g.Winner = &winner
	})
	wolf := models.RoleWerewolf
	villager := models.RoleVillager
	client.Create(factories.Player.For(finished), func(p *models.Player) {
		p.Provider = "openai"
		p.ModelName = "gpt-6.2-sol"
		p.Role = &wolf
	})
	client.Create(factories.Player.For(finished), func(p *models.Player) {
		p.Provider = "anthropic"
		p.ModelName = "claude-sonnet-5-5"
		p.Role = &villager
	})
	client.Create(factories.Game.For(user), func(g *models.Game) {
		g.Name = "Crimson Verdict"
		g.Status = models.StatusRunning
		g.Round = 2
		g.Phase = models.PhaseDayDiscussion
	})
	abandoned := client.Create(factories.Game.For(user), func(g *models.Game) {
		g.Name = "Broken Trail"
		g.Status = models.StatusFailed
	})
	client.Create(factories.Player.For(abandoned), func(p *models.Player) {
		p.Role = &wolf
	})

	client.Get("/").
		AssertOK().
		AssertInertia("Welcome").
		AssertProp("stats.completed_games", 1).
		AssertProp("stats.live_games", 1).
		AssertProp("stats.total_players", 2).
		AssertProp("stats.team_wins.0.team", "village").
		AssertProp("stats.team_wins.0.wins", 1).
		AssertProp("stats.top_models.0.provider", "anthropic").
		AssertProp("stats.top_models.0.wins", 1).
		AssertProp("stats.top_models.1.provider", "openai").
		AssertProp("stats.top_models.1.wins", 0).
		AssertProp("liveGames.0.name", "Crimson Verdict").
		AssertProp("recentGames.0.name", "Moonlit Hollow")

	client.Get("/games").
		AssertOK().
		AssertInertia("games/Index").
		AssertPropCount("games", 2)
}

func TestGameIndexExcludesAbandonedGames(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	finished := client.Create(factories.Game.For(user), func(g *models.Game) {
		g.Name = "Moonlit Hollow"
		g.Status = models.StatusFinished
	})
	client.Create(factories.Game.For(user), func(g *models.Game) {
		g.Name = "Broken Trail"
		g.Status = models.StatusFailed
	})

	client.Get("/games").
		AssertOK().
		AssertInertia("games/Index").
		AssertPropCount("games", 1).
		AssertProp("games.0.id", finished.ID)
}

func TestAdminUsersAreExemptFromMonthlyLimit(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"OPENAI_API_KEY":     "test-openai-key",
		"ANTHROPIC_API_KEY":  "",
		"GEMINI_API_KEY":     "",
		"GAME_MONTHLY_LIMIT": "1",
	}))
	admin := client.Create(factories.User, func(user *models.User) {
		user.IsAdmin = true
	})
	client.Create(factories.Game.For(admin))

	client.ActingAs(&admin).WithoutRedirects().
		PostJSON("/games", gamePayload(5)).
		AssertStatus(302)

	count, err := model.Query[models.Game]().WhereEq("user_id", admin.ID).Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if count != 2 {
		t.Fatalf("expected admin to own 2 games, got %d", count)
	}

	client.ActingAs(&admin).Get("/games/create").
		AssertOK().
		AssertInertia("games/Create").
		AssertProp("quota.limit", 0)
}

func TestAdminEmailsEnvironmentGetsUnlimitedGames(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"OPENAI_API_KEY":     "test-openai-key",
		"ANTHROPIC_API_KEY":  "",
		"GEMINI_API_KEY":     "",
		"GAME_MONTHLY_LIMIT": "1",
		"ADMIN_EMAILS":       "owner@example.com, other@example.com",
	}))
	user := client.Create(factories.User, func(user *models.User) {
		user.Email = "owner@example.com"
	})
	client.Create(factories.Game.For(user))

	client.ActingAs(&user).WithoutRedirects().
		PostJSON("/games", gamePayload(5)).
		AssertStatus(302)

	count, err := model.Query[models.Game]().WhereEq("user_id", user.ID).Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if count != 2 {
		t.Fatalf("expected admin email user to own 2 games, got %d", count)
	}
}

func TestCreateAndStartGameDispatchesRunner(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"OPENAI_API_KEY":    "test-openai-key",
		"ANTHROPIC_API_KEY": "",
		"GEMINI_API_KEY":    "",
	}))
	user := client.Create(factories.User)
	queued := queuetest.New(client)
	payload := gamePayload(5)
	payload["start"] = true

	client.ActingAs(&user).WithoutRedirects().PostJSON("/games", payload).AssertStatus(302)

	created, err := model.Query[models.Game]().WhereEq("user_id", user.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	queued.AssertPushed(func(job queuetest.Job[jobs.RunGame]) bool {
		return job.Job.GameID == created.ID
	})
}

func TestGameIndexCanFilterToMyGames(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	other := client.Create(factories.User)
	own := client.Create(factories.Game.For(owner), func(g *models.Game) {
		g.Name = "Moonlit Hollow"
	})
	client.Create(factories.Game.For(other), func(g *models.Game) {
		g.Name = "Crimson Verdict"
	})

	client.Get("/games").
		AssertOK().
		AssertInertia("games/Index").
		AssertProp("filter", "public").
		AssertPropCount("games", 2)

	client.ActingAs(&owner).Get("/games?filter=mine").
		AssertOK().
		AssertInertia("games/Index").
		AssertProp("filter", "mine").
		AssertPropCount("games", 1).
		AssertProp("games.0.id", own.ID)

	client.Get("/games?filter=mine").
		AssertOK().
		AssertInertia("games/Index").
		AssertProp("filter", "public").
		AssertPropCount("games", 2)
}

func TestCreatePagePrefillsPlayersFromExistingGame(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"OPENAI_API_KEY":    "test-openai-key",
		"ANTHROPIC_API_KEY": "",
		"GEMINI_API_KEY":    "",
	}))
	user := client.Create(factories.User)
	source := client.Create(factories.Game.For(user), func(g *models.Game) {
		g.Name = "Moonlit Hollow"
	})
	for i := 0; i < 5; i++ {
		client.Create(factories.Player.For(source).State(factories.PlayerOrder(i)), func(p *models.Player) {
			p.Name = "Seat " + string(rune('A'+i))
			p.Provider = "openai"
			p.ModelName = "gpt-6.2-sol"
			p.Personality = "Calm and analytical"
		})
	}

	client.ActingAs(&user).Get("/games/create?from="+source.ID).
		AssertOK().
		AssertInertia("games/Create").
		AssertPropCount("initialPlayers", 5).
		AssertProp("initialPlayers.0.name", "Seat A").
		AssertProp("initialPlayers.0.provider", "openai").
		AssertProp("initialPlayers.0.model", "gpt-6.2-sol")
}

func TestPruneGamesDeletesOldGamesAndAudio(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	oldGame := client.Create(factories.Game.For(user), func(g *models.Game) {
		g.Name = "Old Table"
	})
	recentGame := client.Create(factories.Game.For(user), func(g *models.Game) {
		g.Name = "Recent Table"
	})
	oldTime := time.Now().AddDate(0, 0, -40)
	if _, err := db.Table("games").WhereEq("id", oldGame.ID).Update(client.Context(), db.Values{"created_at": oldTime}); err != nil {
		t.Fatal(err)
	}

	client.Command("games:prune --days=30").AssertSuccessful()

	count, err := model.Query[models.Game]().WhereEq("id", oldGame.ID).Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatal("expected old game to be deleted")
	}
	count, err = model.Query[models.Game]().WhereEq("id", recentGame.ID).Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatal("expected recent game to remain")
	}
}
