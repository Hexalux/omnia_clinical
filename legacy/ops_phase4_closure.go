package legacy

import (
	"context"
	"errors"
	"math"
	"strings"
	"time"

	"go.laravel.com/db"
)

var (
	ErrVentaAlreadyCancelled = errors.New("la venta POS ya fue cancelada")
	ErrLiquidacionState      = errors.New("estado de liquidación no válido para esta operación")
	ErrCotizacionState       = errors.New("la cotización debe estar aceptada antes de convertirse")
)

type AsistenciaRecord struct {
	ID           int64      `json:"id" db:"id"`
	TenantID     int64      `json:"tenant_id" db:"tenant_id"`
	EmpleadoID   int64      `json:"empleado_id" db:"empleado_id"`
	Fecha        string     `json:"fecha" db:"fecha"`
	Entrada      *time.Time `json:"entrada" db:"entrada"`
	Salida       *time.Time `json:"salida" db:"salida"`
	MinutosExtra int        `json:"minutos_extra" db:"minutos_extra"`
	Estado       string     `json:"estado" db:"estado"`
	Fuente       string     `json:"fuente" db:"fuente"`
	Nota         *string    `json:"nota" db:"nota"`
}

func GetPosVenta(ctx context.Context, tenantID, ventaID int64) (PosVenta, error) {
	var out PosVenta
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.SelectOne[PosVenta](txCtx,
			`select id, tenant_id, folio, turno_id, subtotal::float8 as subtotal, iva::float8 as iva, total::float8 as total, metodo, estado, created_at
			 from salud.pos_ventas where tenant_id = ? and id = ?`,
			tenantID, ventaID,
		)
		return qerr
	})
	return out, err
}

func CancelPosVenta(ctx context.Context, tenantID, userID, ventaID int64, motivo string) (PosVenta, error) {
	var out PosVenta
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		cur, err := db.SelectOne[PosVenta](txCtx,
			`select id, tenant_id, folio, turno_id, subtotal::float8 as subtotal, iva::float8 as iva, total::float8 as total, metodo, estado, created_at
			 from salud.pos_ventas where tenant_id = ? and id = ? for update`,
			tenantID, ventaID,
		)
		if err != nil {
			return err
		}
		if cur.Estado == "cancelada" {
			return ErrVentaAlreadyCancelled
		}
		out, err = db.SelectOne[PosVenta](txCtx,
			`update salud.pos_ventas
			 set estado = 'cancelada', cancelada_por = ?, cancelada_en = now(), motivo_cancelacion = ?, updated_at = now()
			 where tenant_id = ? and id = ?
			 returning id, tenant_id, folio, turno_id, subtotal::float8 as subtotal, iva::float8 as iva, total::float8 as total, metodo, estado, created_at`,
			userID, nullableStr(motivo), tenantID, ventaID,
		)
		return err
	})
	return out, err
}

func GetLiquidacionHonorario(ctx context.Context, tenantID, id int64) (LiquidacionHonorario, error) {
	var out LiquidacionHonorario
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.SelectOne[LiquidacionHonorario](txCtx,
			`select id, tenant_id, profesional_id, to_char(periodo_inicio,'YYYY-MM-DD') as periodo_inicio,
			        to_char(periodo_fin,'YYYY-MM-DD') as periodo_fin, total_cobrado::float8 as total_cobrado,
			        total_comision_bancaria::float8 as total_comision_bancaria, total_neto::float8 as total_neto,
			        total_honorarios::float8 as total_honorarios, numero_cobros, estado, generada_en, pagada_en
			 from salud.liquidaciones_honorarios where tenant_id = ? and id = ?`,
			tenantID, id,
		)
		return qerr
	})
	return out, err
}

func ApproveLiquidacionHonorario(ctx context.Context, tenantID, userID, id int64) (LiquidacionHonorario, error) {
	var out LiquidacionHonorario
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		cur, err := db.SelectOne[LiquidacionHonorario](txCtx,
			`select id, tenant_id, profesional_id, to_char(periodo_inicio,'YYYY-MM-DD') as periodo_inicio,
			        to_char(periodo_fin,'YYYY-MM-DD') as periodo_fin, total_cobrado::float8 as total_cobrado,
			        total_comision_bancaria::float8 as total_comision_bancaria, total_neto::float8 as total_neto,
			        total_honorarios::float8 as total_honorarios, numero_cobros, estado, generada_en, pagada_en
			 from salud.liquidaciones_honorarios where tenant_id = ? and id = ? for update`,
			tenantID, id,
		)
		if err != nil {
			return err
		}
		if cur.Estado != "borrador" {
			return ErrLiquidacionState
		}
		out, err = db.SelectOne[LiquidacionHonorario](txCtx,
			`update salud.liquidaciones_honorarios set estado = 'aprobada', aprobada_por = ?, aprobada_en = now(), updated_at = now()
			 where tenant_id = ? and id = ?
			 returning id, tenant_id, profesional_id, to_char(periodo_inicio,'YYYY-MM-DD') as periodo_inicio,
			           to_char(periodo_fin,'YYYY-MM-DD') as periodo_fin, total_cobrado::float8 as total_cobrado,
			           total_comision_bancaria::float8 as total_comision_bancaria, total_neto::float8 as total_neto,
			           total_honorarios::float8 as total_honorarios, numero_cobros, estado, generada_en, pagada_en`,
			userID, tenantID, id,
		)
		return err
	})
	return out, err
}

