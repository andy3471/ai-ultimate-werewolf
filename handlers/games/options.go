package games

import (
	"go.laravel.com/config"
	"go.laravel.com/web"
)

type ModelOption struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Expensive bool   `json:"expensive"`
}

type ProviderOption struct {
	ID     string        `json:"id"`
	Name   string        `json:"name"`
	Models []ModelOption `json:"models"`
}

type providerDefinition struct {
	ID         string
	Name       string
	Models     []ModelOption
	Configured func(cfg *config.Config) bool
}

var providerCatalog = []providerDefinition{
	{
		ID:   "openai",
		Name: "OpenAI",
		Models: []ModelOption{
			{ID: "gpt-6.3-astra", Name: "GPT-6.3 Astra", Expensive: true},
			{ID: "gpt-6.2-sol", Name: "GPT-6.2 Sol"},
			{ID: "gpt-6-luna", Name: "GPT-6 Luna"},
		},
		Configured: func(cfg *config.Config) bool { return cfg.AI.OpenAI.APIKey != "" },
	},
	{
		ID:   "anthropic",
		Name: "Anthropic",
		Models: []ModelOption{
			{ID: "claude-fable-5-2", Name: "Claude Fable 5.2", Expensive: true},
			{ID: "claude-sonnet-5-5", Name: "Claude Sonnet 5.5"},
			{ID: "claude-haiku-5-5", Name: "Claude Haiku 5.5"},
		},
		Configured: func(cfg *config.Config) bool { return cfg.AI.Anthropic.APIKey != "" },
	},
	{
		ID:   "gemini",
		Name: "Google Gemini",
		Models: []ModelOption{
			{ID: "gemini-4-carbon", Name: "Gemini 4 Carbon", Expensive: true},
			{ID: "gemini-4-hydrogen", Name: "Gemini 4 Hydrogen"},
			{ID: "gemini-3.5-flash-lite", Name: "Gemini 3.5 Flash-Lite"},
		},
		Configured: func(cfg *config.Config) bool { return cfg.AI.Gemini.APIKey != "" },
	},
}

func isExpensiveModel(provider, modelID string) bool {
	for _, definition := range providerCatalog {
		if definition.ID != provider {
			continue
		}
		for _, model := range definition.Models {
			if model.ID == modelID {
				return model.Expensive
			}
		}
	}

	return false
}

func availableProviders(r *web.Request) []ProviderOption {
	cfg := config.From(r)
	providers := make([]ProviderOption, 0, len(providerCatalog))
	for _, definition := range providerCatalog {
		if !definition.Configured(cfg) {
			continue
		}
		providers = append(providers, ProviderOption{
			ID:     definition.ID,
			Name:   definition.Name,
			Models: definition.Models,
		})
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

func DefaultAIProfile(r *web.Request) (providerID, modelID, personality string, ok bool) {
	providers := availableProviders(r)
	personalities := availablePersonalities()
	if len(providers) == 0 || len(personalities) == 0 {
		return "", "", "", false
	}
	provider := providers[0]
	model := provider.Models[0]
	for _, candidate := range provider.Models {
		if !candidate.Expensive {
			model = candidate
			break
		}
	}
	return provider.ID, model.ID, personalities[0], true
}
