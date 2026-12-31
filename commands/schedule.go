package commands

import (
	"context"

	"go.laravel.com/schedule"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Command("games:prune").DailyAt("03:00").OnOneRunner().WithoutOverlapping()
}
