package feature_test

import (
	"encoding/json"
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

type viewerStateResponse struct {
	ViewerPlayerID *string `json:"viewer_player_id"`
	HowlState      *struct {
		Phase         string `json:"phase"`
		CurrentPrompt *struct {
			PlayerID string `json:"player_id"`
		} `json:"current_prompt"`
		MyPrompt *struct {
			PlayerID string `json:"player_id"`
		} `json:"my_prompt"`
		Players []struct {
			ID    string  `json:"id"`
			Order int     `json:"order"`
			Role  *string `json:"role"`
		} `json:"players"`
		MyResults []struct {
			Kind  string `json:"kind"`
			Label string `json:"label"`
			Night int    `json:"night"`
		} `json:"my_results"`
		CategoryCounts map[string]int `json:"category_counts"`
	} `json:"howl_state"`
}

func TestHowlNightViewerFilteringAndPlayerActions(t *testing.T) {
	client := tests.New(t)
	keeper := client.Create(factories.User)
	users := make([]models.User, 0, 5)
	for i := 0; i < 5; i++ {
		users = append(users, client.Create(factories.User))
	}
	gameModel := client.Create(factories.Game.For(keeper), func(g *models.Game) {
		g.SettingID = settings.StarterWerewolvesID
		g.SettingVersion = "1"
		g.RulesetVersion = "v1"
		g.KeeperMode = string(models.KeeperModeHuman)
		g.KeeperUserID = &keeper.ID
		g.Visibility = string(models.VisibilityPublic)
		g.ObservationMode = string(models.ObservationPublic)
	})
	seats := make([]models.Player, 0, 5)
	for i := 0; i < 5; i++ {
		seats = append(seats, client.Create(factories.Player.For(gameModel).State(factories.PlayerOrder(i)), func(p *models.Player) {
			p.Controller = models.PlayerControllerHuman
			p.UserID = &users[i].ID
			p.Provider = ""
			p.ModelName = ""
			p.Personality = ""
		}))
	}
	roles := db.NewJSON([]string{
		string(settings.RoleWerewolf),
		string(settings.RoleSeer),
		string(settings.RoleBodyguard),
		string(settings.RoleHunter),
		string(settings.RoleAmnesiac),
	})
	gameModel.SetupRoles = &roles
	if err := model.Save(client.Context(), &gameModel); err != nil {
		t.Fatal(err)
	}
	if _, err := actions.StartHowlNightGame(client.Context(), &gameModel); err != nil {
		t.Fatalf("start: %v", err)
	}
	loadState := func() *table.Game {
		t.Helper()
		client.Refresh(&gameModel)
		state, err := actions.LoadHowlNightGame(client.Context(), &gameModel)
		if err != nil {
			t.Fatal(err)
		}
		return state
	}

	// Keeper sees the full hidden cast and the awake queue.
	res := client.ActingAs(&keeper).Get("/api/games/" + gameModel.ID + "/state").AssertOK()
	var keeperView viewerStateResponse
	if err := json.Unmarshal([]byte(res.Body), &keeperView); err != nil {
		t.Fatal(err)
	}
	if keeperView.HowlState == nil {
		t.Fatal("keeper should receive howl_state")
	}
	if keeperView.HowlState.CategoryCounts["pack"]+keeperView.HowlState.CategoryCounts["villager"]+keeperView.HowlState.CategoryCounts["misled"] != 5 {
		t.Fatalf("category counts = %+v, want 5 total", keeperView.HowlState.CategoryCounts)
	}
	for _, player := range keeperView.HowlState.Players {
		if player.Role == nil || *player.Role == "" {
			t.Fatalf("keeper should see role for %s", player.ID)
		}
	}

	// A player only sees their own role and never the Keeper prompt queue.
	seatUser := users[0]
	res = client.ActingAs(&seatUser).Get("/api/games/" + gameModel.ID + "/state").AssertOK()
	var playerView viewerStateResponse
	if err := json.Unmarshal([]byte(res.Body), &playerView); err != nil {
		t.Fatal(err)
	}
	if playerView.HowlState == nil {
		t.Fatal("player should receive howl_state")
	}
	for _, player := range playerView.HowlState.Players {
		if player.ID == seats[0].ID {
			if player.Role == nil || *player.Role == "" {
				t.Fatal("player should see own role")
			}
		} else if player.Role != nil {
			t.Fatalf("player saw role for %s", player.ID)
		}
	}
	if playerView.HowlState.CurrentPrompt != nil {
		t.Fatal("player must not receive Keeper current_prompt")
	}

	// Spectator sees no roles or prompts.
	res = client.Get("/api/games/" + gameModel.ID + "/state").AssertOK()
	var spectatorView viewerStateResponse
	if err := json.Unmarshal([]byte(res.Body), &spectatorView); err != nil {
		t.Fatal(err)
	}
	for _, player := range spectatorView.HowlState.Players {
		if player.Role != nil {
			t.Fatalf("spectator saw role for %s", player.ID)
		}
	}
	if spectatorView.HowlState.CurrentPrompt != nil || spectatorView.HowlState.MyPrompt != nil {
		t.Fatal("spectator must not see prompts")
	}

	// Walk night prompts as each seated player through the player action endpoint.
	userForSeat := map[string]*models.User{}
	for i := range seats {
		userForSeat[seats[i].ID] = &users[i]
	}
	for steps := 0; steps < 20; steps++ {
		state := loadState()
		prompt := state.CurrentNightPrompt()
		if prompt == nil {
			break
		}
		actorUser := userForSeat[prompt.PlayerID]
		target := ""
		if len(prompt.TargetIDs) > 0 {
			target = prompt.TargetIDs[0]
		}
		payload := map[string]any{
			"type":      "night_action",
			"player_id": prompt.PlayerID,
			"target_id": target,
		}
		if target == "" {
			payload["skip"] = true
		}
		client.ActingAs(actorUser).WithoutRedirects().PostJSON("/games/"+gameModel.ID+"/actions", payload).AssertStatus(302)
	}

	// Keeper resolves night and opens the day.
	client.ActingAs(&keeper).PostJSON("/api/games/"+gameModel.ID+"/keeper/actions", map[string]any{"type": "resolve_night"}).AssertOK()
	state := loadState()
	if state.PendingHunterID != "" {
		hunterUser := userForSeat[state.PendingHunterID]
		var target string
		for _, player := range state.Players {
			if player.Alive && player.ID != state.PendingHunterID {
				target = player.ID
				break
			}
		}
		client.ActingAs(hunterUser).WithoutRedirects().PostJSON("/games/"+gameModel.ID+"/actions", map[string]any{
			"type":      "hunter_shot",
			"target_id": target,
		}).AssertStatus(302)
	}
	client.ActingAs(&keeper).PostJSON("/api/games/"+gameModel.ID+"/keeper/actions", map[string]any{"type": "start_day"}).AssertOK()

	state = loadState()
	if state.Phase != table.PhaseDay && state.Phase != table.PhaseGameOver {
		t.Fatalf("phase = %s, want day", state.Phase)
	}
	if state.Phase == table.PhaseGameOver {
		return
	}

	// The Seer receives their private night result in their own viewer state.
	var seerUser *models.User
	for _, player := range state.Players {
		if player.Role != settings.RoleSeer {
			continue
		}
		for i := range seats {
			if seats[i].ID == player.ID {
				seerUser = &users[i]
			}
		}
	}
	if seerUser == nil {
		t.Fatal("seer seat not found")
	}
	res = client.ActingAs(seerUser).Get("/api/games/" + gameModel.ID + "/state").AssertOK()
	var seerView viewerStateResponse
	if err := json.Unmarshal([]byte(res.Body), &seerView); err != nil {
		t.Fatal(err)
	}
	if seerView.HowlState == nil || len(seerView.HowlState.MyResults) == 0 {
		t.Fatal("seer should receive their private night result in howl_state")
	}
	if seerView.HowlState.MyResults[0].Kind != "seer" || seerView.HowlState.MyResults[0].Label == "" || seerView.HowlState.MyResults[0].Night != 1 {
		t.Fatalf("seer result = %+v", seerView.HowlState.MyResults[0])
	}

	// A player can speak via the player action endpoint.
	client.ActingAs(&users[0]).WithoutRedirects().PostJSON("/games/"+gameModel.ID+"/actions", map[string]any{
		"type":    "discussion",
		"message": "I think we should compare what we know.",
	}).AssertStatus(302)
	state = loadState()
	foundSpeech := false
	for _, event := range state.Events {
		if event.Type == "discussion" && event.Message == "I think we should compare what we know." {
			foundSpeech = true
		}
	}
	if !foundSpeech {
		t.Fatal("player discussion event missing")
	}

	// Living players can open a charge and cast votes.
	var accuser, accused *table.Player
	for _, player := range state.Players {
		if !player.Alive {
			continue
		}
		if accuser == nil {
			accuser = player
			continue
		}
		if accused == nil {
			accused = player
		}
	}
	if accuser == nil || accused == nil {
		t.Fatal("need two living players to charge")
	}
	client.ActingAs(userForSeat[accuser.ID]).WithoutRedirects().PostJSON("/games/"+gameModel.ID+"/actions", map[string]any{
		"type":      "open_charge",
		"target_id": accused.ID,
	}).AssertStatus(302)
	state = loadState()
	if state.ActiveCharge == nil {
		t.Fatal("charge should be open")
	}
	accusedDefense := false
	for _, voter := range state.Players {
		if !voter.Alive {
			continue
		}
		if voter.ID == state.ActiveCharge.AccusedID {
			client.ActingAs(userForSeat[voter.ID]).WithoutRedirects().PostJSON("/games/"+gameModel.ID+"/actions", map[string]any{
				"type":    "defend",
				"message": "I can explain everything.",
			}).AssertStatus(302)
			accusedDefense = true
		}
	}
	if !accusedDefense {
		t.Fatal("accused player not found for defense")
	}
	state = loadState()
	if state.ActiveCharge == nil || !state.ActiveCharge.Defended {
		t.Fatal("charge defense was not recorded")
	}
	for _, voter := range state.Players {
		if !voter.Alive {
			continue
		}
		client.ActingAs(userForSeat[voter.ID]).WithoutRedirects().PostJSON("/games/"+gameModel.ID+"/actions", map[string]any{
			"type": "cast_vote",
			"vote": "yes",
		}).AssertStatus(302)
	}
	client.ActingAs(&keeper).PostJSON("/api/games/"+gameModel.ID+"/keeper/actions", map[string]any{"type": "resolve_charge"}).AssertOK()
	state = loadState()
	if state.Status != table.StatusFinished && !state.BanishmentUsedToday {
		t.Fatal("expected successful charge to banish the accused")
	}
}
