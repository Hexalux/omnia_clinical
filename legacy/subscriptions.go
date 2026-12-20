package legacy

import (
	"context"
	"errors"
	"math"
	"strings"
	"time"

	"go.laravel.com/db"
)

const (
	SubscriptionDueSoonDays      = 5
	SubscriptionDefaultGraceDays = 10
	SubscriptionReadOnlyMessage  = "La suscripción de esta clínica está vencida. Puedes consultar tu información, pero no registrar movimientos ni hacer cambios hasta que se registre el pago."
)

type SubscriptionStatus struct {
	Access      string  `json:"access"` // unmanaged | active | due_soon | grace | read_only
	PaidThrough *string `json:"paid_through"`
	GraceEndsOn *string `json:"grace_ends_on"`
	DaysLeft    *int    `json:"days_left"`
}

type SubscriptionPaymentRecord struct {
	ID              int64     `json:"id" db:"id"`
	TenantID        int64     `json:"tenant_id" db:"tenant_id"`
	SuscripcionID   int64     `json:"suscripcion_id" db:"suscripcion_id"`
	MontoMXN        float64   `json:"monto_mxn" db:"monto_mxn"`
	Meses           int       `json:"meses" db:"meses"`
	FechaFinAntes   *string   `json:"fecha_fin_antes" db:"fecha_fin_antes"`
	FechaFinDespues string    `json:"fecha_fin_despues" db:"fecha_fin_despues"`
	Metodo          string    `json:"metodo" db:"metodo"`
	Referencia      *string   `json:"referencia" db:"referencia"`
	Notas           *string   `json:"notas" db:"notas"`
	RegistradoPor   *int64    `json:"registrado_por" db:"registrado_por"`
	CreatedAt       time.Time `json:"created_at" db:"created_at"`
}

type RecordSubscriptionPaymentInput struct {
	SuscripcionID int64
	Months        int
	AmountMXN     *float64
	Method        string
	Reference     string
	Notes         string
	RecordedByID  int64
}

type SubscriptionStats struct {
	MRRMXN    float64 `json:"mrr_mxn"`
	Active    int     `json:"active"`
	DueSoon   int     `json:"due_soon"`
	Grace     int     `json:"grace"`
	ReadOnly  int     `json:"read_only"`
	Unmanaged int     `json:"unmanaged"`
}

func parseDateKey(raw string) (time.Time, bool) {
	s := strings.TrimSpace(raw)
	if len(s) >= 10 {
		s = s[:10]
	}
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return time.Time{}, false
	}
	return t.UTC(), true
}

func addMonthsToDateKey(dateKey string, months int) string {
	base, ok := parseDateKey(dateKey)
	if !ok {
		base = time.Now().UTC()
	}
	year, month, day := base.Date()
	firstOfTarget := time.Date(year, month+time.Month(months), 1, 0, 0, 0, 0, time.UTC)
	lastDay := time.Date(firstOfTarget.Year(), firstOfTarget.Month()+1, 0, 0, 0, 0, 0, time.UTC).Day()
	if day > lastDay {
		day = lastDay
	}
	return time.Date(firstOfTarget.Year(), firstOfTarget.Month(), day, 0, 0, 0, 0, time.UTC).Format("2006-01-02")
}

