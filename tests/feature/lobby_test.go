package feature_test

import (
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/database/factories"
	"app/game"
	"app/jobs"
	"app/models"
	"app/tests"
)

func TestCreateLobbyWithHumanSeats(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"OPENAI_API_KEY":    "test-openai-key",
		"ANTHROPIC_API_KEY": "",
		"GEMINI_API_KEY":    "",
	}))
	user := client.Create(factories.User)
	players := make([]map[string]string, 0, 5)
	players = append(players,
		map[string]string{"name": "Open one", "controller": "human"},
		map[string]string{"name": "Open two", "controller": "human"},
	)
	for i := 0; i < 3; i++ {
		players = append(players, map[string]string{
			"name":        "AI player",
			"controller":  "ai",
			"provider":    "openai",
			"model":       "gpt-6.2-sol",
			"personality": "Calm",
		})
	}

	client.ActingAs(&user).WithoutRedirects().
		PostJSON("/games", map[string]any{"players": players, "start": false}).
		AssertStatus(302)

	gameModel, err := model.Query[models.Game]().WhereEq("user_id", user.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	seats, err := model.Query[models.Player]().
		WhereEq("game_id", gameModel.ID).
		OrderBy("order").
		Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(seats) != 5 {
		t.Fatalf("seats = %d, want 5", len(seats))
	}
	for i := 0; i < 2; i++ {
		if seats[i].Controller != models.PlayerControllerHuman {
			t.Fatalf("seat %d controller = %q", i, seats[i].Controller)
		}
		if seats[i].Provider != "" || seats[i].ModelName != "" || seats[i].Personality != "" {
			t.Fatalf("human seat %d should not have AI settings: %+v", i, seats[i])
		}
	}
	for i := 2; i < 5; i++ {
		if seats[i].Controller != models.PlayerControllerAI {
			t.Fatalf("seat %d controller = %q", i, seats[i].Controller)
		}
	}

	client.ActingAs(&user).Get("/games/"+gameModel.ID).
		AssertOK().
		AssertInertia("games/Show").
		AssertProp("game.players.0.controller", "human").
		AssertProp("game.players.0.user_id", user.ID).
		AssertProp("game.players.1.user_id", nil).
		AssertProp("game.players.2.controller", "ai")
}

func TestCreateLobbyWithHumanSeatsIgnoresStartAndSeatsHost(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"OPENAI_API_KEY":    "test-openai-key",
		"ANTHROPIC_API_KEY": "",
		"GEMINI_API_KEY":    "",
	}))
	user := client.Create(factories.User)
	players := make([]map[string]string, 0, 5)
	players = append(players, map[string]string{"name": "Open seat", "controller": "human"})
	for i := 0; i < 4; i++ {
		players = append(players, map[string]string{
			"name":        "AI player",
			"controller":  "ai",
			"provider":    "openai",
			"model":       "gpt-6.2-sol",
			"personality": "Calm",
		})
	}

	client.ActingAs(&user).WithoutRedirects().
		PostJSON("/games", map[string]any{"players": players, "start": true}).
		AssertStatus(302)
	gameModel, err := model.Query[models.Game]().WhereEq("user_id", user.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if gameModel.Status != models.StatusPending {
		t.Fatalf("status = %s, want pending lobby", gameModel.Status)
	}
	seat, err := model.Query[models.Player]().
		WhereEq("game_id", gameModel.ID).
		WhereEq("controller", string(models.PlayerControllerHuman)).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if seat.UserID == nil || *seat.UserID != user.ID {
		t.Fatalf("host seat user = %v, want %s", seat.UserID, user.ID)
	}
}

