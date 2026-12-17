package actions

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"go.laravel.com/db"

	"app/security"
)

type HospitalAsset struct {
	ID                   int64     `json:"id" db:"id"`
	TenantID             int64     `json:"tenant_id" db:"tenant_id"`
	CodigoActivo         string    `json:"codigo_activo" db:"codigo_activo"`
	NumeroSerie          *string   `json:"numero_serie" db:"numero_serie"`
	Nombre               string    `json:"nombre" db:"nombre"`
	Categoria            string    `json:"categoria" db:"categoria"`
	Marca                *string   `json:"marca" db:"marca"`
	Modelo               *string   `json:"modelo" db:"modelo"`
	Ubicacion            string    `json:"ubicacion" db:"ubicacion"`
	ResguardoPersona     *string   `json:"resguardo_persona" db:"resguardo_persona"`
	Estado               string    `json:"estado" db:"estado"`
	TarifaHora           float64   `json:"tarifa_hora" db:"tarifa_hora"`
	TarifaDia            float64   `json:"tarifa_dia" db:"tarifa_dia"`
	UltimoMantenimiento  *string   `json:"ultimo_mantenimiento" db:"ultimo_mantenimiento"`
	ProximoMantenimiento *string   `json:"proximo_mantenimiento" db:"proximo_mantenimiento"`
	VidaUtilHasta        *string   `json:"vida_util_hasta" db:"vida_util_hasta"`
	Notas                *string   `json:"notas" db:"notas"`
	CreatedAt            time.Time `json:"created_at" db:"created_at"`
}

type CreateHospitalAssetInput struct {
	TenantID             int64
	CodigoActivo         string
	NumeroSerie          string
	Nombre               string
	Categoria            string
	Marca                string
	Modelo               string
	Ubicacion            string
	ResguardoPersona     string
	TarifaHora           float64
	TarifaDia            float64
	UltimoMantenimiento  string
	ProximoMantenimiento string
	VidaUtilHasta        string
	Notas                string
}

type CEYEInstrumentTray struct {
	ID                  int64      `json:"id" db:"id"`
	TenantID            int64      `json:"tenant_id" db:"tenant_id"`
	Codigo              string     `json:"codigo" db:"codigo"`
	Nombre              string     `json:"nombre" db:"nombre"`
	Especialidad        string     `json:"especialidad" db:"especialidad"`
	PiezasTotales       int        `json:"piezas_totales" db:"piezas_totales"`
	PiezasVerificadas   int        `json:"piezas_verificadas" db:"piezas_verificadas"`
	Estado              string     `json:"estado" db:"estado"`
	LoteAutoclave       *string    `json:"lote_autoclave" db:"lote_autoclave"`
	EsterilizadoEn      *time.Time `json:"esterilizado_en" db:"esterilizado_en"`
	VigenciaEsterilidad *string    `json:"vigencia_esterilidad" db:"vigencia_esterilidad"`
	UbicacionActual     string     `json:"ubicacion_actual" db:"ubicacion_actual"`
	Notas               *string    `json:"notas" db:"notas"`
	CreatedAt           time.Time  `json:"created_at" db:"created_at"`
}

type CreateCEYETrayInput struct {
	TenantID      int64
	Codigo        string
	Nombre        string
	Especialidad  string
	PiezasTotales int
	LoteAutoclave string
	Vigencia      string
	Ubicacion     string
	Notas         string
}

type HospitalLinenStock struct {
	ID                 int64     `json:"id" db:"id"`
	TenantID           int64     `json:"tenant_id" db:"tenant_id"`
	Codigo             string    `json:"codigo" db:"codigo"`
	Nombre             string    `json:"nombre" db:"nombre"`
	Tipo               string    `json:"tipo" db:"tipo"`
	QtyLimpioAlmacen   int       `json:"qty_limpio_almacen" db:"qty_limpio_almacen"`
	QtyEnHabitaciones  int       `json:"qty_en_habitaciones" db:"qty_en_habitaciones"`
	QtySucioLavanderia int       `json:"qty_sucio_lavanderia" db:"qty_sucio_lavanderia"`
	QtyMermaBaja       int       `json:"qty_merma_baja" db:"qty_merma_baja"`
	StockMinimo        int       `json:"stock_minimo" db:"stock_minimo"`
	Notas              *string   `json:"notas" db:"notas"`
	CreatedAt          time.Time `json:"created_at" db:"created_at"`
}

