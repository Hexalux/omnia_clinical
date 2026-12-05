package legacy

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.laravel.com/db"
)

var (
	ErrShiftAlreadyClosed = errors.New("el turno POS ya se encuentra cerrado")
	ErrInsufficientStock  = errors.New("stock insuficiente para realizar la salida")
)

type CreateMedicamentoInput struct {
	NombreComercial string  `json:"nombre_comercial"`
	PrincipioActivo string  `json:"principio_activo,omitempty"`
	PrecioVenta     float64 `json:"precio_venta"`
	StockInicial    int     `json:"stock_inicial,omitempty"`
	Controlado      string  `json:"controlado,omitempty"`
}

type OpenPosShiftInput struct {
	SucursalID   int64   `json:"sucursal_id"`
	AlmacenID    int64   `json:"almacen_id"`
	Caja         string  `json:"caja"`
	FondoInicial float64 `json:"fondo_inicial"`
}

type ClosePosShiftInput struct {
	EfectivoContado float64 `json:"efectivo_contado"`
}

type CreatePosVentaInput struct {
	TurnoID        int64   `json:"turno_id"`
	AlmacenID      int64   `json:"almacen_id"`
	PacienteID     *int64  `json:"paciente_id,omitempty"`
	IdempotencyKey string  `json:"idempotency_key,omitempty"`
	Subtotal       float64 `json:"subtotal"`
	Descuento      float64 `json:"descuento,omitempty"`
	IVA            float64 `json:"iva"`
	Total          float64 `json:"total"`
	Metodo         string  `json:"metodo"`
}

func CreateMedicamento(ctx context.Context, tenantID int64, in CreateMedicamentoInput) (MedicamentoRecord, error) {
	var out MedicamentoRecord
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.SelectOne[MedicamentoRecord](txCtx,
			`insert into salud.medicamentos
			 (tenant_id, nombre_comercial, principio_activo, stock_actual, precio_venta, controlado, activo, created_at, updated_at)
			 values (?, ?, ?, ?, ?, ?, true, now(), now())
			 returning id, tenant_id, nombre_comercial, principio_activo, coalesce(stock_actual,0)::float8 as stock_actual,
			           coalesce(precio_venta,0)::float8 as precio_venta, controlado::text as controlado, coalesce(activo,true) as activo`,
			tenantID,
			strings.TrimSpace(in.NombreComercial),
			nullableStr(in.PrincipioActivo),
			in.StockInicial,
			roundCents(in.PrecioVenta),
			nullableStr(in.Controlado),
		)
		return qerr
	})
	return out, err
}

func OpenPosShift(ctx context.Context, tenantID, userID int64, in OpenPosShiftInput) (PosTurno, error) {
	caja := strings.TrimSpace(in.Caja)
	if caja == "" {
		caja = "CAJA-01"
	}
	var out PosTurno
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.SelectOne[PosTurno](txCtx,
			`insert into salud.pos_turnos
			 (tenant_id, sucursal_id, almacen_id, caja, abierto_por, abierto_en, fondo_inicial, estado, created_at, updated_at)
			 values (?, ?, ?, ?, ?, now(), ?, 'abierto', now(), now())
			 returning id, tenant_id, caja, estado, coalesce(fondo_inicial,0)::float8 as fondo_inicial,
			           efectivo_esperado::float8 as efectivo_esperado, efectivo_contado::float8 as efectivo_contado, abierto_en, cerrado_en`,
			tenantID, in.SucursalID, in.AlmacenID, caja, userID, roundCents(in.FondoInicial),
		)
		return qerr
	})
	return out, err
}

