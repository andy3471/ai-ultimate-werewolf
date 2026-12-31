package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestActiveHumanGameFiltersRolesAndPrivateEvents(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	human := client.Create(factories.User)
	other := client.Create(factories.User)
	gameModel := client.Create(factories.Game.For(owner), func(g *models.Game) {
		g.Status = models.StatusRunning
		g.Phase = models.PhaseDayDiscussion
		g.Round = 1
		g.Visibility = string(models.VisibilityPublic)
		g.ObservationMode = string(models.ObservationPublic)
	})

	makePlayer := func(order int, controller models.PlayerController, role models.GameRole, alive bool, userID *string) models.Player {
		return client.Create(factories.Player.For(gameModel).State(factories.PlayerOrder(order)), func(p *models.Player) {
			p.Controller = controller
			p.Role = &role
			p.IsAlive = alive
			p.UserID = userID
		})
	}
	humanSeat := makePlayer(0, models.PlayerControllerHuman, models.RoleVillager, true, &human.ID)
	wolfSeat := makePlayer(1, models.PlayerControllerAI, models.RoleWerewolf, true, nil)
	deadSeat := makePlayer(2, models.PlayerControllerAI, models.RoleSeer, false, nil)
	makePlayer(3, models.PlayerControllerAI, models.RoleBodyguard, true, nil)

	thinking := "private thought"
	publicData := db.NewJSON(map[string]any{
		"message":  "Let's talk.",
		"thinking": thinking,
	})
	publicEvent := models.GameEvent{
		GameID:        gameModel.ID,
		Round:         1,
		Phase:         "day_discussion",
		Type:          "discussion",
		ActorPlayerID: &wolfSeat.ID,
		Data:          &publicData,
		IsPublic:      true,
	}
	if err := model.Create(client.Context(), &publicEvent); err != nil {
		t.Fatal(err)
	}
	humanData := db.NewJSON(map[string]any{"message": "I am speaking."})
	humanEvent := models.GameEvent{
		GameID:        gameModel.ID,
		Round:         1,
		Phase:         "day_discussion",
		Type:          "discussion",
		ActorPlayerID: &humanSeat.ID,
		Data:          &humanData,
		IsPublic:      true,
	}
	if err := model.Create(client.Context(), &humanEvent); err != nil {
		t.Fatal(err)
	}
	privateData := db.NewJSON(map[string]any{"result": "secret"})
	privateOwn := models.GameEvent{
		GameID:        gameModel.ID,
		Round:         1,
		Phase:         "day_discussion",
		Type:          "seer_investigate",
		ActorPlayerID: &humanSeat.ID,
		Data:          &privateData,
		IsPublic:      false,
	}
	if err := model.Create(client.Context(), &privateOwn); err != nil {
		t.Fatal(err)
	}
	privateOtherData := db.NewJSON(map[string]any{"result": "wolf secret"})
	privateOther := models.GameEvent{
		GameID:        gameModel.ID,
		Round:         1,
		Phase:         "day_discussion",
		Type:          "seer_investigate",
		ActorPlayerID: &wolfSeat.ID,
		Data:          &privateOtherData,
		IsPublic:      false,
	}
	if err := model.Create(client.Context(), &privateOther); err != nil {
		t.Fatal(err)
	}
	_ = deadSeat

	client.ActingAs(&human).Get("/api/games/"+gameModel.ID+"/state").
		AssertOK().
		AssertJSONPath("viewer_player_id", humanSeat.ID).
		AssertJSONPath("players.0.role", string(models.RoleVillager)).
		AssertJSONPath("players.1.role", nil).
		AssertJSONPath("players.2.role", string(models.RoleSeer)).
		AssertJSONPath("players.3.role", nil).
		AssertJSONCount("events", 3).
		AssertDontSee("private thought").
		AssertDontSee("wolf secret")

	client.ActingAs(&other).Get("/api/games/"+gameModel.ID+"/state").
		AssertOK().
		AssertJSONPath("viewer_player_id", nil).
		AssertJSONPath("players.0.role", nil).
		AssertJSONPath("players.1.role", nil).
		AssertJSONPath("players.2.role", string(models.RoleSeer)).
		AssertJSONCount("events", 2)

	client.Get("/games/"+gameModel.ID).
		AssertOK().
		AssertInertia("games/Show").
		AssertProp("game.players.0.role", nil).
		AssertProp("game.players.2.role", string(models.RoleSeer))

	// Finished human games reveal everything for public replay.
	gameModel.Status = models.StatusFinished
	if err := model.Save(client.Context(), &gameModel); err != nil {
		t.Fatal(err)
	}
	client.Get("/api/games/"+gameModel.ID+"/state").
		AssertOK().
		AssertJSONPath("players.1.role", string(models.RoleWerewolf)).
		AssertJSONCount("events", 4)
}

func TestActiveAIGameKeepsFullStateCompatibility(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	gameModel := client.Create(factories.Game.For(owner), func(g *models.Game) {
		g.Status = models.StatusRunning
		g.Phase = models.PhaseDayDiscussion
		g.Round = 1
		g.Visibility = string(models.VisibilityPublic)
		g.ObservationMode = string(models.ObservationPublic)
	})
	role := models.RoleWerewolf
	player := client.Create(factories.Player.For(gameModel), func(p *models.Player) {
		p.Role = &role
	})

	client.Get("/api/games/"+gameModel.ID+"/state").
		AssertOK().
		AssertJSONPath("viewer_player_id", nil).
		AssertJSONPath("players.0.id", player.ID).
		AssertJSONPath("players.0.role", string(models.RoleWerewolf))
}