var allowedAssetCategories = map[string]bool{
	"equipo_biomedico":   true,
	"maquina":            true,
	"cama":               true,
	"camilla":            true,
	"colchon":            true,
	"instrumental_menor": true,
	"mobiliario":         true,
}

var allowedTrayStates = map[string]bool{
	"esteril_disponible": true,
	"en_quirofano":       true,
	"sucio_recepcion":    true,
	"en_esterilizacion":  true,
	"incompleto":         true,
}

var allowedAssetStates = map[string]bool{
	"disponible":    true,
	"en_uso":        true,
	"mantenimiento": true,
	"sanitizacion":  true,
	"baja":          true,
}

func CreateHospitalAsset(ctx context.Context, in CreateHospitalAssetInput) (HospitalAsset, error) {
	if in.TenantID <= 0 {
		return HospitalAsset{}, errors.New("tenant_id obligatorio")
	}
	codigo := strings.ToUpper(strings.TrimSpace(in.CodigoActivo))
	nombre := strings.TrimSpace(in.Nombre)
	if codigo == "" || nombre == "" {
		return HospitalAsset{}, errors.New("código patrimonial y nombre del activo son obligatorios")
	}
	cat := strings.ToLower(strings.TrimSpace(in.Categoria))
	if !allowedAssetCategories[cat] {
		cat = "equipo_biomedico"
	}
	if !validRate(in.TarifaHora) || !validRate(in.TarifaDia) {
		return HospitalAsset{}, errors.New("las tarifas deben ser números válidos y no negativos")
	}
	ubic := strings.TrimSpace(in.Ubicacion)
	if ubic == "" {
		ubic = "Almacén Central"
	}
	now := time.Now().UTC()
	rec, err := db.SelectOne[HospitalAsset](ctx,
		`insert into public.hospital_assets
		 (tenant_id, codigo_activo, numero_serie, nombre, categoria, marca, modelo, ubicacion,
		  resguardo_persona, estado, tarifa_hora, tarifa_dia, ultimo_mantenimiento, proximo_mantenimiento,
		  vida_util_hasta, notas, created_at, updated_at)
		 values (?, ?, ?, ?, ?, ?, ?, ?, ?, 'disponible', ?, ?, ?, ?, ?, ?, ?, ?)
		 returning id, tenant_id, codigo_activo, numero_serie, nombre, categoria, marca, modelo, ubicacion,
		           resguardo_persona, estado, tarifa_hora::float8 as tarifa_hora, tarifa_dia::float8 as tarifa_dia,
		           ultimo_mantenimiento, proximo_mantenimiento, vida_util_hasta, notas, created_at`,
		in.TenantID, codigo, nullIfEmpty(in.NumeroSerie), nombre, cat, nullIfEmpty(in.Marca), nullIfEmpty(in.Modelo), ubic,
		nullIfEmpty(in.ResguardoPersona), in.TarifaHora, in.TarifaDia, nullIfEmpty(in.UltimoMantenimiento),
		nullIfEmpty(in.ProximoMantenimiento), nullIfEmpty(in.VidaUtilHasta), nullIfEmpty(in.Notas), now, now,
	)
	if err != nil {
		return HospitalAsset{}, err
	}
	_ = security.RecordAudit(ctx, "inventory.hospital_asset_created", "public.hospital_assets", rec.ID, map[string]any{
		"codigo":    rec.CodigoActivo,
		"categoria": rec.Categoria,
	})
	return rec, nil
}

