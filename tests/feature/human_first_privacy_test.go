package feature_test

import (
	"encoding/json"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func humanOnlyPayload(names ...string) map[string]any {
	players := make([]map[string]string, 0, len(names))
	for _, name := range names {
		players = append(players, map[string]string{"name": name})
	}
	return map[string]any{"players": players, "start": true}
}

func TestDefaultCreateIsHumanFirstPrivateLobby(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"OPENAI_API_KEY":    "",
		"ANTHROPIC_API_KEY": "",
		"GEMINI_API_KEY":    "",
	}))
	owner := client.Create(factories.User)

	client.ActingAs(&owner).WithoutRedirects().
		PostJSON("/games", humanOnlyPayload("Alice", "Bob", "Cara", "Dan", "Eve")).
		AssertStatus(302)

	gameModel, err := model.Query[models.Game]().WhereEq("user_id", owner.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if gameModel.Status != models.StatusPending || gameModel.Phase != models.PhaseLobby {
		t.Fatalf("status/phase = %s/%s, want pending/lobby (human seats must create a lobby)", gameModel.Status, gameModel.Phase)
	}
	if gameModel.Visibility != string(models.VisibilityPrivate) ||
		gameModel.ObservationMode != string(models.ObservationParticipants) ||
		gameModel.KeeperMode != string(models.KeeperModeHuman) {
		t.Fatalf("privacy defaults = visibility:%q observation:%q keeper:%q", gameModel.Visibility, gameModel.ObservationMode, gameModel.KeeperMode)
	}
	if gameModel.SetupMode != string(models.SetupModeRecommended) {
		t.Fatalf("setup mode = %q, want recommended", gameModel.SetupMode)
	}
	if gameModel.KeeperUserID == nil || *gameModel.KeeperUserID != owner.ID {
		t.Fatalf("keeper user = %v, want host %s", gameModel.KeeperUserID, owner.ID)
	}
	seats, err := model.Query[models.Player]().WhereEq("game_id", gameModel.ID).OrderBy("order").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(seats) != 5 {
		t.Fatalf("seats = %d, want 5", len(seats))
	}
	for i, seat := range seats {
		if seat.Controller != models.PlayerControllerHuman {
			t.Fatalf("seat %d controller = %q, want human", i, seat.Controller)
		}
		if seat.Provider != "" || seat.ModelName != "" || seat.Personality != "" {
			t.Fatalf("human seat %d has AI config: %+v", i, seat)
		}
	}
	if seats[0].UserID == nil || *seats[0].UserID != owner.ID || seats[0].ReadyAt == nil {
		t.Fatalf("host seat = %+v", seats[0])
	}
	for i := 1; i < len(seats); i++ {
		if seats[i].UserID != nil {
			t.Fatalf("seat %d should be open, got user %v", i, *seats[i].UserID)
		}
	}

	client.ActingAs(&owner).Get("/games/"+gameModel.ID).
		AssertOK().
		AssertInertia("games/Show").
		AssertProp("canManage", true).
		AssertProp("canJoin", true)
}

func TestPrivateHumanGameAccessRequiresShareLinks(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"OPENAI_API_KEY":    "",
		"ANTHROPIC_API_KEY": "",
		"GEMINI_API_KEY":    "",
	}))
	owner := client.Create(factories.User)
	outsider := client.Create(factories.User)
	joiner := client.Create(factories.User)
	watcher := client.Create(factories.User)

	client.ActingAs(&owner).WithoutRedirects().
		PostJSON("/games", humanOnlyPayload("Host", "Seat Two", "Seat Three", "Seat Four", "Seat Five")).
		AssertStatus(302)
	gameModel, err := model.Query[models.Game]().WhereEq("user_id", owner.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	// Private games are hidden from public listings and from non-participants.
	client.Get("/").
		AssertOK().
		AssertInertia("Welcome").
		AssertPropCount("joinableGames", 0)
	client.Get("/games").
		AssertOK().
		AssertInertia("games/Index").
		AssertPropCount("games", 0)
	client.ActingAs(&owner).Get("/games?filter=mine").
		AssertOK().
		AssertInertia("games/Index").
		AssertPropCount("games", 1)

	client.ActingAs(&outsider).Get("/games/" + gameModel.ID).AssertStatus(404)
	client.ActingAs(&outsider).Get("/api/games/" + gameModel.ID + "/state").AssertStatus(404)
	client.ActingAs(&outsider).PostJSON("/games/"+gameModel.ID+"/join", map[string]any{}).AssertStatus(404)

	// Only the game manager can create share links.
	client.ActingAs(&outsider).PostJSON("/games/"+gameModel.ID+"/share-links", map[string]any{"scope": "join"}).AssertForbidden()
	client.ActingAs(&owner).PostJSON("/games/"+gameModel.ID+"/share-links", map[string]any{"scope": "bogus"}).AssertStatus(422)

	joinLink := createShareLink(t, client.ActingAs(&owner), gameModel.ID, "join")
	if !strings.Contains(joinLink.URL, "/share/") {
		t.Fatalf("join link url = %q", joinLink.URL)
	}

	// A valid join link grants access and lets the invitee claim an open seat.
	client.WithoutRedirects().Get("/share/" + joinLink.Token).AssertStatus(302)
	client.ActingAs(&joiner).Get("/games/" + gameModel.ID).AssertOK()
	client.ActingAs(&joiner).Get("/api/games/" + gameModel.ID + "/state").AssertOK()
	client.ActingAs(&joiner).WithoutRedirects().Post("/games/"+gameModel.ID+"/join", nil).AssertStatus(302)
	count, err := model.Query[models.Player]().
		WhereEq("game_id", gameModel.ID).
		WhereEq("user_id", joiner.ID).
		Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("joiner seats = %d, want 1", count)
	}

	// A watch link can view but cannot claim a seat in a private game.
	watchLink := createShareLink(t, client.ActingAs(&owner), gameModel.ID, "watch")
	client.WithoutRedirects().Get("/share/" + watchLink.Token).AssertStatus(302)
	client.ActingAs(&watcher).Get("/games/" + gameModel.ID).AssertOK()
	client.ActingAs(&watcher).Get("/api/games/" + gameModel.ID + "/state").AssertOK()
	client.ActingAs(&watcher).PostJSON("/games/"+gameModel.ID+"/join", map[string]any{}).AssertStatus(404)

	// Owner can see active links and revoke them.
	client.ActingAs(&owner).Get("/games/"+gameModel.ID).
		AssertOK().
		AssertInertia("games/Show").
		AssertPropCount("shareLinks", 2)
	client.ActingAs(&owner).Delete("/games/" + gameModel.ID + "/share-links/" + watchLink.ID).AssertOK()
	client.Get("/share/" + watchLink.Token).AssertStatus(404)
}