func TestHumansCanJoinReadyAndLeaveLobbySeats(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	other := client.Create(factories.User, func(u *models.User) { u.Name = "Alice Example" })
	third := client.Create(factories.User, func(u *models.User) { u.Name = "Bob Example" })
	fourth := client.Create(factories.User)
	queued := queuetest.New(client)

	gameModel := client.Create(factories.Game.For(owner), func(g *models.Game) {
		g.Status = models.StatusPending
		g.Phase = models.PhaseLobby
	})
	for i := 0; i < 5; i++ {
		controller := models.PlayerControllerAI
		if i < 2 {
			controller = models.PlayerControllerHuman
		}
		client.Create(factories.Player.For(gameModel).State(factories.PlayerOrder(i)), func(p *models.Player) {
			p.Controller = controller
			if controller == models.PlayerControllerHuman {
				p.Provider = ""
				p.ModelName = ""
				p.Personality = ""
			}
		})
	}

	client.ActingAs(&other).WithoutRedirects().Post("/games/"+gameModel.ID+"/join", nil).AssertStatus(302)
	client.ActingAs(&third).WithoutRedirects().Post("/games/"+gameModel.ID+"/join", nil).AssertStatus(302)

	seats, err := model.Query[models.Player]().
		WhereEq("game_id", gameModel.ID).
		WhereEq("controller", string(models.PlayerControllerHuman)).
		OrderBy("order").
		Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if seats[0].UserID == nil || *seats[0].UserID != other.ID || seats[0].Name != "Alice Example" {
		t.Fatalf("first seat = user:%v name:%q", seats[0].UserID, seats[0].Name)
	}
	if seats[1].UserID == nil || *seats[1].UserID != third.ID || seats[1].Name != "Bob Example" {
		t.Fatalf("second seat = user:%v name:%q", seats[1].UserID, seats[1].Name)
	}

	// Claiming twice does not take another seat.
	client.ActingAs(&other).WithoutRedirects().Post("/games/"+gameModel.ID+"/join", nil).AssertStatus(302)
	count, err := model.Query[models.Player]().
		WhereEq("game_id", gameModel.ID).
		WhereEq("user_id", other.ID).
		Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("other seats = %d, want 1", count)
	}

	// No open seats left.
	client.ActingAs(&fourth).From("/games/"+gameModel.ID).
		PostJSON("/games/"+gameModel.ID+"/join", map[string]any{}).
		AssertStatus(422).
		AssertInvalid("seat")

	// Seated users can toggle ready; non-seated users cannot.
	client.ActingAs(&other).WithoutRedirects().PostJSON("/games/"+gameModel.ID+"/ready", map[string]any{"ready": true}).
		AssertStatus(302)
	seat, err := model.Find[models.Player](client.Context(), seats[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	if seat.ReadyAt == nil {
		t.Fatal("expected seat to be ready")
	}
	client.ActingAs(&other).WithoutRedirects().PostJSON("/games/"+gameModel.ID+"/ready", map[string]any{"ready": false}).
		AssertStatus(302)
	seat, err = model.Find[models.Player](client.Context(), seats[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	if seat.ReadyAt != nil {
		t.Fatal("expected seat not to be ready")
	}
	client.ActingAs(&fourth).PostJSON("/games/"+gameModel.ID+"/ready", map[string]any{"ready": true}).
		AssertStatus(422).
		AssertInvalid("seat")

	// Leaving releases the seat.
	client.ActingAs(&other).WithoutRedirects().Delete("/games/" + gameModel.ID + "/seat").
		AssertStatus(302)
	seat, err = model.Find[models.Player](client.Context(), seats[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	if seat.UserID != nil || seat.ReadyAt != nil || seat.Name != "Open seat" {
		t.Fatalf("released seat = user:%v ready:%v name:%q", seat.UserID, seat.ReadyAt, seat.Name)
	}

	// Starting a human-seat lobby is blocked until human play is implemented.
	client.ActingAs(&owner).From("/games/"+gameModel.ID).
		Post("/games/"+gameModel.ID+"/start", nil).
		AssertRedirect("/games/" + gameModel.ID).
		AssertInvalid("players")
	queued.AssertNotPushed[jobs.RunGame]()
}

func TestHomepageListsJoinableHumanLobbies(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	openLobby := client.Create(factories.Game.For(owner), func(g *models.Game) {
		g.Status = models.StatusPending
		g.Phase = models.PhaseLobby
	})
	client.Create(factories.Player.For(openLobby), func(p *models.Player) {
		p.Controller = models.PlayerControllerHuman
		p.Provider = ""
		p.ModelName = ""
		p.Personality = ""
	})
	aiOnly := client.Create(factories.Game.For(owner), func(g *models.Game) {
		g.Status = models.StatusPending
		g.Phase = models.PhaseLobby
	})
	client.Create(factories.Player.For(aiOnly))

	client.Get("/").
		AssertOK().
		AssertInertia("Welcome").
		AssertPropCount("joinableGames", 1).
		AssertProp("joinableGames.0.id", openLobby.ID)

	// Once the only human seat is claimed there is nothing to join.
	claimant := client.Create(factories.User)
	client.Create(factories.Player.For(openLobby), func(p *models.Player) {
		p.Controller = models.PlayerControllerAI
	})
	seat, err := model.Query[models.Player]().
		WhereEq("game_id", openLobby.ID).
		WhereEq("controller", string(models.PlayerControllerHuman)).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if err := game.ClaimFirstHumanSeat(client.Context(), openLobby.ID, &claimant); err != nil {
		t.Fatal(err)
	}
	client.Refresh(&seat)
	if seat.UserID == nil || *seat.UserID != claimant.ID || seat.ReadyAt == nil {
		t.Fatalf("claimed seat = %+v", seat)
	}
	client.Get("/").
		AssertOK().
		AssertInertia("Welcome").
		AssertPropCount("joinableGames", 0)
}
