package commands

import (
	"context"
	"fmt"

	"go.laravel.com/console"

	"app/gcal"
)

type GoogleCalendarSync struct{}

func (*GoogleCalendarSync) Name() string { return "omnia:gcal:sync" }
func (*GoogleCalendarSync) Description() string {
	return "Sincroniza de forma incremental las conexiones activas de Google Calendar"
}

func (*GoogleCalendarSync) Run(ctx context.Context, c *console.Console) error {
	cfg := gcal.LoadConfigFromContext(ctx)
	if !cfg.Enabled {
		c.Line("Google Calendar no configurado; omitiendo sincronización.")
		return nil
	}
	okCount, errCount := gcal.SyncAllConnections(ctx, gcal.NewClient(cfg))
	c.Line(fmt.Sprintf("Google Calendar sync finalizado: %d exitosas, %d con error.", okCount, errCount))
	return nil
}