func PayLiquidacionHonorario(ctx context.Context, tenantID, userID, id int64) (LiquidacionHonorario, error) {
	var out LiquidacionHonorario
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		cur, err := db.SelectOne[LiquidacionHonorario](txCtx,
			`select id, tenant_id, profesional_id, to_char(periodo_inicio,'YYYY-MM-DD') as periodo_inicio,
			        to_char(periodo_fin,'YYYY-MM-DD') as periodo_fin, total_cobrado::float8 as total_cobrado,
			        total_comision_bancaria::float8 as total_comision_bancaria, total_neto::float8 as total_neto,
			        total_honorarios::float8 as total_honorarios, numero_cobros, estado, generada_en, pagada_en
			 from salud.liquidaciones_honorarios where tenant_id = ? and id = ? for update`,
			tenantID, id,
		)
		if err != nil {
			return err
		}
		if cur.Estado != "aprobada" {
			return ErrLiquidacionState
		}
		out, err = db.SelectOne[LiquidacionHonorario](txCtx,
			`update salud.liquidaciones_honorarios set estado = 'pagada', pagada_por = ?, pagada_en = now(), updated_at = now()
			 where tenant_id = ? and id = ?
			 returning id, tenant_id, profesional_id, to_char(periodo_inicio,'YYYY-MM-DD') as periodo_inicio,
			           to_char(periodo_fin,'YYYY-MM-DD') as periodo_fin, total_cobrado::float8 as total_cobrado,
			           total_comision_bancaria::float8 as total_comision_bancaria, total_neto::float8 as total_neto,
			           total_honorarios::float8 as total_honorarios, numero_cobros, estado, generada_en, pagada_en`,
			userID, tenantID, id,
		)
		return err
	})
	return out, err
}

func ListAsistencias(ctx context.Context, tenantID int64, limit int) ([]AsistenciaRecord, error) {
	limit = clampLimit(limit, 50, 100)
	return SelectInTenant[AsistenciaRecord](ctx, tenantID,
		`select id, tenant_id, empleado_id, to_char(fecha, 'YYYY-MM-DD') as fecha, entrada, salida, minutos_extra, estado, fuente, nota
		 from public.rrhh_asistencias where tenant_id = ? order by fecha desc, id desc limit ?`,
		tenantID, limit,
	)
}

func PunchAsistencia(ctx context.Context, tenantID, empleadoID int64, tipo, fuente, nota string) (AsistenciaRecord, error) {
	if strings.TrimSpace(fuente) == "" {
		fuente = "web"
	}
	var out AsistenciaRecord
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		if strings.ToLower(strings.TrimSpace(tipo)) == "salida" {
			existing, err := db.Select[AsistenciaRecord](txCtx,
				`select id, tenant_id, empleado_id, to_char(fecha, 'YYYY-MM-DD') as fecha, entrada, salida, minutos_extra, estado, fuente, nota
				 from public.rrhh_asistencias where tenant_id = ? and empleado_id = ? and fecha = current_date order by id desc limit 1`,
				tenantID, empleadoID,
			)
			if err != nil {
				return err
			}
			if len(existing) > 0 {
				out, err = db.SelectOne[AsistenciaRecord](txCtx,
					`update public.rrhh_asistencias set salida = now(), nota = coalesce(?, nota), updated_at = now()
					 where tenant_id = ? and id = ?
					 returning id, tenant_id, empleado_id, to_char(fecha, 'YYYY-MM-DD') as fecha, entrada, salida, minutos_extra, estado, fuente, nota`,
					nullableStr(nota), tenantID, existing[0].ID,
				)
				return err
			}
		}
		var qerr error
		out, qerr = db.SelectOne[AsistenciaRecord](txCtx,
			`insert into public.rrhh_asistencias
			 (tenant_id, empleado_id, fecha, entrada, minutos_extra, estado, fuente, nota, created_at, updated_at)
			 values (?, ?, current_date, now(), 0, 'asistencia', ?, ?, now(), now())
			 returning id, tenant_id, empleado_id, to_char(fecha, 'YYYY-MM-DD') as fecha, entrada, salida, minutos_extra, estado, fuente, nota`,
			tenantID, empleadoID, strings.TrimSpace(fuente), nullableStr(nota),
		)
		return qerr
	})
	return out, err
}

