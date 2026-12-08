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
	ErrRecetaAlreadyClose = errors.New("la receta ya fue cerrada anteriormente")
	ErrInvalidTransition  = errors.New("transición de estado no permitida para la solicitud")
)

type LoteMedicamentoRecord struct {
	ID                 int64    `json:"id" db:"id"`
	TenantID           int64    `json:"tenant_id" db:"tenant_id"`
	AlmacenID          *int64   `json:"almacen_id" db:"almacen_id"`
	MedicamentoID      int64    `json:"medicamento_id" db:"medicamento_id"`
	NumeroLote         string   `json:"numero_lote" db:"numero_lote"`
	FechaCaducidad     string   `json:"fecha_caducidad" db:"fecha_caducidad"`
	CantidadInicial    int      `json:"cantidad_inicial" db:"cantidad_inicial"`
	CantidadDisponible int      `json:"cantidad_disponible" db:"cantidad_disponible"`
	UnidadesPorCaja    int      `json:"unidades_por_caja" db:"unidades_por_caja"`
	CostoUnitario      *float64 `json:"costo_unitario" db:"costo_unitario"`
}

type ReceiveLoteInput struct {
	AlmacenID       int64
	MedicamentoID   int64
	NumeroLote      string
	FechaCaducidad  string
	Cantidad        int
	UnidadesPorCaja int
	CostoUnitario   float64
	Motivo          string
}

type RecetaSolicitudRecord struct {
	ID          string    `json:"id" db:"id"`
	TenantID    int64     `json:"tenant_id" db:"tenant_id"`
	NotaID      int64     `json:"nota_id" db:"nota_id"`
	NotaVersion int       `json:"nota_version" db:"nota_version"`
	NotaHash    string    `json:"nota_hash" db:"nota_hash"`
	Folio       string    `json:"folio" db:"folio"`
	EnviadaPor  int64     `json:"enviada_por" db:"enviada_por"`
	EnviadaEn   time.Time `json:"enviada_en" db:"enviada_en"`
}

type RecetaEntregaRecord struct {
	ID                 string    `json:"id" db:"id"`
	TenantID           int64     `json:"tenant_id" db:"tenant_id"`
	SolicitudID        string    `json:"solicitud_id" db:"solicitud_id"`
	OperacionID        string    `json:"operacion_id" db:"operacion_id"`
	Partida            int       `json:"partida" db:"partida"`
	Cantidad           int       `json:"cantidad" db:"cantidad"`
	Tipo               string    `json:"tipo" db:"tipo"`
	AlmacenID          int64     `json:"almacen_id" db:"almacen_id"`
	EntregaOrigenID    *string   `json:"entrega_origen_id" db:"entrega_origen_id"`
	MovimientoOrigenID *int64    `json:"movimiento_origen_id" db:"movimiento_origen_id"`
	RealizadoPor       int64     `json:"realizado_por" db:"realizado_por"`
	Motivo             string    `json:"motivo" db:"motivo"`
	OcurridoEn         time.Time `json:"ocurrido_en" db:"ocurrido_en"`
}

type RecetaCierreRecord struct {
	ID           string    `json:"id" db:"id"`
	TenantID     int64     `json:"tenant_id" db:"tenant_id"`
	SolicitudID  string    `json:"solicitud_id" db:"solicitud_id"`
	OperacionID  string    `json:"operacion_id" db:"operacion_id"`
	Tipo         string    `json:"tipo" db:"tipo"`
	RealizadoPor int64     `json:"realizado_por" db:"realizado_por"`
	Motivo       string    `json:"motivo" db:"motivo"`
	OcurridoEn   time.Time `json:"ocurrido_en" db:"ocurrido_en"`
}

type FarmaciaSolicitudRecord struct {
	ID                   int64     `json:"id" db:"id"`
	TenantID             int64     `json:"tenant_id" db:"tenant_id"`
	Folio                string    `json:"folio" db:"folio"`
	AlmacenSolicitanteID *int64    `json:"almacen_solicitante_id" db:"almacen_solicitante_id"`
	AlmacenSurtidorID    int64     `json:"almacen_surtidor_id" db:"almacen_surtidor_id"`
	Estado               string    `json:"estado" db:"estado"`
	Prioridad            string    `json:"prioridad" db:"prioridad"`
	Canal                string    `json:"canal" db:"canal"`
	Notas                *string   `json:"notas" db:"notas"`
	CreatedAt            time.Time `json:"created_at" db:"created_at"`
}

