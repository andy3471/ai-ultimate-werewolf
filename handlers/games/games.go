package games

import (
	"fmt"
	"sort"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/game"
	"app/models"
	"app/services"
)

type PlayerInput struct {
	Name        string `json:"name"`
	Provider    string `json:"provider"`
	Model       string `json:"model"`
	Personality string `json:"personality"`
}

func (f *PlayerInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(30)),
		rule.Field(&f.Provider, rule.Required),
		rule.Field(&f.Model, rule.Required),
		rule.Field(&f.Personality, rule.Required),
	)
}

type StoreGame struct {
	Players []PlayerInput `json:"players"`
}

func (f *StoreGame) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Players, rule.Required, rule.Min(5), rule.Max(12)),
	)
}

func Index(r *web.Request) *web.Response {
	gameModels, err := model.Query[models.Game]().With("players").OrderByDesc("created_at").OrderByDesc("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	quota, err := actions.GameQuotaFor(r, user.ID, services.From(r).MonthlyGameLimit)
	if err != nil {
		return web.Fail(err)
	}

	games := make([]models.GameData, 0, len(gameModels))
	for _, gameModel := range gameModels {
		sort.SliceStable(gameModel.Players, func(i, j int) bool { return gameModel.Players[i].Order < gameModel.Players[j].Order })
		games = append(games, gameModel.ToData())
	}

	return inertia.Render("games/Index", inertia.Props{"games": games, "quota": quota})
}

func Create(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	quota, err := actions.GameQuotaFor(r, user.ID, services.From(r).MonthlyGameLimit)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("games/Create", inertia.Props{
		"availableProviders":     availableProviders(r),
		"availablePersonalities": availablePersonalities(),
		"expensiveModelLimit":    services.From(r).ExpensiveModelLimit,
		"quota":                  quota,
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreGame]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	quota, err := actions.GameQuotaFor(r, user.ID, services.From(r).MonthlyGameLimit)
	if err != nil {
		return web.Fail(err)
	}
	if quota.Limit > 0 && quota.Remaining <= 0 {
		return web.Invalid("limit", fmt.Sprintf("You have reached this month's limit of %d games. Your quota resets on %s.", quota.Limit, quota.ResetsAt.Format("2 Jan")))
	}

	expensiveLimit := services.From(r).ExpensiveModelLimit
	expensiveCount := 0
	for _, player := range form.Players {
		if isExpensiveModel(player.Provider, player.Model) {
			expensiveCount++
		}
	}
	if expensiveLimit >= 0 && expensiveCount > expensiveLimit {
		if expensiveLimit == 0 {
			return web.Invalid("players", "Expensive models are not available right now. Choose a standard model instead.")
		}
		return web.Invalid("players", fmt.Sprintf("You can use at most %d expensive model(s) per game.", expensiveLimit))
	}

	slots := make([]game.PlayerSlot, 0, len(form.Players))
	for _, player := range form.Players {
		slots = append(slots, game.PlayerSlot{
			Name:        player.Name,
			Provider:    player.Provider,
			Model:       player.Model,
			Personality: player.Personality,
		})
	}

	engine := game.NewEngine()
	gameModel, err := engine.Setup.CreatePendingGame(r, user, slots)
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("games.show", gameModel.ID)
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

	canStart, err := auth.Can(r, models.StartGame(loaded))
	if err != nil {
		return web.Fail(err)
	}
	canEnd, err := auth.Can(r, models.EndGame(loaded))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("games/Show", inertia.Props{
		"game":     loaded.ToData(),
		"canStart": canStart,
		"canEnd":   canEnd,
	})
}