func CorrectAsistencia(ctx context.Context, tenantID, asistenciaID int64, minutosExtra int, estado, nota string) (AsistenciaRecord, error) {
	if strings.TrimSpace(estado) == "" {
		estado = "asistencia"
	}
	var out AsistenciaRecord
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.SelectOne[AsistenciaRecord](txCtx,
			`update public.rrhh_asistencias set minutos_extra = ?, estado = ?, nota = ?, updated_at = now()
			 where tenant_id = ? and id = ?
			 returning id, tenant_id, empleado_id, to_char(fecha, 'YYYY-MM-DD') as fecha, entrada, salida, minutos_extra, estado, fuente, nota`,
			minutosExtra, strings.TrimSpace(estado), nullableStr(nota), tenantID, asistenciaID,
		)
		return qerr
	})
	return out, err
}

func GetCotizacion(ctx context.Context, tenantID, id int64) (CotizacionRecord, error) {
	var out CotizacionRecord
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.SelectOne[CotizacionRecord](txCtx,
			`select id, tenant_id, folio, paciente_id, prospecto_nombre, subtotal::float8 as subtotal,
			        descuento::float8 as descuento, iva::float8 as iva, total::float8 as total, estado,
			        to_char(vigente_hasta,'YYYY-MM-DD') as vigente_hasta, coalesce(created_at, now()) as created_at
			 from salud.cotizaciones where tenant_id = ? and id = ?`,
			tenantID, id,
		)
		return qerr
	})
	return out, err
}

func AcceptCotizacion(ctx context.Context, tenantID, id int64) (CotizacionRecord, error) {
	var out CotizacionRecord
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.SelectOne[CotizacionRecord](txCtx,
			`update salud.cotizaciones set estado = 'aceptada', aceptada_en = now(), updated_at = now()
			 where tenant_id = ? and id = ?
			 returning id, tenant_id, folio, paciente_id, prospecto_nombre, subtotal::float8 as subtotal,
			           descuento::float8 as descuento, iva::float8 as iva, total::float8 as total, estado,
			           to_char(vigente_hasta,'YYYY-MM-DD') as vigente_hasta, coalesce(created_at, now()) as created_at`,
			tenantID, id,
		)
		return qerr
	})
	return out, err
}

func ConvertCotizacion(ctx context.Context, tenantID, id int64) (CotizacionRecord, error) {
	var out CotizacionRecord
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		cur, err := db.SelectOne[CotizacionRecord](txCtx,
			`select id, tenant_id, folio, paciente_id, prospecto_nombre, subtotal::float8 as subtotal,
			        descuento::float8 as descuento, iva::float8 as iva, total::float8 as total, estado,
			        to_char(vigente_hasta,'YYYY-MM-DD') as vigente_hasta, coalesce(created_at, now()) as created_at
			 from salud.cotizaciones where tenant_id = ? and id = ? for update`,
			tenantID, id,
		)
		if err != nil {
			return err
		}
		if cur.Estado != "aceptada" {
			return ErrCotizacionState
		}
		out, err = db.SelectOne[CotizacionRecord](txCtx,
			`update salud.cotizaciones set estado = 'convertida', convertida_en = now(), updated_at = now()
			 where tenant_id = ? and id = ?
			 returning id, tenant_id, folio, paciente_id, prospecto_nombre, subtotal::float8 as subtotal,
			           descuento::float8 as descuento, iva::float8 as iva, total::float8 as total, estado,
			           to_char(vigente_hasta,'YYYY-MM-DD') as vigente_hasta, coalesce(created_at, now()) as created_at`,
			tenantID, id,
		)
		return err
	})
	return out, err
}

func AuthorizeCompraOrden(ctx context.Context, tenantID, userID, ordenID int64) (CompraOrden, error) {
	var out CompraOrden
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.SelectOne[CompraOrden](txCtx,
			`update salud.compras_ordenes set estado = 'autorizada', autorizado_por = ?, autorizada_en = now(), updated_at = now()
			 where tenant_id = ? and id = ?
			 returning id, tenant_id, folio, proveedor_id, estado,
			           coalesce(subtotal,0)::float8 as subtotal, coalesce(iva,0)::float8 as iva, coalesce(total,0)::float8 as total, created_at`,
			userID, tenantID, ordenID,
		)
		return qerr
	})
	return out, err
}

// ValidateCompraIVA checks MX SAT IVA rules: 0% exempt or 16% standard within +/-$0.05 tolerance.
func ValidateCompraIVA(subtotal, iva float64) bool {
	if subtotal < 0 || iva < 0 {
		return false
	}
	if iva == 0 {
		return true
	}
	expected := roundCents(subtotal * 0.16)
	return math.Abs(iva-expected) <= 0.05
}