// ComputeSubscriptionStatus mirrors Mozzarella Cloud's access state machine:
// unmanaged (never blocked), active, due_soon (<=5 days), grace (<=graceDays), read_only.
func ComputeSubscriptionStatus(paidThrough *string, graceDays int, todayKey string) SubscriptionStatus {
	if paidThrough == nil || strings.TrimSpace(*paidThrough) == "" {
		return SubscriptionStatus{Access: "unmanaged"}
	}
	ptDate, ok := parseDateKey(*paidThrough)
	if !ok {
		return SubscriptionStatus{Access: "unmanaged"}
	}
	todayDate, ok := parseDateKey(todayKey)
	if !ok {
		todayDate = time.Now().UTC().Truncate(24 * time.Hour)
	}
	if graceDays < 0 {
		graceDays = 0
	}

	ptKey := ptDate.Format("2006-01-02")
	graceEnd := ptDate.AddDate(0, 0, graceDays)
	graceKey := graceEnd.Format("2006-01-02")

	diffDays := func(from, to time.Time) int {
		return int(math.Round(to.Sub(from).Hours() / 24))
	}

	if !todayDate.After(ptDate) {
		left := diffDays(todayDate, ptDate)
		access := "active"
		if left <= SubscriptionDueSoonDays {
			access = "due_soon"
		}
		return SubscriptionStatus{
			Access:      access,
			PaidThrough: &ptKey,
			GraceEndsOn: &graceKey,
			DaysLeft:    &left,
		}
	}
	if !todayDate.After(graceEnd) {
		left := diffDays(todayDate, graceEnd)
		return SubscriptionStatus{
			Access:      "grace",
			PaidThrough: &ptKey,
			GraceEndsOn: &graceKey,
			DaysLeft:    &left,
		}
	}
	zero := 0
	return SubscriptionStatus{
		Access:      "read_only",
		PaidThrough: &ptKey,
		GraceEndsOn: &graceKey,
		DaysLeft:    &zero,
	}
}

// ExtendPaidThrough computes the new fecha_fin after recording `months` months:
//   - active / due_soon / grace: extends from current fecha_fin (covers overdue period).
//   - read_only / unmanaged: starts from today (does not charge months without service).
func ExtendPaidThrough(paidThrough *string, graceDays, months int, todayKey string) string {
	if months <= 0 {
		months = 1
	}
	status := ComputeSubscriptionStatus(paidThrough, graceDays, todayKey)
	var baseKey string
	if status.Access == "active" || status.Access == "due_soon" || status.Access == "grace" {
		baseKey = *status.PaidThrough
	} else {
		todayDate, ok := parseDateKey(todayKey)
		if !ok {
			todayDate = time.Now().UTC().Truncate(24 * time.Hour)
		}
		baseKey = todayDate.AddDate(0, 0, -1).Format("2006-01-02")
	}
	return addMonthsToDateKey(baseKey, months)
}

func ComputeSubscriptionStats(subs []AdminSuscripcion) SubscriptionStats {
	var stats SubscriptionStats
	for _, s := range subs {
		switch s.AccessStatus {
		case "active":
			stats.Active++
		case "due_soon":
			stats.DueSoon++
		case "grace":
			stats.Grace++
		case "read_only":
			stats.ReadOnly++
		default:
			stats.Unmanaged++
		}
		if s.AccessStatus != "read_only" && s.Estado == "activa" {
			monthly := s.PrecioPactado
			if strings.ToLower(s.Ciclo) == "anual" {
				monthly = s.PrecioPactado / 12.0
			}
			stats.MRRMXN += monthly
		}
	}
	stats.MRRMXN = math.Round(stats.MRRMXN*100) / 100
	return stats
}

func IsTenantSubscriptionReadOnly(ctx context.Context, tenantID int64) bool {
	if tenantID <= 0 {
		return false
	}
	type subRow struct {
		FechaFin   *string `db:"fecha_fin"`
		DiasGracia int     `db:"dias_gracia"`
	}
	row, err := db.SelectOne[subRow](Conn(ctx),
		`select fecha_fin::text as fecha_fin, coalesce(dias_gracia, 10) as dias_gracia
		 from public.suscripciones
		 where tenant_id = ?
		 order by id desc limit 1`,
		tenantID,
	)
	if err != nil {
		return false
	}
	today := time.Now().UTC().Format("2006-01-02")
	return ComputeSubscriptionStatus(row.FechaFin, row.DiasGracia, today).Access == "read_only"
}

