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

func isExpensiveModel(provider, modelID string) bool {
	expensive := map[string]map[string]bool{
		"openai":    {"gpt-6.3-astra": true},
		"anthropic": {"claude-fable-5-2": true},
		"gemini":    {"gemini-4-carbon": true},
	}

	return expensive[provider][modelID]
}

type ProviderOption struct {
	ID     string        `json:"id"`
	Name   string        `json:"name"`
	Models []ModelOption `json:"models"`
}

func availableProviders(r *web.Request) []ProviderOption {
	cfg := config.From(r)
	modelsByProvider := map[string][]ModelOption{
		"openai": {
			{ID: "gpt-6.3-astra", Name: "GPT-6.3 Astra", Expensive: true},
			{ID: "gpt-6.2-sol", Name: "GPT-6.2 Sol"},
			{ID: "gpt-6-luna", Name: "GPT-6 Luna"},
		},
		"anthropic": {
			{ID: "claude-fable-5-2", Name: "Claude Fable 5.2", Expensive: true},
			{ID: "claude-sonnet-5-5", Name: "Claude Sonnet 5.5"},
			{ID: "claude-haiku-5-5", Name: "Claude Haiku 5.5"},
		},
		"gemini": {
			{ID: "gemini-4-carbon", Name: "Gemini 4 Carbon", Expensive: true},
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