func CreateFarmaciaAlmacen(ctx context.Context, tenantID int64, nombre, codigo, tipo string, permiteCompras bool) (FarmaciaAlmacen, error) {
	if strings.TrimSpace(tipo) == "" {
		tipo = "farmacia"
	}
	var out FarmaciaAlmacen
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.SelectOne[FarmaciaAlmacen](txCtx,
			`insert into salud.farmacia_almacenes (tenant_id, nombre, codigo, tipo, permite_compras, activo, created_at, updated_at)
			 values (?, ?, ?, ?, ?, true, now(), now())
			 returning id, tenant_id, nombre, codigo, tipo, coalesce(permite_compras,false) as permite_compras, coalesce(activo,true) as activo`,
			tenantID, strings.TrimSpace(nombre), strings.ToUpper(strings.TrimSpace(codigo)), strings.TrimSpace(tipo), permiteCompras,
		)
		return qerr
	})
	return out, err
}

func UpdateFarmaciaAlmacen(ctx context.Context, tenantID, id int64, nombre, tipo string, permiteCompras, activo bool) (FarmaciaAlmacen, error) {
	var out FarmaciaAlmacen
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.SelectOne[FarmaciaAlmacen](txCtx,
			`update salud.farmacia_almacenes set nombre = ?, tipo = ?, permite_compras = ?, activo = ?, updated_at = now()
			 where tenant_id = ? and id = ?
			 returning id, tenant_id, nombre, codigo, tipo, coalesce(permite_compras,false) as permite_compras, coalesce(activo,true) as activo`,
			strings.TrimSpace(nombre), strings.TrimSpace(tipo), permiteCompras, activo, tenantID, id,
		)
		return qerr
	})
	return out, err
}

func ListLotesMedicamentos(ctx context.Context, tenantID int64, limit int) ([]LoteMedicamentoRecord, error) {
	limit = clampLimit(limit, 50, 100)
	return SelectInTenant[LoteMedicamentoRecord](ctx, tenantID,
		`select id, coalesce(tenant_id, ?) as tenant_id, almacen_id, medicamento_id, numero_lote,
		        to_char(fecha_caducidad, 'YYYY-MM-DD') as fecha_caducidad,
		        cantidad_inicial, cantidad_disponible, unidades_por_caja, costo_unitario::float8 as costo_unitario
		 from salud.lotes_medicamentos
		 where tenant_id = ? and deleted_at is null
		 order by fecha_caducidad asc, id asc limit ?`,
		tenantID, tenantID, limit,
	)
}

func appendFarmaciaMovimientoTx(txCtx context.Context, tenantID, almacenID, medID, loteID, userID int64, tipo string, cantidad, saldoLote int, motivo string) (FarmaciaMovimiento, error) {
	type prevRow struct {
		MovimientoHash *string `db:"movimiento_hash"`
	}
	prevs, _ := db.Select[prevRow](txCtx,
		`select movimiento_hash from salud.farmacia_movimientos where tenant_id = ? order by id desc limit 1`,
		tenantID,
	)
	prevHash := ""
	if len(prevs) > 0 && prevs[0].MovimientoHash != nil {
		prevHash = *prevs[0].MovimientoHash
	}
	now := time.Now().UTC()
	sum := sha256.Sum256([]byte(fmt.Sprintf("%s|%d|%d|%d|%d|%s|%d|%d|%s", prevHash, tenantID, almacenID, medID, loteID, tipo, cantidad, saldoLote, now.Format(time.RFC3339Nano))))
	movHash := hex.EncodeToString(sum[:])

	return db.SelectOne[FarmaciaMovimiento](txCtx,
		`insert into salud.farmacia_movimientos
		 (tenant_id, almacen_id, medicamento_id, lote_id, realizado_por, tipo, cantidad, saldo_lote, motivo, ocurrido_en, hash_anterior, movimiento_hash, created_at, updated_at)
		 values (?, ?, ?, ?, ?, ?, ?, ?, ?, now(), ?, ?, now(), now())
		 returning id, tenant_id, almacen_id, medicamento_id, tipo, cantidad::float8 as cantidad, saldo_lote::float8 as saldo_lote, movimiento_hash, ocurrido_en`,
		tenantID, almacenID, medID, loteID, userID, tipo, cantidad, saldoLote, nullableStr(motivo), nullableStr(prevHash), movHash,
	)
}