func TestPublicHumanRunningGameNeedsExplicitObservation(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	outsider := client.Create(factories.User)
	gameModel := client.Create(factories.Game.For(owner), func(g *models.Game) {
		g.Status = models.StatusRunning
		g.Phase = models.PhaseDayDiscussion
		g.Round = 1
		g.Visibility = string(models.VisibilityPublic)
		g.ObservationMode = string(models.ObservationParticipants)
	})
	client.Create(factories.Player.For(gameModel), func(p *models.Player) {
		p.Controller = models.PlayerControllerHuman
		p.UserID = &owner.ID
	})
	client.Create(factories.Player.For(gameModel))

	client.ActingAs(&outsider).Get("/games/" + gameModel.ID).AssertStatus(404)
	client.ActingAs(&outsider).Get("/api/games/" + gameModel.ID + "/state").AssertStatus(404)
	client.ActingAs(&owner).Get("/games/" + gameModel.ID).AssertOK()

	gameModel.ObservationMode = string(models.ObservationPublic)
	if err := model.Save(client.Context(), &gameModel); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&outsider).Get("/games/" + gameModel.ID).AssertOK()
	client.ActingAs(&outsider).Get("/api/games/" + gameModel.ID + "/state").AssertOK()
}

type shareLinkResponse struct {
	ID    string `json:"id"`
	Scope string `json:"scope"`
	URL   string `json:"url"`
	Token string `json:"-"`
}

func createShareLink(t *testing.T, client *laraveltest.Client, gameID, scope string) shareLinkResponse {
	t.Helper()
	res := client.PostJSON("/games/"+gameID+"/share-links", map[string]any{"scope": scope}).AssertOK()
	var created shareLinkResponse
	if err := json.Unmarshal([]byte(res.Body), &created); err != nil {
		t.Fatal(err)
	}
	if created.ID == "" || created.URL == "" {
		t.Fatalf("share link response = %+v", created)
	}
	parts := strings.Split(created.URL, "/")
	created.Token = parts[len(parts)-1]
	if created.Token == "" {
		t.Fatalf("could not parse share token from %q", created.URL)
	}
	return created
}

func TestShareLinkRedirectsToGame(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	client.ActingAs(&owner).WithoutRedirects().
		PostJSON("/games", humanOnlyPayload("A", "B", "C", "D", "E")).
		AssertStatus(302)
	gameModel, err := model.Query[models.Game]().WhereEq("user_id", owner.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	link := createShareLink(t, client.ActingAs(&owner), gameModel.ID, "join")
	url, _ := url.Parse("/share/" + link.Token)
	client.WithoutRedirects().Get(url.Path).AssertRedirectToRoute("games.show", gameModel.ID)
}

func TestKeeperChoiceSetupModePersists(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"OPENAI_API_KEY":    "",
		"ANTHROPIC_API_KEY": "",
		"GEMINI_API_KEY":    "",
	}))
	owner := client.Create(factories.User)
	payload := humanOnlyPayload("A", "B", "C", "D", "E")
	payload["setup_mode"] = "keeper_choice"
	client.ActingAs(&owner).WithoutRedirects().PostJSON("/games", payload).AssertStatus(302)
	gameModel, err := model.Query[models.Game]().WhereEq("user_id", owner.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if gameModel.SetupMode != string(models.SetupModeKeeperChoice) {
		t.Fatalf("setup mode = %q, want keeper_choice", gameModel.SetupMode)
	}

	invalid := humanOnlyPayload("A", "B", "C", "D", "E")
	invalid["setup_mode"] = "random"
	client.ActingAs(&owner).From("/games/create").PostJSON("/games", invalid).
		AssertStatus(422).
		AssertInvalid("setup_mode")
}
