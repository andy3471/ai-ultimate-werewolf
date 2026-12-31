package commands

import (
	"context"
	"flag"
	"log/slog"

	"go.laravel.com/console"
	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/storage"

	"app/models"
	"app/services"
)

type PruneGames struct {
	days int
}

func (*PruneGames) Name() string { return "games:prune" }

func (*PruneGames) Description() string {
	return "Delete old games and their stored audio"
}

func (p *PruneGames) Flags(flags *flag.FlagSet) {
	flags.IntVar(&p.days, "days", 0, "Delete games older than this many days (defaults to GAME_RETENTION_DAYS)")
}

func (*PruneGames) Isolation([]string) console.Isolation {
	return console.Isolation{Always: true}
}

func (p *PruneGames) Run(ctx context.Context, c *console.Console) error {
	days := p.days
	if days <= 0 {
		days = services.From(ctx).GameRetentionDays
	}
	if days <= 0 {
		c.Infof("Game retention is disabled.")
		return nil
	}

	cutoff := date.Now(ctx).AddDate(0, 0, -days)
	games, err := model.Query[models.Game]().WhereLt("created_at", cutoff).OrderBy("created_at").Get(ctx)
	if err != nil {
		return err
	}

	audioDisk := storage.Use("public")
	deleted := 0
	for _, game := range games {
		if err := audioDisk.DeleteDirectory(ctx, "audio/game-"+game.ID); err != nil {
			slog.WarnContext(ctx, "failed to delete game audio", "game_id", game.ID, "error", err)
			c.Warnf("Skipped game %s: could not delete audio: %v", game.ID, err)
			continue
		}
		if err := model.Delete(ctx, &game); err != nil {
			slog.WarnContext(ctx, "failed to delete game", "game_id", game.ID, "error", err)
			c.Warnf("Could not delete game %s: %v", game.ID, err)
			continue
		}
		deleted++
	}

	c.Successf("Deleted %d games older than %d days.", deleted, days)

	return nil
}
