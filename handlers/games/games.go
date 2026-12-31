package games

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"sort"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/game"
	"app/jobs"
	"app/models"
	"app/services"
	"app/settings"
	"app/support/gameaccess"
)

type PlayerInput struct {
	Name        string `json:"name"`
	Controller  string `json:"controller"`
	Provider    string `json:"provider"`
	Model       string `json:"model"`
	Personality string `json:"personality"`
}

func (f *PlayerInput) Rules() validation.Rules {
	isAI := f.Controller == string(models.PlayerControllerAI)

	return validation.For(f,
		rule.Field(&f.Name, rule.Max(30), rule.When(isAI, rule.Required)),
		rule.Field(&f.Controller, rule.When(f.Controller != "", rule.In("ai", "human"))),
		rule.Field(&f.Provider, rule.When(isAI, rule.Required)),
		rule.Field(&f.Model, rule.When(isAI, rule.Required)),
		rule.Field(&f.Personality, rule.When(isAI, rule.Required)),
	)
}

type StoreGame struct {
	Players         []PlayerInput `json:"players"`
	Start           bool          `json:"start"`
	Visibility      string        `json:"visibility"`
	ObservationMode string        `json:"observation_mode"`
	KeeperMode      string        `json:"keeper_mode"`
	SettingID       string        `json:"setting_id"`
}

func (f *StoreGame) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Players, rule.Required, rule.Min(5), rule.Max(12)),
		rule.Field(&f.Visibility, rule.When(f.Visibility != "", rule.In(string(models.VisibilityPublic), string(models.VisibilityPrivate)))),
		rule.Field(&f.ObservationMode, rule.When(f.ObservationMode != "", rule.In(
			string(models.ObservationParticipants),
			string(models.ObservationWatchLink),
			string(models.ObservationPublic),
		))),
		rule.Field(&f.KeeperMode, rule.When(f.KeeperMode != "", rule.In(string(models.KeeperModeHuman), string(models.KeeperModeAI), string(models.KeeperModeOpen)))),
	)
}

type IndexFilters struct {
	Filter string `json:"filter"`
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[IndexFilters]()
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	filter := "public"
	if filters.Filter == "mine" && user != nil {
		filter = "mine"
	}

	query := model.Query[models.Game]().
		WhereNe("status", string(models.StatusFailed)).
		With("players").
		OrderByDesc("created_at").
		OrderByDesc("id")
	if filter == "mine" {
		query = query.WhereEq("user_id", user.ID)
	} else {
		query = query.WhereEq("visibility", string(models.VisibilityPublic))
	}
	gameModels, err := query.Get(r)
	if err != nil {
		return web.Fail(err)
	}

	games := make([]models.GameData, 0, len(gameModels))
	for _, gameModel := range gameModels {
		sort.SliceStable(gameModel.Players, func(i, j int) bool { return gameModel.Players[i].Order < gameModel.Players[j].Order })
		games = append(games, gameModel.ToDataFor(user))
	}

	props := inertia.Props{"games": games, "filter": filter}
	if user != nil {
		quota, err := actions.GameQuotaFor(r, user.ID, gameLimit(r, user))
		if err != nil {
			return web.Fail(err)
		}
		props["quota"] = quota
	}

	return inertia.Render("games/Index", props)
}

type CreateFilters struct {
	From string `json:"from"`
}

func Create(r *web.Request) *web.Response {
	filters, err := r.Query[CreateFilters]()
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	quota, err := actions.GameQuotaFor(r, user.ID, gameLimit(r, user))
	if err != nil {
		return web.Fail(err)
	}

	props := inertia.Props{
		"availableProviders":     availableProviders(r),
		"availablePersonalities": availablePersonalities(),
		"expensiveModelLimit":    services.From(r).ExpensiveModelLimit,
		"quota":                  quota,
		"settings":               settings.AllPublic(),
	}
	if slots := sourcePlayerSlots(r, filters.From); len(slots) > 0 {
		props["initialPlayers"] = slots
	}

	return inertia.Render("games/Create", props)
}

