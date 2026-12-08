package commands

import (
	"context"
	"flag"
	"runtime"

	laravel "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/db"

	"app/jobs"
	"app/legacy"
	"app/version"
)

type OmniaBackup struct {
	execute   bool
	outputDir string
}

func (*OmniaBackup) Name() string { return "omnia:backup" }
func (*OmniaBackup) Description() string {
	return "Ejecuta o verifica respaldo de plataforma omnia_medical"
}
func (cmd *OmniaBackup) Flags(flags *flag.FlagSet) {
	flags.BoolVar(&cmd.execute, "execute", false, "Ejecutar pg_dump real (por defecto modo dry-run)")
	flags.StringVar(&cmd.outputDir, "dir", "", "Directorio destino del archivo .dump")
}
func (cmd *OmniaBackup) Run(ctx context.Context, c *console.Console) error {
	job := jobs.RunPlatformBackup{
		Trigger:   "cli",
		OutputDir: cmd.outputDir,
		Execute:   cmd.execute,
	}
	if err := job.Handle(ctx); err != nil {
		return err
	}
	if cmd.execute {
		c.Infof("Respaldo pg_dump completado y registrado en public.platform_backups")
	} else {
		c.Infof("Verificación de respaldo (dry-run) completada correctamente")
	}
	return nil
}

type PurgeExpiredTenants struct {
	apply bool
}

func (*PurgeExpiredTenants) Name() string { return "omnia:purge-expired-tenants" }
func (*PurgeExpiredTenants) Description() string {
	return "Audita clínicas deshabilitadas cuya fecha_limite_purga ya venció (dry-run por defecto)"
}
func (cmd *PurgeExpiredTenants) Flags(flags *flag.FlagSet) {
	flags.BoolVar(&cmd.apply, "apply", false, "Marcar purga_ejecutada_en en tenants vencidos")
}
func (cmd *PurgeExpiredTenants) Run(ctx context.Context, c *console.Console) error {
	type cnt struct {
		C int `db:"c"`
	}
	r, err := db.SelectOne[cnt](legacy.Conn(ctx),
		`select count(*)::int as c from public.tenants where is_active = false and fecha_limite_purga is not null and fecha_limite_purga < now() and purga_ejecutada_en is null`,
	)
	if err != nil {
		return err
	}
	c.Infof("Clínicas elegibles para purga: %d", r.C)
	if !cmd.apply || r.C == 0 {
		return nil
	}
	res, err := db.Exec(legacy.Conn(ctx),
		`update public.tenants set purga_ejecutada_en = now(), updated_at = now() where is_active = false and fecha_limite_purga is not null and fecha_limite_purga < now() and purga_ejecutada_en is null`,
	)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	c.Infof("Clínicas marcadas como purgadas: %d", n)
	return nil
}

type RecalculateSubscriptions struct {
	apply bool
}

func (*RecalculateSubscriptions) Name() string { return "omnia:recalculate-subscriptions" }
func (*RecalculateSubscriptions) Description() string {
	return "Audita y opcionalmente marca suscripciones vencidas en omnia_medical.public.suscripciones"
}
func (cmd *RecalculateSubscriptions) Flags(flags *flag.FlagSet) {
	flags.BoolVar(&cmd.apply, "apply", false, "Actualizar estado a 'vencida' en suscripciones expiradas")
}
func (cmd *RecalculateSubscriptions) Run(ctx context.Context, c *console.Console) error {
	type cnt struct {
		C int `db:"c"`
	}
	r, err := db.SelectOne[cnt](legacy.Conn(ctx),
		`select count(*)::int as c from public.suscripciones where estado = 'activa' and fecha_fin is not null and fecha_fin < current_date`,
	)
	if err != nil {
		return err
	}
	c.Infof("Suscripciones activas con fecha_fin vencida: %d", r.C)
	if !cmd.apply || r.C == 0 {
		return nil
	}
	res, err := db.Exec(legacy.Conn(ctx),
		`update public.suscripciones set estado = 'vencida', updated_at = now() where estado = 'activa' and fecha_fin is not null and fecha_fin < current_date`,
	)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	c.Infof("Suscripciones actualizadas a vencida: %d", n)
	return nil
}

type ReconcilePayment struct {
	paymentID int64
}

func (*ReconcilePayment) Name() string { return "omnia:reconcile-payment" }
func (*ReconcilePayment) Description() string {
	return "Audita órdenes de pago pendientes en omnia_medical.salud.payment_orders"
}
func (cmd *ReconcilePayment) Flags(flags *flag.FlagSet) {
	flags.Int64Var(&cmd.paymentID, "payment-id", 0, "ID específico de orden de pago a revisar (0 = resumen global)")
}
func (cmd *ReconcilePayment) Run(ctx context.Context, c *console.Console) error {
	type cnt struct {
		C int `db:"c"`
	}
	if cmd.paymentID > 0 {
		r, err := db.SelectOne[cnt](legacy.Conn(ctx),
			`select count(*)::int as c from salud.payment_orders where id = ?`, cmd.paymentID,
		)
		if err != nil {
			return err
		}
		c.Infof("Orden de pago ID=%d encontrada: %d registro(s)", cmd.paymentID, r.C)
		return nil
	}
	r, err := db.SelectOne[cnt](legacy.Conn(ctx),
		`select count(*)::int as c from salud.payment_orders where state in ('pending','in_process')`,
	)
	if err != nil {
		return err
	}
	c.Infof("Órdenes de pago pendientes de conciliación: %d", r.C)
	return nil
}

type DispatchMessages struct {
	dryRun bool
}

func (*DispatchMessages) Name() string { return "omnia:dispatch-messages" }
func (*DispatchMessages) Description() string {
	return "Despacha mensajes clínicos pendientes de omnia_medical.salud.clinic_messages"
}
func (cmd *DispatchMessages) Flags(flags *flag.FlagSet) {
	flags.BoolVar(&cmd.dryRun, "dry-run", true, "Simular envío sin modificar estado")
}
func (cmd *DispatchMessages) Run(ctx context.Context, c *console.Console) error {
	type msgRow struct {
		ID       int64  `db:"id"`
		TenantID int64  `db:"tenant_id"`
		Category string `db:"category"`
		Template string `db:"template"`
	}
	rows, err := db.Select[msgRow](legacy.Conn(ctx),
		`select id, tenant_id, coalesce(category,'whatsapp') as category, coalesce(template,'') as template
		 from salud.clinic_messages where state in ('queued','pending') and (due_at is null or due_at <= now()) order by id asc limit 50`,
	)
	if err != nil {
		return err
	}
	for _, m := range rows {
		if err := (jobs.DispatchClinicMessage{
			TenantID:  m.TenantID,
			MessageID: m.ID,
			Channel:   m.Category,
			Recipient: m.Template,
			DryRun:    cmd.dryRun,
		}).Handle(ctx); err != nil {
			return err
		}
	}
	c.Infof("Mensajes clínicos procesados: %d (dry_run=%v)", len(rows), cmd.dryRun)
	return nil
}

type OmniaVersion struct{}

func (*OmniaVersion) Name() string { return "omnia:version" }
func (*OmniaVersion) Description() string {
	return "Muestra versión de Omnia Clinical Go y entorno runtime"
}
func (*OmniaVersion) Run(ctx context.Context, c *console.Console) error {
	c.Infof("Omnia Clinical %s (commit=%s built=%s) | Laravel Go %s | %s (%s/%s)",
		version.Version, version.Commit, version.BuiltAt, laravel.Version, runtime.Version(), runtime.GOOS, runtime.GOARCH)
	return nil
}