func RecordSubscriptionPayment(ctx context.Context, in RecordSubscriptionPaymentInput) (SubscriptionPaymentRecord, error) {
	if in.SuscripcionID <= 0 {
		return SubscriptionPaymentRecord{}, errors.New("suscripción inválida")
	}
	months := in.Months
	if months <= 0 {
		months = 1
	}
	if months > 24 {
		return SubscriptionPaymentRecord{}, errors.New("el pago no puede exceder 24 meses en un solo registro")
	}
	method := strings.ToLower(strings.TrimSpace(in.Method))
	switch method {
	case "transferencia", "efectivo", "tarjeta", "mercadopago", "otro":
	default:
		method = "transferencia"
	}

	type subRow struct {
		ID            int64   `db:"id"`
		TenantID      int64   `db:"tenant_id"`
		PlanID        int64   `db:"plan_id"`
		Ciclo         string  `db:"ciclo"`
		PrecioPactado float64 `db:"precio_pactado"`
		FechaFin      *string `db:"fecha_fin"`
		DiasGracia    int     `db:"dias_gracia"`
	}

	var out SubscriptionPaymentRecord
	err := db.Transaction(Conn(ctx), func(txCtx context.Context) error {
		sub, serr := db.SelectOne[subRow](txCtx,
			`select id, tenant_id, plan_id, coalesce(ciclo,'mensual') as ciclo,
			        coalesce(precio_pactado,0)::float8 as precio_pactado,
			        fecha_fin::text as fecha_fin,
			        coalesce(dias_gracia, 10) as dias_gracia
			 from public.suscripciones
			 where id = ?
			 for update`,
			in.SuscripcionID,
		)
		if serr != nil {
			return errors.New("suscripción no encontrada")
		}

		today := time.Now().UTC().Format("2006-01-02")
		after := ExtendPaidThrough(sub.FechaFin, sub.DiasGracia, months, today)

		amount := 0.0
		if in.AmountMXN != nil && *in.AmountMXN >= 0 {
			amount = math.Round(*in.AmountMXN*100) / 100
		} else {
			monthly := sub.PrecioPactado
			if strings.ToLower(sub.Ciclo) == "anual" {
				monthly = sub.PrecioPactado / 12.0
			}
			amount = math.Round(monthly*float64(months)*100) / 100
		}

		var recordedBy *int64
		if in.RecordedByID > 0 {
			id := in.RecordedByID
			recordedBy = &id
		}

		var qerr error
		out, qerr = db.SelectOne[SubscriptionPaymentRecord](txCtx,
			`insert into public.suscripcion_pagos
			 (tenant_id, suscripcion_id, monto_mxn, meses, fecha_fin_antes, fecha_fin_despues,
			  metodo, referencia, notas, registrado_por, created_at)
			 values (?, ?, ?, ?, ?::date, ?::date, ?, nullif(?, ''), nullif(?, ''), ?, now())
			 returning id, tenant_id, suscripcion_id, coalesce(monto_mxn,0)::float8 as monto_mxn, meses,
			           fecha_fin_antes::text as fecha_fin_antes, fecha_fin_despues::text as fecha_fin_despues,
			           metodo, referencia, notas, registrado_por, created_at`,
			sub.TenantID, sub.ID, amount, months, sub.FechaFin, after,
			method, strings.TrimSpace(in.Reference), strings.TrimSpace(in.Notes), recordedBy,
		)
		if qerr != nil {
			return qerr
		}

		if _, uerr := db.Exec(txCtx,
			`update public.suscripciones
			 set estado = 'activa', estado_pago = 'pagado', fecha_fin = ?::date, updated_at = now()
			 where id = ?`,
			after, sub.ID,
		); uerr != nil {
			return uerr
		}

		if parsed, perr := time.Parse("2006-01-02", after); perr == nil {
			_, _ = db.Exec(txCtx,
				`update public.tenant_modules
				 set expires_at = ?, updated_at = now()
				 where tenant_id = ? and enabled = true`,
				parsed, sub.TenantID,
			)
		}
		return nil
	})
	return out, err
}

func ListSubscriptionPayments(ctx context.Context, suscripcionID int64, limit int) ([]SubscriptionPaymentRecord, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	return db.Select[SubscriptionPaymentRecord](Conn(ctx),
		`select id, tenant_id, suscripcion_id, coalesce(monto_mxn,0)::float8 as monto_mxn, meses,
		        fecha_fin_antes::text as fecha_fin_antes, fecha_fin_despues::text as fecha_fin_despues,
		        metodo, referencia, notas, registrado_por, created_at
		 from public.suscripcion_pagos
		 where suscripcion_id = ?
		 order by created_at desc, id desc
		 limit ?`,
		suscripcionID, limit,
	)
}