func ClosePosShift(ctx context.Context, tenantID, turnoID, userID int64, in ClosePosShiftInput) (PosTurno, error) {
	var out PosTurno
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		cur, err := db.SelectOne[PosTurno](txCtx,
			`select id, tenant_id, caja, estado, coalesce(fondo_inicial,0)::float8 as fondo_inicial,
			        efectivo_esperado::float8 as efectivo_esperado, efectivo_contado::float8 as efectivo_contado, abierto_en, cerrado_en
			 from salud.pos_turnos where tenant_id = ? and id = ? for update`,
			tenantID, turnoID,
		)
		if err != nil {
			return err
		}
		if cur.Estado == "cerrado" || cur.CerradoEn != nil {
			return ErrShiftAlreadyClosed
		}

		type sumRow struct {
			Total float64 `db:"total"`
		}
		sales, err := db.SelectOne[sumRow](txCtx,
			`select coalesce(sum(total),0)::float8 as total from salud.pos_ventas
			 where tenant_id = ? and turno_id = ? and estado = 'pagada' and lower(metodo) = 'efectivo'`,
			tenantID, turnoID,
		)
		if err != nil {
			return err
		}
		esperado := roundCents(cur.FondoInicial + sales.Total)
		contado := roundCents(in.EfectivoContado)
		diff := roundCents(contado - esperado)

		out, err = db.SelectOne[PosTurno](txCtx,
			`update salud.pos_turnos
			 set estado = 'cerrado', cerrado_por = ?, cerrado_en = now(),
			     efectivo_esperado = ?, efectivo_contado = ?, diferencia = ?, updated_at = now()
			 where tenant_id = ? and id = ?
			 returning id, tenant_id, caja, estado, coalesce(fondo_inicial,0)::float8 as fondo_inicial,
			           efectivo_esperado::float8 as efectivo_esperado, efectivo_contado::float8 as efectivo_contado, abierto_en, cerrado_en`,
			userID, esperado, contado, diff, tenantID, turnoID,
		)
		return err
	})
	return out, err
}

func CreatePosVenta(ctx context.Context, tenantID, userID int64, in CreatePosVentaInput) (PosVenta, error) {
	idem := strings.TrimSpace(in.IdempotencyKey)
	if idem == "" {
		idem = uuid.NewString()
	}
	if _, err := uuid.Parse(idem); err != nil {
		return PosVenta{}, errors.New("idempotency_key debe ser un UUID válido")
	}
	folio := fmt.Sprintf("POS-%s-%04d", time.Now().Format("20060102"), time.Now().UnixNano()%10000)
	metodo := strings.TrimSpace(in.Metodo)
	if metodo == "" {
		metodo = "efectivo"
	}
	sum := sha256.Sum256([]byte(fmt.Sprintf("%d|%d|%s|%.2f|%s", tenantID, in.TurnoID, folio, in.Total, idem)))
	huella := hex.EncodeToString(sum[:])

	var out PosVenta
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		type idRow struct {
			ID int64 `db:"id"`
		}
		total := roundCents(in.Total)
		cobro, err := db.SelectOne[idRow](txCtx,
			`insert into salud.cobros
			 (tenant_id, paciente_id, concepto, descripcion, monto, metodo, porcentaje_comision_bancaria,
			  comision_bancaria, monto_neto, esquema_pago, porcentaje_honorario, honorario_medico,
			  estado, cobrado_por, cobrado_en, created_at, updated_at)
			 values (?, ?, 'venta_articulos', ?, ?, ?, 0, 0, ?, 'nomina_fija', 0, 0, 'pagado', ?, now(), now(), now())
			 returning id`,
			tenantID, in.PacienteID, "Venta POS "+folio, total, metodo, total, userID,
		)
		if err != nil {
			return err
		}

		var qerr error
		out, qerr = db.SelectOne[PosVenta](txCtx,
			`insert into salud.pos_ventas
			 (tenant_id, folio, turno_id, almacen_id, paciente_id, vendedor_id, idempotency_key,
			  subtotal, descuento, iva, total, metodo, cobro_id, estado, huella, created_at, updated_at)
			 values (?, ?, ?, ?, ?, ?, ?::uuid, ?, ?, ?, ?, ?, ?, 'pagada', ?, now(), now())
			 returning id, tenant_id, folio, turno_id, coalesce(subtotal,0)::float8 as subtotal,
			           coalesce(iva,0)::float8 as iva, coalesce(total,0)::float8 as total, metodo, estado, created_at`,
			tenantID, folio, in.TurnoID, in.AlmacenID, in.PacienteID, userID, idem,
			roundCents(in.Subtotal), roundCents(in.Descuento), roundCents(in.IVA), total, metodo, cobro.ID, huella,
		)
		return qerr
	})
	return out, err
}