func ReceiveLoteMedicamento(ctx context.Context, tenantID, userID int64, in ReceiveLoteInput) (LoteMedicamentoRecord, FarmaciaMovimiento, error) {
	if in.UnidadesPorCaja <= 0 {
		in.UnidadesPorCaja = 1
	}
	if strings.TrimSpace(in.FechaCaducidad) == "" {
		in.FechaCaducidad = time.Now().UTC().AddDate(1, 0, 0).Format("2006-01-02")
	}
	if strings.TrimSpace(in.Motivo) == "" {
		in.Motivo = "Recepción de lote en almacén"
	}
	var lote LoteMedicamentoRecord
	var mov FarmaciaMovimiento
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		var err error
		lote, err = db.SelectOne[LoteMedicamentoRecord](txCtx,
			`insert into salud.lotes_medicamentos
			 (tenant_id, almacen_id, medicamento_id, numero_lote, fecha_caducidad, cantidad_inicial, cantidad_disponible, fecha_ingreso, unidades_por_caja, costo_unitario, created_at, updated_at)
			 values (?, ?, ?, ?, ?::date, ?, ?, current_date, ?, ?, now(), now())
			 returning id, tenant_id, almacen_id, medicamento_id, numero_lote,
			           to_char(fecha_caducidad, 'YYYY-MM-DD') as fecha_caducidad,
			           cantidad_inicial, cantidad_disponible, unidades_por_caja, costo_unitario::float8 as costo_unitario`,
			tenantID, in.AlmacenID, in.MedicamentoID, strings.TrimSpace(in.NumeroLote), in.FechaCaducidad,
			in.Cantidad, in.Cantidad, in.UnidadesPorCaja, roundCents(in.CostoUnitario),
		)
		if err != nil {
			return err
		}
		if _, err := db.Exec(txCtx,
			`update salud.medicamentos set stock_actual = coalesce(stock_actual, 0) + ?, updated_at = now()
			 where tenant_id = ? and id = ?`,
			in.Cantidad, tenantID, in.MedicamentoID,
		); err != nil {
			return err
		}
		mov, err = appendFarmaciaMovimientoTx(txCtx, tenantID, in.AlmacenID, in.MedicamentoID, lote.ID, userID, "entrada", in.Cantidad, in.Cantidad, in.Motivo)
		return err
	})
	return lote, mov, err
}

func DispenseFromLote(ctx context.Context, tenantID, userID, almacenID, medID, loteID int64, cantidad int, motivo string) (FarmaciaMovimiento, error) {
	if strings.TrimSpace(motivo) == "" {
		motivo = "Dispensación clínica"
	}
	var mov FarmaciaMovimiento
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		type loteRow struct {
			ID                 int64 `db:"id"`
			CantidadDisponible int   `db:"cantidad_disponible"`
		}
		l, err := db.SelectOne[loteRow](txCtx,
			`select id, cantidad_disponible from salud.lotes_medicamentos
			 where tenant_id = ? and id = ? and medicamento_id = ? for update`,
			tenantID, loteID, medID,
		)
		if err != nil {
			return err
		}
		if l.CantidadDisponible < cantidad {
			return ErrInsufficientStock
		}
		newBal := l.CantidadDisponible - cantidad
		if _, err := db.Exec(txCtx,
			`update salud.lotes_medicamentos set cantidad_disponible = ?, updated_at = now() where tenant_id = ? and id = ?`,
			newBal, tenantID, loteID,
		); err != nil {
			return err
		}
		if _, err := db.Exec(txCtx,
			`update salud.medicamentos set stock_actual = greatest(0, coalesce(stock_actual, 0) - ?), updated_at = now()
			 where tenant_id = ? and id = ?`,
			cantidad, tenantID, medID,
		); err != nil {
			return err
		}
		mov, err = appendFarmaciaMovimientoTx(txCtx, tenantID, almacenID, medID, loteID, userID, "dispensacion", -cantidad, newBal, motivo)
		return err
	})
	return mov, err
}

func ListRecetaSolicitudes(ctx context.Context, tenantID int64, limit int) ([]RecetaSolicitudRecord, error) {
	limit = clampLimit(limit, 25, 100)
	return SelectInTenant[RecetaSolicitudRecord](ctx, tenantID,
		`select id::text as id, tenant_id, nota_id, nota_version, nota_hash, folio, enviada_por, enviada_en
		 from salud.receta_solicitudes where tenant_id = ? order by enviada_en desc limit ?`,
		tenantID, limit,
	)
}

