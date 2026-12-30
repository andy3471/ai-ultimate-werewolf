package games

import (
	"sort"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/game"
	"app/models"
)

type ModelOption struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type ProviderOption struct {
	ID     string        `json:"id"`
	Name   string        `json:"name"`
	Models []ModelOption `json:"models"`
}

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

	games := make([]models.GameData, 0, len(gameModels))
	for _, gameModel := range gameModels {
		sort.SliceStable(gameModel.Players, func(i, j int) bool { return gameModel.Players[i].Order < gameModel.Players[j].Order })
		games = append(games, gameModel.ToData())
	}

	return inertia.Render("games/Index", inertia.Props{"games": games})
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("games/Create", inertia.Props{
		"availableProviders":     availableProviders(r),
		"availablePersonalities": availablePersonalities(),
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreGame]()
	if err != nil {
		return web.Fail(err)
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
	gameModel, err := engine.Setup.CreatePendingGame(r, models.CurrentUser(r), slots)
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
	loaded, err := loadGame(r, gameModel.ID)
	if err != nil {
		return web.Fail(err)
	}

	canStart, err := auth.Can(r, models.StartGame(loaded))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("games/Show", inertia.Props{
		"game":     loaded.ToData(),
		"canStart": canStart,
	})
}

func State(r *web.Request) *web.Response {
	gameModel, err := model.FromRoute[models.Game](r)
	if err != nil {
		return web.Fail(err)
	}
	loaded, err := loadGame(r, gameModel.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(loaded.ToData())
}

func loadGame(r *web.Request, id string) (*models.Game, error) {
	loaded, err := model.Query[models.Game]().With("players", "events").WhereEq("id", id).First(r)
	if err != nil {
		return nil, err
	}
	sort.SliceStable(loaded.Players, func(i, j int) bool { return loaded.Players[i].Order < loaded.Players[j].Order })
	sort.SliceStable(loaded.Events, func(i, j int) bool { return loaded.Events[i].ID < loaded.Events[j].ID })

	return &loaded, nil
}

func availableProviders(r *web.Request) []ProviderOption {
	cfg := config.From(r)
	modelsByProvider := map[string][]ModelOption{
		"openai": {
			{ID: "gpt-6.3-astra", Name: "GPT-6.3 Astra"},
			{ID: "gpt-6.2-sol", Name: "GPT-6.2 Sol"},
			{ID: "gpt-6-luna", Name: "GPT-6 Luna"},
		},
		"anthropic": {
			{ID: "claude-fable-5-2", Name: "Claude Fable 5.2"},
			{ID: "claude-sonnet-5-5", Name: "Claude Sonnet 5.5"},
			{ID: "claude-haiku-5-5", Name: "Claude Haiku 5.5"},
		},
		"gemini": {
			{ID: "gemini-4-carbon", Name: "Gemini 4 Carbon"},
			{ID: "gemini-4-hydrogen", Name: "Gemini 4 Hydrogen"},
			{ID: "gemini-3.5-flash-lite", Name: "Gemini 3.5 Flash-Lite"},
		},
	}

	providers := []ProviderOption{}
	if cfg.AI.OpenAI.APIKey != "" {
		providers = append(providers, ProviderOption{ID: "openai", Name: "OpenAI", Models: modelsByProvider["openai"]})
	}
	if cfg.AI.Anthropic.APIKey != "" {
		providers = append(providers, ProviderOption{ID: "anthropic", Name: "Anthropic", Models: modelsByProvider["anthropic"]})
	}
	if cfg.AI.Gemini.APIKey != "" {
		providers = append(providers, ProviderOption{ID: "gemini", Name: "Google Gemini", Models: modelsByProvider["gemini"]})
	}

	return providers
}

func availablePersonalities() []string {
	return []string{
		"Aggressive and confrontational — quick to accuse others and push for elimination",
		"Calm and analytical — relies on logic and deduction, speaks methodically",
		"Nervous and paranoid — suspects everyone and frequently changes allegiances",
		"Charismatic and persuasive — skilled at rallying others to their cause",
		"Quiet and observant — speaks rarely but makes pointed, insightful observations",
		"Dramatic and emotional — reacts strongly to events and makes passionate speeches",
		"Deceptive and cunning — skilled at misdirection and planting false leads",
		"Trusting and cooperative — wants to build consensus and work as a team",
		"Sarcastic and dry-witted — deflects tension with humour and backhanded compliments",
		"Old-school sheriff — speaks in folksy wisdom, trusts gut instinct over hard evidence",
		"Conspiracy theorist — reads into everything, connects dots that may not exist",
		"Cold and calculating — treats the game like a chess match, emotionally detached",
		"Loyal protector — fixates on defending one player and becomes suspicious of their accusers",
		"Wildcard — unpredictable and chaotic, votes on vibes and changes strategy constantly",
		"People-pleaser — agrees with whoever spoke last, terrified of being the odd one out",
		"Veteran strategist — references past rounds constantly and builds long-running theories",
	}
}
