package commands

import (
	"context"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/console"
	"go.laravel.com/db"

	"app/legacy"
)

type ExpirePermissions struct{}

func (c *ExpirePermissions) Name() string { return "omnia:permisos:expirar" }
func (c *ExpirePermissions) Description() string {
	return "Expira permisos temporales y accesos break-glass vencidos."
}

func (c *ExpirePermissions) Run(ctx context.Context, out *console.Console) error {
	leg := legacy.Conn(ctx)
	res, err := db.Exec(leg, `delete from security.break_glass_accesses where expires_at < now()`)
	if err != nil {
		out.Infof("omnia:permisos:expirar omitido: %v", err)
		return nil
	}
	out.Infof("Permisos break-glass expirados limpiados: %d", res)
	return nil
}

type AutocerrarSolicitudes struct{}

func (c *AutocerrarSolicitudes) Name() string { return "omnia:solicitudes:autocerrar" }
func (c *AutocerrarSolicitudes) Description() string {
	return "Cierra automáticamente solicitudes de farmacia surtidas sin recepción > 72h."
}

func (c *AutocerrarSolicitudes) Run(ctx context.Context, out *console.Console) error {
	leg := legacy.Conn(ctx)
	res, err := db.Exec(leg,
		`update salud.farmacia_solicitudes
		 set estado = 'recibida', cierre_automatico = true, recibida_en = now(), updated_at = now()
		 where estado = 'surtida' and surtida_en < now() - interval '72 hours'`,
	)
	if err != nil {
		out.Infof("omnia:solicitudes:autocerrar omitido: %v", err)
		return nil
	}
	out.Infof("Solicitudes autocerradas: %d", res)
	return nil
}

type CotizadorVencimientos struct{}

func (c *CotizadorVencimientos) Name() string { return "omnia:cotizador:vencimientos" }
func (c *CotizadorVencimientos) Description() string {
	return "Marca como vencidas las cotizaciones cuya fecha vigente_hasta ya expiró."
}

func (c *CotizadorVencimientos) Run(ctx context.Context, out *console.Console) error {
	leg := legacy.Conn(ctx)
	res, err := db.Exec(leg,
		`update salud.cotizaciones set estado = 'vencida', updated_at = now()
		 where estado in ('borrador','autorizada') and vigente_hasta < current_date`,
	)
	if err != nil {
		out.Infof("omnia:cotizador:vencimientos omitido: %v", err)
		return nil
	}
	out.Infof("Cotizaciones marcadas como vencidas: %d", res)
	return nil
}

type SchedulerHeartbeat struct{}

func (c *SchedulerHeartbeat) Name() string { return "omnia:scheduler:heartbeat" }
func (c *SchedulerHeartbeat) Description() string {
	return "Registra el latido del scheduler en caché para monitoreo operativo."
}

func (c *SchedulerHeartbeat) Run(ctx context.Context, out *console.Console) error {
	ts := time.Now().UTC().Format(time.RFC3339)
	_ = cache.Put(ctx, "omnia:scheduler:heartbeat", ts, 5*time.Minute)
	out.Infof("Scheduler heartbeat registrado: %s", ts)
	return nil
}

type CleanupMessages struct{}

func (c *CleanupMessages) Name() string { return "omnia:cleanup:messages" }
func (c *CleanupMessages) Description() string {
	return "Purga registros antiguos de mensajes e integraciones (> 90 días)."
}

func (c *CleanupMessages) Run(ctx context.Context, out *console.Console) error {
	leg := legacy.Conn(ctx)
	res, err := db.Exec(leg, `delete from salud.clinic_messages where created_at < now() - interval '90 days' and status in ('sent','failed')`)
	if err != nil {
		out.Infof("omnia:cleanup:messages omitido: %v", err)
		return nil
	}
	out.Infof("Mensajes históricos depurados: %d", res)
	return nil
}