func GetRecetaSolicitudByFolio(ctx context.Context, tenantID int64, folio string) (RecetaSolicitudRecord, error) {
	var out RecetaSolicitudRecord
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.SelectOne[RecetaSolicitudRecord](txCtx,
			`select id::text as id, tenant_id, nota_id, nota_version, nota_hash, folio, enviada_por, enviada_en
			 from salud.receta_solicitudes where tenant_id = ? and folio = ?`,
			tenantID, strings.TrimSpace(folio),
		)
		return qerr
	})
	return out, err
}

func ListRecetaEntregas(ctx context.Context, tenantID int64, solicitudID string) ([]RecetaEntregaRecord, error) {
	return SelectInTenant[RecetaEntregaRecord](ctx, tenantID,
		`select id::text as id, tenant_id, solicitud_id::text as solicitud_id, operacion_id::text as operacion_id,
		        partida, cantidad, tipo, almacen_id, entrega_origen_id::text as entrega_origen_id,
		        movimiento_origen_id, realizado_por, motivo, ocurrido_en
		 from salud.receta_entregas where tenant_id = ? and solicitud_id = ?::uuid order by ocurrido_en asc`,
		tenantID, solicitudID,
	)
}

func GetRecetaCierre(ctx context.Context, tenantID int64, solicitudID string) (*RecetaCierreRecord, error) {
	rows, err := SelectInTenant[RecetaCierreRecord](ctx, tenantID,
		`select id::text as id, tenant_id, solicitud_id::text as solicitud_id, operacion_id::text as operacion_id,
		        tipo, realizado_por, motivo, ocurrido_en
		 from salud.receta_cierres where tenant_id = ? and solicitud_id = ?::uuid limit 1`,
		tenantID, solicitudID,
	)
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	return &rows[0], nil
}

func SendNoteToPharmacy(ctx context.Context, tenantID, userID, notaID int64) (RecetaSolicitudRecord, error) {
	var out RecetaSolicitudRecord
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		note, err := db.SelectOne[ClinicalNoteRecord](txCtx,
			`select id, tenant_id, paciente_id, autor_id, tipo_nota, contenido, version, estado, firmada_en, firma_hash, created_at
			 from salud.notas_clinicas where tenant_id = ? and id = ?`,
			tenantID, notaID,
		)
		if err != nil {
			return err
		}
		if note.FirmadaEn == nil && note.Estado != "firmada" && note.Estado != "firmado" {
			return ErrNoteNotSigned
		}
		notaHash := ""
		if note.FirmaHash != nil {
			notaHash = *note.FirmaHash
		} else {
			sum := sha256.Sum256([]byte(fmt.Sprintf("%d|%s", note.ID, note.Contenido)))
			notaHash = hex.EncodeToString(sum[:])
		}
		recID := uuid.NewString()
		folio := fmt.Sprintf("REC-%d-%d", notaID, time.Now().UnixNano()%100000)

		out, err = db.SelectOne[RecetaSolicitudRecord](txCtx,
			`insert into salud.receta_solicitudes
			 (id, tenant_id, nota_id, nota_version, nota_hash, folio, enviada_por, enviada_en)
			 values (?::uuid, ?, ?, ?, ?, ?, ?, now())
			 returning id::text as id, tenant_id, nota_id, nota_version, nota_hash, folio, enviada_por, enviada_en`,
			recID, tenantID, note.ID, note.Version, notaHash, folio, userID,
		)
		return err
	})
	return out, err
}