func sourcePlayerSlots(ctx context.Context, gameID string) []game.PlayerSlot {
	if gameID == "" {
		return nil
	}
	players, err := model.Query[models.Player]().
		WhereEq("game_id", gameID).
		OrderBy("order").
		Get(ctx)
	if err != nil || len(players) == 0 {
		return nil
	}
	slots := make([]game.PlayerSlot, 0, len(players))
	for _, player := range players {
		slots = append(slots, game.PlayerSlot{
			Name:        player.Name,
			Controller:  normalizeController(string(player.Controller)),
			Provider:    player.Provider,
			Model:       player.ModelName,
			Personality: player.Personality,
		})
	}

	return slots
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreGame]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	quota, err := actions.GameQuotaFor(r, user.ID, gameLimit(r, user))
	if err != nil {
		return web.Fail(err)
	}
	if quota.Limit > 0 && quota.Remaining <= 0 {
		return web.Invalid("limit", fmt.Sprintf("You have reached this month's limit of %d games. Your quota resets on %s.", quota.Limit, quota.ResetsAt.Format("2 Jan")))
	}

	expensiveLimit := services.From(r).ExpensiveModelLimit
	if expensiveCount := countExpensivePlayers(form.Players); expensiveLimit >= 0 && expensiveCount > expensiveLimit {
		if expensiveLimit == 0 {
			return web.Invalid("players", "Expensive models are not available right now. Choose a standard model instead.")
		}
		return web.Invalid("players", fmt.Sprintf("You can use at most %d expensive model(s) per game.", expensiveLimit))
	}
	hasHumans := hasHumanSeats(form.Players)
	if form.Start && hasHumans {
		form.Start = false
	}
	visibility := form.Visibility
	if visibility == "" {
		if hasHumans {
			visibility = string(models.VisibilityPrivate)
		} else {
			visibility = string(models.VisibilityPublic)
		}
	}
	observationMode := form.ObservationMode
	if observationMode == "" {
		if hasHumans {
			observationMode = string(models.ObservationParticipants)
		} else {
			observationMode = string(models.ObservationPublic)
		}
	}
	keeperMode := form.KeeperMode
	if keeperMode == "" {
		keeperMode = string(models.KeeperModeHuman)
	}
	openLobby := keeperMode == string(models.KeeperModeOpen)
	keeperUserID := (*string)(nil)
	if keeperMode == string(models.KeeperModeHuman) && !openLobby {
		id := user.ID
		keeperUserID = &id
	}
	settingID := form.SettingID
	if settingID == "" {
		settingID = "classic"
	}
	if settingID != "classic" && settingID != "starter-werewolves" {
		return web.Invalid("setting_id", "Unknown setting.")
	}

	engine := game.NewEngine()
	gameModel, err := engine.Setup.CreatePendingGame(r, user, playerSlots(form.Players), game.GameSetupOptions{
		SettingID:       settingID,
		SettingVersion:  "1",
		RulesetVersion:  "classic-v1",
		Visibility:      visibility,
		ObservationMode: observationMode,
		KeeperMode:      keeperMode,
		KeeperUserID:    keeperUserID,
	})
	if err != nil {
		return web.Fail(err)
	}
	if hasHumans && !openLobby {
		if err := game.ClaimFirstHumanSeat(r, gameModel.ID, user); err != nil {
			return web.Fail(err)
		}
	}
	if openLobby {
		gameModel.AutoFillAI = true
		if err := model.Save(r, gameModel); err != nil {
			return web.Fail(err)
		}
	}

	if form.Start {
		if err := game.MarkGameViewer(r, gameModel.ID); err != nil {
			return web.Fail(err)
		}
		if _, err := queue.Dispatch(r, jobs.RunGame{GameID: gameModel.ID}); err != nil {
			return web.Fail(err)
		}
		return web.RedirectRoute("games.show", gameModel.ID).WithQuery(url.Values{"starting": {"1"}})
	}

	return web.RedirectRoute("games.show", gameModel.ID)
}

func gameLimit(r *web.Request, user *models.User) int {
	svc := services.From(r)
	if svc.IsAdmin(user) {
		return 0
	}

	return svc.MonthlyGameLimit
}

