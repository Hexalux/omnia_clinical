package commands

import (
	"context"

	"go.laravel.com/schedule"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Command("omnia:scheduler:heartbeat").EveryMinute()
	s.Command("omnia:permisos:expirar").EveryFiveMinutes()
	s.Command("omnia:dispatch-messages").EveryFiveMinutes()
	s.Command("omnia:send-appointment-reminders").EveryFifteenMinutes().WithoutOverlapping()
	s.Command("omnia:gcal:sync").EveryFiveMinutes()
	s.Command("omnia:backup-status").Hourly()
	s.Command("omnia:solicitudes:autocerrar").Hourly()
	s.Command("omnia:cotizador:vencimientos").DailyAt("06:00")
	s.Command("omnia:backup").Daily()
	s.Command("omnia:reconcile-licenses").Daily()
	s.Command("omnia:recalculate-subscriptions").Daily()
	s.Command("omnia:purge-expired-tenants").Daily()
	s.Command("omnia:cleanup:messages").Daily()
}