func FulfillRecetaEntrega(ctx context.Context, tenantID, userID int64, folio string, almacenID int64, partida, cantidad int, motivo string) (RecetaEntregaRecord, error) {
	if strings.TrimSpace(motivo) == "" {
		motivo = "Entrega de receta en farmacia"
	}
	var out RecetaEntregaRecord
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		sol, err := db.SelectOne[RecetaSolicitudRecord](txCtx,
			`select id::text as id, tenant_id, nota_id, nota_version, nota_hash, folio, enviada_por, enviada_en
			 from salud.receta_solicitudes where tenant_id = ? and folio = ?`,
			tenantID, strings.TrimSpace(folio),
		)
		if err != nil {
			return err
		}
		cierres, _ := db.Select[RecetaCierreRecord](txCtx,
			`select id::text as id, tenant_id, solicitud_id::text as solicitud_id, operacion_id::text as operacion_id, tipo, realizado_por, motivo, ocurrido_en
			 from salud.receta_cierres where tenant_id = ? and solicitud_id = ?::uuid limit 1`,
			tenantID, sol.ID,
		)
		if len(cierres) > 0 {
			return ErrRecetaAlreadyClose
		}
		out, err = db.SelectOne[RecetaEntregaRecord](txCtx,
			`insert into salud.receta_entregas
			 (id, tenant_id, solicitud_id, operacion_id, partida, cantidad, tipo, almacen_id, realizado_por, motivo, ocurrido_en)
			 values (?::uuid, ?, ?::uuid, ?::uuid, ?, ?, 'entrega', ?, ?, ?, now())
			 returning id::text as id, tenant_id, solicitud_id::text as solicitud_id, operacion_id::text as operacion_id,
			           partida, cantidad, tipo, almacen_id, entrega_origen_id::text as entrega_origen_id,
			           movimiento_origen_id, realizado_por, motivo, ocurrido_en`,
			uuid.NewString(), tenantID, sol.ID, uuid.NewString(), partida, cantidad, almacenID, userID, strings.TrimSpace(motivo),
		)
		return err
	})
	return out, err
}

func ReturnRecetaEntrega(ctx context.Context, tenantID, userID int64, folio, entregaOrigenID string, movimientoOrigenID, almacenID int64, partida, cantidad int, motivo string) (RecetaEntregaRecord, error) {
	if strings.TrimSpace(motivo) == "" {
		motivo = "Devolución de medicamento de receta"
	}
	var out RecetaEntregaRecord
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		sol, err := db.SelectOne[RecetaSolicitudRecord](txCtx,
			`select id::text as id, tenant_id, nota_id, nota_version, nota_hash, folio, enviada_por, enviada_en
			 from salud.receta_solicitudes where tenant_id = ? and folio = ?`,
			tenantID, strings.TrimSpace(folio),
		)
		if err != nil {
			return err
		}
		out, err = db.SelectOne[RecetaEntregaRecord](txCtx,
			`insert into salud.receta_entregas
			 (id, tenant_id, solicitud_id, operacion_id, partida, cantidad, tipo, almacen_id, entrega_origen_id, movimiento_origen_id, realizado_por, motivo, ocurrido_en)
			 values (?::uuid, ?, ?::uuid, ?::uuid, ?, ?, 'devolucion', ?, ?::uuid, ?, ?, ?, now())
			 returning id::text as id, tenant_id, solicitud_id::text as solicitud_id, operacion_id::text as operacion_id,
			           partida, cantidad, tipo, almacen_id, entrega_origen_id::text as entrega_origen_id,
			           movimiento_origen_id, realizado_por, motivo, ocurrido_en`,
			uuid.NewString(), tenantID, sol.ID, uuid.NewString(), partida, cantidad, almacenID, entregaOrigenID, movimientoOrigenID, userID, strings.TrimSpace(motivo),
		)
		return err
	})
	return out, err
}

func CloseRecetaSolicitud(ctx context.Context, tenantID, userID int64, folio, motivo string) (RecetaCierreRecord, error) {
	if strings.TrimSpace(motivo) == "" {
		motivo = "Cierre operativo de receta"
	}
	var out RecetaCierreRecord
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		sol, err := db.SelectOne[RecetaSolicitudRecord](txCtx,
			`select id::text as id, tenant_id, nota_id, nota_version, nota_hash, folio, enviada_por, enviada_en
			 from salud.receta_solicitudes where tenant_id = ? and folio = ?`,
			tenantID, strings.TrimSpace(folio),
		)
		if err != nil {
			return err
		}
		existing, _ := db.Select[RecetaCierreRecord](txCtx,
			`select id::text as id, tenant_id, solicitud_id::text as solicitud_id, operacion_id::text as operacion_id, tipo, realizado_por, motivo, ocurrido_en
			 from salud.receta_cierres where tenant_id = ? and solicitud_id = ?::uuid limit 1`,
			tenantID, sol.ID,
		)
		if len(existing) > 0 {
			return ErrRecetaAlreadyClose
		}
		out, err = db.SelectOne[RecetaCierreRecord](txCtx,
			`insert into salud.receta_cierres
			 (id, tenant_id, solicitud_id, operacion_id, tipo, realizado_por, motivo, ocurrido_en)
			 values (?::uuid, ?, ?::uuid, ?::uuid, 'cancelada', ?, ?, now())
			 returning id::text as id, tenant_id, solicitud_id::text as solicitud_id, operacion_id::text as operacion_id,
			           tipo, realizado_por, motivo, ocurrido_en`,
			uuid.NewString(), tenantID, sol.ID, uuid.NewString(), userID, strings.TrimSpace(motivo),
		)
		return err
	})
	return out, err
}