func UpdateHospitalAssetStatus(ctx context.Context, tenantID, assetID int64, estado, ubicacion, resguardo string) error {
	estado = strings.ToLower(strings.TrimSpace(estado))
	if !allowedAssetStates[estado] {
		return errors.New("estado de activo no válido")
	}
	res, err := db.Exec(ctx,
		`update public.hospital_assets
		 set estado = ?,
		     ubicacion = coalesce(nullif(?, ''), ubicacion),
		     resguardo_persona = coalesce(nullif(?, ''), resguardo_persona),
		     updated_at = now()
		 where tenant_id = ? and id = ?`,
		estado, strings.TrimSpace(ubicacion), strings.TrimSpace(resguardo), tenantID, assetID,
	)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return errors.New("activo no encontrado")
	}
	return nil
}

func ListHospitalAssets(ctx context.Context, tenantID int64) ([]HospitalAsset, error) {
	return db.Select[HospitalAsset](ctx,
		`select id, tenant_id, codigo_activo, numero_serie, nombre, categoria, marca, modelo, ubicacion,
		        resguardo_persona, estado, tarifa_hora::float8 as tarifa_hora, tarifa_dia::float8 as tarifa_dia,
		        ultimo_mantenimiento, proximo_mantenimiento, vida_util_hasta, notas, created_at
		 from public.hospital_assets
		 where tenant_id = ?
		 order by categoria asc, codigo_activo asc`,
		tenantID,
	)
}

func CreateCEYEInstrumentTray(ctx context.Context, in CreateCEYETrayInput) (CEYEInstrumentTray, error) {
	if in.TenantID <= 0 {
		return CEYEInstrumentTray{}, errors.New("tenant_id obligatorio")
	}
	codigo := strings.ToUpper(strings.TrimSpace(in.Codigo))
	nombre := strings.TrimSpace(in.Nombre)
	if codigo == "" || nombre == "" {
		return CEYEInstrumentTray{}, errors.New("código y nombre de charola quirúrgica son obligatorios")
	}
	piezas := in.PiezasTotales
	if piezas <= 0 {
		piezas = 1
	}
	esp := strings.TrimSpace(in.Especialidad)
	if esp == "" {
		esp = "Cirugía General"
	}
	ubic := strings.TrimSpace(in.Ubicacion)
	if ubic == "" {
		ubic = "CEyE"
	}
	now := time.Now().UTC()
	var estEn *time.Time
	if strings.TrimSpace(in.LoteAutoclave) != "" {
		estEn = &now
	}
	rec, err := db.SelectOne[CEYEInstrumentTray](ctx,
		`insert into public.ceye_instrument_trays
		 (tenant_id, codigo, nombre, especialidad, piezas_totales, piezas_verificadas, estado,
		  lote_autoclave, esterilizado_en, vigencia_esterilidad, ubicacion_actual, notas, created_at, updated_at)
		 values (?, ?, ?, ?, ?, ?, 'esteril_disponible', ?, ?, ?, ?, ?, ?, ?)
		 returning id, tenant_id, codigo, nombre, especialidad, piezas_totales, piezas_verificadas, estado,
		           lote_autoclave, esterilizado_en, vigencia_esterilidad, ubicacion_actual, notas, created_at`,
		in.TenantID, codigo, nombre, esp, piezas, piezas,
		nullIfEmpty(in.LoteAutoclave), estEn, nullIfEmpty(in.Vigencia), ubic, nullIfEmpty(in.Notas), now, now,
	)
	if err != nil {
		return CEYEInstrumentTray{}, err
	}
	_ = security.RecordAudit(ctx, "inventory.ceye_tray_created", "public.ceye_instrument_trays", rec.ID, map[string]any{
		"codigo": rec.Codigo,
		"piezas": rec.PiezasTotales,
	})
	return rec, nil
}

