package legacy

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/db"
)

type CreateCotizacionInput struct {
	PacienteID      *int64  `json:"paciente_id,omitempty"`
	ProspectoNombre string  `json:"prospecto_nombre,omitempty"`
	Subtotal        float64 `json:"subtotal"`
	Descuento       float64 `json:"descuento,omitempty"`
	IVA             float64 `json:"iva"`
	Total           float64 `json:"total"`
	VigenciaDias    int     `json:"vigencia_dias,omitempty"`
	Notas           string  `json:"notas,omitempty"`
}

type CreateLiquidacionInput struct {
	ProfesionalID       int64   `json:"profesional_id"`
	PeriodoInicio       string  `json:"periodo_inicio"` // YYYY-MM-DD
	PeriodoFin          string  `json:"periodo_fin"`    // YYYY-MM-DD
	TotalCobrado        float64 `json:"total_cobrado"`
	PorcentajeComision  float64 `json:"porcentaje_comision"`
	PorcentajeIVA       float64 `json:"porcentaje_iva"`
	PorcentajeHonorario float64 `json:"porcentaje_honorario"`
	NumeroCobros        int     `json:"numero_cobros"`
}

type CreateAdminTenantInput struct {
	Name  string `json:"name"`
	RFC   string `json:"rfc,omitempty"`
	Email string `json:"email,omitempty"`
}

type UpdateTenantStatusInput struct {
	IsActive bool   `json:"is_active"`
	Estado   string `json:"estado"`
	Motivo   string `json:"motivo,omitempty"`
}

func CreateCotizacion(ctx context.Context, tenantID, userID int64, in CreateCotizacionInput) (CotizacionRecord, error) {
	days := in.VigenciaDias
	if days <= 0 {
		days = 15
	}
	now := time.Now().UTC()
	inicio := now.Format("2006-01-02")
	vigente := now.AddDate(0, 0, days).Format("2006-01-02")
	folio := fmt.Sprintf("COT-%s-%04d", now.Format("20060102"), now.UnixNano()%10000)

	sum := sha256.Sum256([]byte(fmt.Sprintf("%d|%s|%.2f|%s", tenantID, folio, in.Total, now.Format(time.RFC3339Nano))))
	huella := hex.EncodeToString(sum[:])

	var out CotizacionRecord
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.SelectOne[CotizacionRecord](txCtx,
			`insert into salud.cotizaciones
			 (tenant_id, folio, paciente_id, prospecto_nombre, elaborada_por, fecha_inicio, vigente_hasta,
			  notas, subtotal, descuento, iva, total, huella, estado, created_at, updated_at)
			 values (?, ?, ?, ?, ?, ?::date, ?::date, ?, ?, ?, ?, ?, ?, 'borrador', now(), now())
			 returning id, tenant_id, folio, paciente_id, prospecto_nombre,
			           coalesce(subtotal,0)::float8 as subtotal, coalesce(descuento,0)::float8 as descuento,
			           coalesce(iva,0)::float8 as iva, coalesce(total,0)::float8 as total,
			           estado, vigente_hasta::text as vigente_hasta, created_at`,
			tenantID, folio, in.PacienteID, nullableStr(in.ProspectoNombre), userID, inicio, vigente,
			nullableStr(in.Notas), roundCents(in.Subtotal), roundCents(in.Descuento), roundCents(in.IVA), roundCents(in.Total), huella,
		)
		return qerr
	})
	return out, err
}

