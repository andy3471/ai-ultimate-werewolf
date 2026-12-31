package table

import (
	"context"
	"errors"
	"fmt"
)

type RulingOption struct {
	Key   string         `json:"key"`
	Label string         `json:"label"`
	Data  map[string]any `json:"data,omitempty"`
}

type Ruling struct {
	ID       string         `json:"id"`
	GameID   string         `json:"game_id"`
	PlayerID string         `json:"player_id"`
	Kind     string         `json:"kind"`
	Prompt   string         `json:"prompt"`
	Options  []RulingOption `json:"options"`
}

type Keeper interface {
	Resolve(ctx context.Context, ruling Ruling) (string, error)
}

type KeeperFunc func(ctx context.Context, ruling Ruling) (string, error)

func (f KeeperFunc) Resolve(ctx context.Context, ruling Ruling) (string, error) {
	return f(ctx, ruling)
}

type FirstChoiceKeeper struct{}

func (FirstChoiceKeeper) Resolve(_ context.Context, ruling Ruling) (string, error) {
	if len(ruling.Options) == 0 {
		return "", fmt.Errorf("keeper ruling %s has no legal options", ruling.Kind)
	}

	return ruling.Options[0].Key, nil
}

var ErrKeeperDecisionRequired = errors.New("keeper decision required")

type PendingKeeper struct{}

func (PendingKeeper) Resolve(_ context.Context, ruling Ruling) (string, error) {
	return "", fmt.Errorf("%w: %s", ErrKeeperDecisionRequired, ruling.Kind)
}

type KeeperDecision struct {
	RulingID string         `json:"ruling_id"`
	Kind     string         `json:"kind"`
	PlayerID string         `json:"player_id"`
	Prompt   string         `json:"prompt"`
	Options  []RulingOption `json:"options"`
	Chosen   string         `json:"chosen"`
}

func (g *Game) resolveRuling(ctx context.Context, ruling Ruling) (RulingOption, error) {
	if g.keeper == nil {
		g.keeper = FirstChoiceKeeper{}
	}

	chosen, err := g.keeper.Resolve(ctx, ruling)
	if err != nil {
		return RulingOption{}, err
	}

	for _, option := range ruling.Options {
		if option.Key == chosen {
			g.Decisions = append(g.Decisions, KeeperDecision{
				RulingID: ruling.ID,
				Kind:     ruling.Kind,
				PlayerID: ruling.PlayerID,
				Prompt:   ruling.Prompt,
				Options:  append([]RulingOption(nil), ruling.Options...),
				Chosen:   chosen,
			})
			return option, nil
		}
	}

	return RulingOption{}, fmt.Errorf("keeper chose %q which is not a legal option for %s", chosen, ruling.Kind)
}
