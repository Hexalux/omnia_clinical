package commands

import (
	"context"

	"go.laravel.com/schedule"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Command("omnia:backup-status").Hourly()
	s.Command("omnia:backup").Daily()
	s.Command("omnia:reconcile-licenses").Daily()
	s.Command("omnia:recalculate-subscriptions").Daily()
	s.Command("omnia:purge-expired-tenants").Daily()
	// omnia:dispatch-messages intentionally disabled until real WhatsApp/SMTP transport is ported (Audit C4).
}