func CreateLiquidacionHonorario(ctx context.Context, tenantID, userID int64, in CreateLiquidacionInput) (LiquidacionHonorario, error) {
	calc := CalcularHonorarioNeto(in.TotalCobrado, in.PorcentajeComision, 0, in.PorcentajeIVA, in.PorcentajeHonorario, false)
	var out LiquidacionHonorario
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.SelectOne[LiquidacionHonorario](txCtx,
			`insert into salud.liquidaciones_honorarios
			 (tenant_id, profesional_id, periodo_inicio, periodo_fin, total_cobrado, total_comision_bancaria,
			  total_neto, total_honorarios, numero_cobros, estado, generada_por, generada_en, created_at, updated_at)
			 values (?, ?, ?::date, ?::date, ?, ?, ?, ?, ?, 'borrador', ?, now(), now(), now())
			 returning id, tenant_id, profesional_id, periodo_inicio::text as periodo_inicio, periodo_fin::text as periodo_fin,
			           coalesce(total_cobrado,0)::float8 as total_cobrado, coalesce(total_comision_bancaria,0)::float8 as total_comision_bancaria,
			           coalesce(total_neto,0)::float8 as total_neto, coalesce(total_honorarios,0)::float8 as total_honorarios,
			           coalesce(numero_cobros,0) as numero_cobros, estado, generada_en, pagada_en`,
			tenantID, in.ProfesionalID, in.PeriodoInicio, in.PeriodoFin,
			calc.MontoBruto, calc.ComisionTotal, calc.NetoClinica, calc.MontoHonorario, in.NumeroCobros, userID,
		)
		return qerr
	})
	return out, err
}

func CreateAdminTenant(ctx context.Context, in CreateAdminTenantInput) (AdminTenant, error) {
	return InsertAdminTenant(Conn(ctx), in)
}

// InsertAdminTenant inserts a clinic on the connection or transaction carried by ctx.
func InsertAdminTenant(ctx context.Context, in CreateAdminTenantInput) (AdminTenant, error) {
	return db.SelectOne[AdminTenant](ctx,
		`insert into public.tenants (name, rfc, email, is_active, estado, created_at, updated_at)
		 values (?, ?, ?, true, 'activo', now(), now())
		 returning id, name, rfc, email, coalesce(is_active,false) as is_active, estado, plan_id, hexafact_sync_status, created_at`,
		strings.TrimSpace(in.Name), nullableStr(in.RFC), nullableStr(in.Email),
	)
}

func UpdateAdminTenantStatus(ctx context.Context, tenantID int64, in UpdateTenantStatusInput) (AdminTenant, error) {
	estado := strings.TrimSpace(in.Estado)
	if estado == "" {
		if in.IsActive {
			estado = "activo"
		} else {
			estado = "suspendido"
		}
	}
	return db.SelectOne[AdminTenant](Conn(ctx),
		`update public.tenants
		 set is_active = ?,
		     estado = ?,
		     motivo_deshabilitacion = ?,
		     deshabilitado_en = case when ? then null else coalesce(deshabilitado_en, now()) end,
		     purgar_despues_de = case when ? then null else coalesce(purgar_despues_de, now() + interval '90 days') end,
		     updated_at = now()
		 where id = ?
		 returning id, name, rfc, email, coalesce(is_active,false) as is_active, estado, plan_id, hexafact_sync_status, deshabilitado_en, purgar_despues_de, created_at`,
		in.IsActive, estado, nullableStr(in.Motivo), in.IsActive, in.IsActive, tenantID,
	)
}

// ErrTenantRetentionPending indicates the tenant is still active or has not reached the 90-day retention deadline.
var ErrTenantRetentionPending = errors.New("la clínica debe estar deshabilitada al menos 90 días antes de borrarse permanentemente")

// PurgeAdminTenant permanently deletes a disabled tenant only after its 90-day retention window has elapsed.
func PurgeAdminTenant(ctx context.Context, tenantID int64) (string, error) {
	var row struct {
		Name            string     `db:"name"`
		IsActive        bool       `db:"is_active"`
		PurgarDespuesDe *time.Time `db:"purgar_despues_de"`
	}
	row, err := db.SelectOne[struct {
		Name            string     `db:"name"`
		IsActive        bool       `db:"is_active"`
		PurgarDespuesDe *time.Time `db:"purgar_despues_de"`
	}](Conn(ctx),
		`select name, coalesce(is_active, false) as is_active, purgar_despues_de
		 from public.tenants where id = ?`,
		tenantID,
	)
	if err != nil {
		return "", err
	}
	if row.IsActive || row.PurgarDespuesDe == nil || row.PurgarDespuesDe.After(time.Now().UTC()) {
		return "", ErrTenantRetentionPending
	}
	if _, err := db.Exec(Conn(ctx), `delete from public.tenants where id = ? and coalesce(is_active,false) = false and purgar_despues_de <= now()`, tenantID); err != nil {
		return "", err
	}
	return row.Name, nil
}
