package commands

import (
	"context"

	"go.laravel.com/schedule"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Command("inspire").Hourly()
	s.Command("omnia:backup-status").Hourly()
	s.Command("omnia:reconcile-licenses").Daily()
}