func ListFarmaciaSolicitudes(ctx context.Context, tenantID int64, limit int) ([]FarmaciaSolicitudRecord, error) {
	limit = clampLimit(limit, 25, 100)
	return SelectInTenant[FarmaciaSolicitudRecord](ctx, tenantID,
		`select id, tenant_id, folio, almacen_solicitante_id, almacen_surtidor_id, estado, prioridad, canal, notas, coalesce(created_at, now()) as created_at
		 from salud.farmacia_solicitudes where tenant_id = ? order by id desc limit ?`,
		tenantID, limit,
	)
}

func CreateFarmaciaSolicitud(ctx context.Context, tenantID, userID, almacenSolicitanteID, almacenSurtidorID int64, prioridad, notas string, medID int64, cantidad int) (FarmaciaSolicitudRecord, error) {
	if prioridad == "" {
		prioridad = "normal"
	}
	if cantidad <= 0 {
		cantidad = 1
	}
	folio := fmt.Sprintf("SOL-%d-%d", tenantID, time.Now().UnixNano()%1000000)
	var out FarmaciaSolicitudRecord
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		var err error
		out, err = db.SelectOne[FarmaciaSolicitudRecord](txCtx,
			`insert into salud.farmacia_solicitudes
			 (tenant_id, folio, almacen_solicitante_id, almacen_surtidor_id, estado, prioridad, canal, catalogo, creada_por, creada_en, notas, created_at, updated_at)
			 values (?, ?, ?, ?, 'borrador', ?, 'entre_almacenes', 'salud', ?, now(), ?, now(), now())
			 returning id, tenant_id, folio, almacen_solicitante_id, almacen_surtidor_id, estado, prioridad, canal, notas, coalesce(created_at, now()) as created_at`,
			tenantID, folio, almacenSolicitanteID, almacenSurtidorID, prioridad, userID, nullableStr(notas),
		)
		if err != nil {
			return err
		}
		if medID > 0 {
			_, err = db.Exec(txCtx,
				`insert into salud.farmacia_solicitud_partidas
				 (tenant_id, solicitud_id, medicamento_id, cantidad_solicitada, cantidad_surtida, cantidad_recibida, created_at, updated_at)
				 values (?, ?, ?, ?, 0, 0, now(), now())`,
				tenantID, out.ID, medID, cantidad,
			)
		}
		return err
	})
	return out, err
}