func TransitionCEYETrayStatus(ctx context.Context, tenantID, trayID int64, estado string, piezasVerificadas int, loteAutoclave, vigencia, ubicacion string) (CEYEInstrumentTray, error) {
	tray, err := db.SelectOne[CEYEInstrumentTray](ctx,
		`select id, tenant_id, codigo, nombre, especialidad, piezas_totales, piezas_verificadas, estado,
		        lote_autoclave, esterilizado_en, vigencia_esterilidad, ubicacion_actual, notas, created_at
		 from public.ceye_instrument_trays
		 where tenant_id = ? and id = ? limit 1`,
		tenantID, trayID,
	)
	if err != nil {
		return CEYEInstrumentTray{}, errors.New("charola CEyE no encontrada")
	}
	estado = strings.ToLower(strings.TrimSpace(estado))
	if !allowedTrayStates[estado] {
		return CEYEInstrumentTray{}, errors.New("estado de charola CEyE no válido")
	}
	// Un valor negativo significa "no capturado": se asume la charola completa.
	// Cero piezas verificadas es un conteo real y deja la charola incompleta.
	if piezasVerificadas < 0 {
		piezasVerificadas = tray.PiezasTotales
	}
	if piezasVerificadas > tray.PiezasTotales {
		return CEYEInstrumentTray{}, fmt.Errorf("las piezas verificadas (%d) no pueden ser más que las piezas de la charola (%d)", piezasVerificadas, tray.PiezasTotales)
	}
	if piezasVerificadas < tray.PiezasTotales {
		estado = "incompleto"
	} else if estado == "incompleto" {
		// Completar el conteo de una charola incompleta no la vuelve estéril:
		// regresa a recepción para reprocesarla.
		estado = "sucio_recepcion"
	}
	now := time.Now().UTC()
	estEn := tray.EsterilizadoEn
	if estado == "esteril_disponible" {
		estEn = &now
	}
	updated, err := db.SelectOne[CEYEInstrumentTray](ctx,
		`update public.ceye_instrument_trays
		 set estado = ?,
		     piezas_verificadas = ?,
		     lote_autoclave = coalesce(nullif(?, ''), lote_autoclave),
		     esterilizado_en = ?,
		     vigencia_esterilidad = coalesce(nullif(?, ''), vigencia_esterilidad),
		     ubicacion_actual = coalesce(nullif(?, ''), ubicacion_actual),
		     updated_at = ?
		 where tenant_id = ? and id = ?
		 returning id, tenant_id, codigo, nombre, especialidad, piezas_totales, piezas_verificadas, estado,
		           lote_autoclave, esterilizado_en, vigencia_esterilidad, ubicacion_actual, notas, created_at`,
		estado, piezasVerificadas, strings.TrimSpace(loteAutoclave), estEn, strings.TrimSpace(vigencia),
		strings.TrimSpace(ubicacion), now, tenantID, trayID,
	)
	return updated, err
}

func ListCEYEInstrumentTrays(ctx context.Context, tenantID int64) ([]CEYEInstrumentTray, error) {
	return db.Select[CEYEInstrumentTray](ctx,
		`select id, tenant_id, codigo, nombre, especialidad, piezas_totales, piezas_verificadas, estado,
		        lote_autoclave, esterilizado_en, vigencia_esterilidad, ubicacion_actual, notas, created_at
		 from public.ceye_instrument_trays
		 where tenant_id = ?
		 order by codigo asc`,
		tenantID,
	)
}

func CreateLinenItem(ctx context.Context, tenantID int64, codigo, nombre, tipo string, qtyInicial, stockMin int, notas string) (HospitalLinenStock, error) {
	if tenantID <= 0 {
		return HospitalLinenStock{}, errors.New("tenant_id obligatorio")
	}
	codigo = strings.ToUpper(strings.TrimSpace(codigo))
	nombre = strings.TrimSpace(nombre)
	if codigo == "" || nombre == "" {
		return HospitalLinenStock{}, errors.New("código y nombre de prenda de ropería son obligatorios")
	}
	if qtyInicial < 0 || stockMin < 0 {
		return HospitalLinenStock{}, errors.New("las cantidades no pueden ser negativas")
	}
	tipo = strings.ToLower(strings.TrimSpace(tipo))
	if tipo == "" {
		tipo = "sabana"
	}
	now := time.Now().UTC()
	return db.SelectOne[HospitalLinenStock](ctx,
		`insert into public.hospital_linen_stocks
		 (tenant_id, codigo, nombre, tipo, qty_limpio_almacen, qty_en_habitaciones, qty_sucio_lavanderia, qty_merma_baja, stock_minimo, notas, created_at, updated_at)
		 values (?, ?, ?, ?, ?, 0, 0, 0, ?, ?, ?, ?)
		 returning id, tenant_id, codigo, nombre, tipo, qty_limpio_almacen, qty_en_habitaciones, qty_sucio_lavanderia, qty_merma_baja, stock_minimo, notas, created_at`,
		tenantID, codigo, nombre, tipo, qtyInicial, stockMin, nullIfEmpty(notas), now, now,
	)
}