func countExpensivePlayers(players []PlayerInput) int {
	count := 0
	for _, player := range players {
		if normalizeController(player.Controller) == models.PlayerControllerHuman {
			continue
		}
		if isExpensiveModel(player.Provider, player.Model) {
			count++
		}
	}

	return count
}

func hasHumanSeats(players []PlayerInput) bool {
	for _, player := range players {
		if normalizeController(player.Controller) == models.PlayerControllerHuman {
			return true
		}
	}

	return false
}

func normalizeController(raw string) models.PlayerController {
	if raw == string(models.PlayerControllerAI) {
		return models.PlayerControllerAI
	}

	return models.PlayerControllerHuman
}

func playerSlots(players []PlayerInput) []game.PlayerSlot {
	slots := make([]game.PlayerSlot, 0, len(players))
	for _, player := range players {
		controller := normalizeController(player.Controller)
		slot := game.PlayerSlot{
			Name:       "Open seat",
			Controller: controller,
		}
		if controller == models.PlayerControllerAI {
			slot.Name = player.Name
			slot.Provider = player.Provider
			slot.Model = player.Model
			slot.Personality = player.Personality
		}
		slots = append(slots, slot)
	}

	return slots
}

func Show(r *web.Request) *web.Response {
	gameModel, err := model.FromRoute[models.Game](r)
	if err != nil {
		return web.Fail(err)
	}

	loaded, err := game.Load(r, gameModel.ID)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.AdvanceAIKeeper(r, loaded); err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	canView, err := gameaccess.CanView(r, loaded, user)
	if err != nil {
		return web.Fail(err)
	}
	if !canView {
		return web.Abort(http.StatusNotFound)
	}
	canManage := gameaccess.IsManager(loaded, user)
	canJoin, err := gameaccess.CanJoin(r, loaded, user)
	if err != nil {
		return web.Fail(err)
	}

	gameData := loaded.ToDataFor(user)
	howlState, err := actions.HowlNightViewerState(r, loaded, user)
	if err != nil {
		return web.Fail(err)
	}
	if howlState != nil {
		gameData.HowlState = howlState
	}
	props := inertia.Props{
		"game":         gameData,
		"canStart":     false,
		"canEnd":       false,
		"canManage":    canManage,
		"canJoin":      canJoin,
		"shareLinks":   []models.GameShareLink{},
		"keeperName":   "",
		"voiceEnabled": services.From(r).Voice.Enabled,
	}
	if howlState != nil {
		props["howlState"] = howlState
	}
	if loaded.KeeperUserID != nil {
		if keeper, err := model.Find[models.User](r, *loaded.KeeperUserID); err == nil {
			props["keeperName"] = keeper.Name
		}
	}
	if canManage {
		links, err := actions.ActiveShareLinks(r, loaded.ID)
		if err != nil {
			return web.Fail(err)
		}
		props["shareLinks"] = links
	}
	if publicSetting, ok := settings.Public(loaded.SettingID); ok {
		props["setting"] = publicSetting
	}
	if user != nil && loaded.KeeperUserID != nil && *loaded.KeeperUserID == user.ID {
		if loaded.SetupRoles != nil {
			props["keeperSetupRoles"] = append([]string(nil), loaded.SetupRoles.V...)
		} else {
			props["keeperSetupRoles"] = []string{}
		}
		if set, ok := settings.Get(loaded.SettingID); ok {
			if counts, err := set.RecommendedCategoryCounts(len(loaded.Players)); err == nil {
				props["recommendedRoleCounts"] = counts
			}
		}
	} else {
		props["keeperSetupRoles"] = []string{}
	}
	if user != nil {
		canStart, err := auth.Can(r, models.StartGame(loaded))
		if err != nil {
			return web.Fail(err)
		}
		canEnd, err := auth.Can(r, models.EndGame(loaded))
		if err != nil {
			return web.Fail(err)
		}
		props["canStart"] = canStart
		props["canEnd"] = canEnd
	}

	return inertia.Render("games/Show", props)
}