func TransitionFarmaciaSolicitud(ctx context.Context, tenantID, userID, solicitudID int64, action, motivo string) (FarmaciaSolicitudRecord, error) {
	var out FarmaciaSolicitudRecord
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		cur, err := db.SelectOne[FarmaciaSolicitudRecord](txCtx,
			`select id, tenant_id, folio, almacen_solicitante_id, almacen_surtidor_id, estado, prioridad, canal, notas, coalesce(created_at, now()) as created_at
			 from salud.farmacia_solicitudes where tenant_id = ? and id = ? for update`,
			tenantID, solicitudID,
		)
		if err != nil {
			return err
		}

		switch action {
		case "enviar":
			if cur.Estado != "borrador" {
				return ErrInvalidTransition
			}
			out, err = db.SelectOne[FarmaciaSolicitudRecord](txCtx,
				`update salud.farmacia_solicitudes set estado = 'enviada', enviada_por = ?, enviada_en = now(), updated_at = now()
				 where tenant_id = ? and id = ?
				 returning id, tenant_id, folio, almacen_solicitante_id, almacen_surtidor_id, estado, prioridad, canal, notas, coalesce(created_at, now()) as created_at`,
				userID, tenantID, solicitudID,
			)
		case "aprobar":
			if cur.Estado != "enviada" {
				return ErrInvalidTransition
			}
			if _, err := db.Exec(txCtx, `update salud.farmacia_solicitud_partidas set cantidad_aprobada = cantidad_solicitada, updated_at = now() where tenant_id = ? and solicitud_id = ?`, tenantID, solicitudID); err != nil {
				return err
			}
			out, err = db.SelectOne[FarmaciaSolicitudRecord](txCtx,
				`update salud.farmacia_solicitudes set estado = 'aprobada', aprobada_por = ?, aprobada_en = now(), updated_at = now()
				 where tenant_id = ? and id = ?
				 returning id, tenant_id, folio, almacen_solicitante_id, almacen_surtidor_id, estado, prioridad, canal, notas, coalesce(created_at, now()) as created_at`,
				userID, tenantID, solicitudID,
			)
		case "rechazar":
			if cur.Estado != "enviada" && cur.Estado != "aprobada" {
				return ErrInvalidTransition
			}
			out, err = db.SelectOne[FarmaciaSolicitudRecord](txCtx,
				`update salud.farmacia_solicitudes set estado = 'rechazada', rechazada_por = ?, rechazada_en = now(), motivo_rechazo = ?, updated_at = now()
				 where tenant_id = ? and id = ?
				 returning id, tenant_id, folio, almacen_solicitante_id, almacen_surtidor_id, estado, prioridad, canal, notas, coalesce(created_at, now()) as created_at`,
				userID, nullableStr(motivo), tenantID, solicitudID,
			)
		case "surtir":
			if cur.Estado != "aprobada" {
				return ErrInvalidTransition
			}
			if _, err := db.Exec(txCtx, `update salud.farmacia_solicitud_partidas set cantidad_surtida = coalesce(cantidad_aprobada, 0), updated_at = now() where tenant_id = ? and solicitud_id = ?`, tenantID, solicitudID); err != nil {
				return err
			}
			out, err = db.SelectOne[FarmaciaSolicitudRecord](txCtx,
				`update salud.farmacia_solicitudes set estado = 'surtida', surtida_por = ?, surtida_en = now(), updated_at = now()
				 where tenant_id = ? and id = ?
				 returning id, tenant_id, folio, almacen_solicitante_id, almacen_surtidor_id, estado, prioridad, canal, notas, coalesce(created_at, now()) as created_at`,
				userID, tenantID, solicitudID,
			)
		case "recibir":
			if cur.Estado != "surtida" && cur.Estado != "surtida_parcial" {
				return ErrInvalidTransition
			}
			if _, err := db.Exec(txCtx, `update salud.farmacia_solicitud_partidas set cantidad_recibida = cantidad_surtida, updated_at = now() where tenant_id = ? and solicitud_id = ?`, tenantID, solicitudID); err != nil {
				return err
			}
			out, err = db.SelectOne[FarmaciaSolicitudRecord](txCtx,
				`update salud.farmacia_solicitudes set estado = 'recibida', recibida_por = ?, recibida_en = now(), updated_at = now()
				 where tenant_id = ? and id = ?
				 returning id, tenant_id, folio, almacen_solicitante_id, almacen_surtidor_id, estado, prioridad, canal, notas, coalesce(created_at, now()) as created_at`,
				userID, tenantID, solicitudID,
			)
		case "cancelar":
			if cur.Estado != "borrador" && cur.Estado != "enviada" {
				return ErrInvalidTransition
			}
			out, err = db.SelectOne[FarmaciaSolicitudRecord](txCtx,
				`update salud.farmacia_solicitudes set estado = 'cancelada', cancelada_por = ?, cancelada_en = now(), updated_at = now()
				 where tenant_id = ? and id = ?
				 returning id, tenant_id, folio, almacen_solicitante_id, almacen_surtidor_id, estado, prioridad, canal, notas, coalesce(created_at, now()) as created_at`,
				userID, tenantID, solicitudID,
			)
		case "escalar":
			out, err = db.SelectOne[FarmaciaSolicitudRecord](txCtx,
				`update salud.farmacia_solicitudes set prioridad = 'urgente', updated_at = now()
				 where tenant_id = ? and id = ?
				 returning id, tenant_id, folio, almacen_solicitante_id, almacen_surtidor_id, estado, prioridad, canal, notas, coalesce(created_at, now()) as created_at`,
				tenantID, solicitudID,
			)
		default:
			return ErrInvalidTransition
		}
		return err
	})
	return out, err
}