// MoveLinenStock moves quantities across the 4 hospital laundry/linen buckets:
// - "dotar_piso": limpio_almacen -> en_habitaciones
// - "enviar_lavanderia": en_habitaciones -> sucio_lavanderia
// - "recibir_lavanderia": sucio_lavanderia -> limpio_almacen
// - "baja_merma": limpio_almacen/sucio_lavanderia -> merma_baja
// - "compra_alta": adds new clean pieces to limpio_almacen
func MoveLinenStock(ctx context.Context, tenantID, linenID int64, action string, qty int) (HospitalLinenStock, error) {
	if qty <= 0 {
		return HospitalLinenStock{}, errors.New("la cantidad a mover debe ser mayor a cero")
	}
	var result HospitalLinenStock
	err := db.Transaction(ctx, func(txCtx context.Context) error {
		item, err := db.SelectOne[HospitalLinenStock](txCtx,
			`select id, tenant_id, codigo, nombre, tipo, qty_limpio_almacen, qty_en_habitaciones, qty_sucio_lavanderia, qty_merma_baja, stock_minimo, notas, created_at
			 from public.hospital_linen_stocks where tenant_id = ? and id = ? limit 1
			 for update`,
			tenantID, linenID,
		)
		if err != nil {
			return errors.New("artículo de ropería no encontrado")
		}

		limpio, hab, sucio, merma := item.QtyLimpioAlmacen, item.QtyEnHabitaciones, item.QtySucioLavanderia, item.QtyMermaBaja
		switch strings.ToLower(strings.TrimSpace(action)) {
		case "dotar_piso":
			if limpio < qty {
				return errors.New("stock limpio insuficiente en almacén de ropería")
			}
			limpio -= qty
			hab += qty
		case "enviar_lavanderia":
			if hab < qty {
				return errors.New("cantidad insuficiente en habitaciones para enviar a lavandería")
			}
			hab -= qty
			sucio += qty
		case "recibir_lavanderia":
			if sucio < qty {
				return errors.New("cantidad insuficiente en lavandería para recibir")
			}
			sucio -= qty
			limpio += qty
		case "baja_merma":
			if sucio >= qty {
				sucio -= qty
			} else if limpio >= qty {
				limpio -= qty
			} else {
				return errors.New("stock insuficiente para registrar baja por merma")
			}
			merma += qty
		case "compra_alta":
			limpio += qty
		default:
			return errors.New("movimiento de ropería no válido")
		}

		result, err = db.SelectOne[HospitalLinenStock](txCtx,
			`update public.hospital_linen_stocks
			 set qty_limpio_almacen = ?, qty_en_habitaciones = ?, qty_sucio_lavanderia = ?, qty_merma_baja = ?, updated_at = now()
			 where tenant_id = ? and id = ?
			 returning id, tenant_id, codigo, nombre, tipo, qty_limpio_almacen, qty_en_habitaciones, qty_sucio_lavanderia, qty_merma_baja, stock_minimo, notas, created_at`,
			limpio, hab, sucio, merma, tenantID, linenID,
		)
		return err
	})
	return result, err
}

func ListLinenItems(ctx context.Context, tenantID int64) ([]HospitalLinenStock, error) {
	return db.Select[HospitalLinenStock](ctx,
		`select id, tenant_id, codigo, nombre, tipo, qty_limpio_almacen, qty_en_habitaciones, qty_sucio_lavanderia, qty_merma_baja, stock_minimo, notas, created_at
		 from public.hospital_linen_stocks
		 where tenant_id = ?
		 order by tipo asc, nombre asc`,
		tenantID,
	)
}

// validRate reports whether a tariff is a finite, non-negative number.
func validRate(v float64) bool {
	return v >= 0 && !math.IsNaN(v) && !math.IsInf(v, 0)
}
