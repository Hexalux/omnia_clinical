package legacy

import (
	"context"
	"strings"
	"time"
)

type MedicamentoRecord struct {
	ID              int64   `json:"id" db:"id"`
	TenantID        int64   `json:"tenant_id" db:"tenant_id"`
	NombreComercial string  `json:"nombre_comercial" db:"nombre_comercial"`
	PrincipioActivo *string `json:"principio_activo" db:"principio_activo"`
	StockActual     float64 `json:"stock_actual" db:"stock_actual"`
	PrecioVenta     float64 `json:"precio_venta" db:"precio_venta"`
	Controlado      *string `json:"controlado" db:"controlado"`
	Activo          bool    `json:"activo" db:"activo"`
}

type FarmaciaAlmacen struct {
	ID              int64   `json:"id" db:"id"`
	TenantID        int64   `json:"tenant_id" db:"tenant_id"`
	Nombre          string  `json:"nombre" db:"nombre"`
	Codigo          *string `json:"codigo" db:"codigo"`
	Tipo            *string `json:"tipo" db:"tipo"`
	PermiteCompras  bool    `json:"permite_compras" db:"permite_compras"`
	Activo          bool    `json:"activo" db:"activo"`
}

type FarmaciaMovimiento struct {
	ID             int64     `json:"id" db:"id"`
	TenantID       int64     `json:"tenant_id" db:"tenant_id"`
	AlmacenID      *int64    `json:"almacen_id" db:"almacen_id"`
	MedicamentoID  int64     `json:"medicamento_id" db:"medicamento_id"`
	Tipo           string    `json:"tipo" db:"tipo"`
	Cantidad       float64   `json:"cantidad" db:"cantidad"`
	SaldoLote      *float64  `json:"saldo_lote" db:"saldo_lote"`
	MovimientoHash *string   `json:"movimiento_hash" db:"movimiento_hash"`
	OcurridoEn     time.Time `json:"ocurrido_en" db:"ocurrido_en"`
}

type PosTurno struct {
	ID               int64      `json:"id" db:"id"`
	TenantID         int64      `json:"tenant_id" db:"tenant_id"`
	Caja             string     `json:"caja" db:"caja"`
	Estado           string     `json:"estado" db:"estado"`
	FondoInicial     float64    `json:"fondo_inicial" db:"fondo_inicial"`
	EfectivoEsperado *float64   `json:"efectivo_esperado" db:"efectivo_esperado"`
	EfectivoContado  *float64   `json:"efectivo_contado" db:"efectivo_contado"`
	AbiertoEn        time.Time  `json:"abierto_en" db:"abierto_en"`
	CerradoEn        *time.Time `json:"cerrado_en" db:"cerrado_en"`
}

type PosVenta struct {
	ID        int64     `json:"id" db:"id"`
	TenantID  int64     `json:"tenant_id" db:"tenant_id"`
	Folio     *string   `json:"folio" db:"folio"`
	TurnoID   *int64    `json:"turno_id" db:"turno_id"`
	Subtotal  float64   `json:"subtotal" db:"subtotal"`
	IVA       float64   `json:"iva" db:"iva"`
	Total     float64   `json:"total" db:"total"`
	Metodo    *string   `json:"metodo" db:"metodo"`
	Estado    string    `json:"estado" db:"estado"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

type CompraProveedor struct {
	ID              int64   `json:"id" db:"id"`
	TenantID        int64   `json:"tenant_id" db:"tenant_id"`
	RazonSocial     string  `json:"razon_social" db:"razon_social"`
	NombreComercial *string `json:"nombre_comercial" db:"nombre_comercial"`
	RFC             *string `json:"rfc" db:"rfc"`
	Activo          bool    `json:"activo" db:"activo"`
}

type CompraOrden struct {
	ID           int64     `json:"id" db:"id"`
	TenantID     int64     `json:"tenant_id" db:"tenant_id"`
	Folio        *string   `json:"folio" db:"folio"`
	ProveedorID  int64     `json:"proveedor_id" db:"proveedor_id"`
	Estado       string    `json:"estado" db:"estado"`
	Subtotal     float64   `json:"subtotal" db:"subtotal"`
	IVA          float64   `json:"iva" db:"iva"`
	Total        float64   `json:"total" db:"total"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
}

type ArticuloGeneral struct {
	ID          int64   `json:"id" db:"id"`
	TenantID    int64   `json:"tenant_id" db:"tenant_id"`
	Clave       string  `json:"clave" db:"clave"`
	Nombre      string  `json:"nombre" db:"nombre"`
	Categoria   *string `json:"categoria" db:"categoria"`
	PrecioVenta float64 `json:"precio_venta" db:"precio_venta"`
	Activo      bool    `json:"activo" db:"activo"`
}

func ListMedicamentos(ctx context.Context, tenantID int64, q string, limit int) ([]MedicamentoRecord, error) {
	limit = clampLimit(limit, 50, 200)
	q = strings.TrimSpace(q)
	if q == "" {
		return SelectInTenant[MedicamentoRecord](ctx, tenantID,
			`select id, tenant_id, nombre_comercial, principio_activo, coalesce(stock_actual,0)::float8 as stock_actual, coalesce(precio_venta,0)::float8 as precio_venta, controlado::text as controlado, coalesce(activo,true) as activo
			 from salud.medicamentos where tenant_id = ? and deleted_at is null order by nombre_comercial asc limit ?`,
			tenantID, limit,
		)
	}
	like := "%" + q + "%"
	return SelectInTenant[MedicamentoRecord](ctx, tenantID,
		`select id, tenant_id, nombre_comercial, principio_activo, coalesce(stock_actual,0)::float8 as stock_actual, coalesce(precio_venta,0)::float8 as precio_venta, controlado::text as controlado, coalesce(activo,true) as activo
		 from salud.medicamentos where tenant_id = ? and deleted_at is null and (nombre_comercial ilike ? or coalesce(principio_activo,'') ilike ?)
		 order by nombre_comercial asc limit ?`,
		tenantID, like, like, limit,
	)
}

func ListFarmaciaAlmacenes(ctx context.Context, tenantID int64) ([]FarmaciaAlmacen, error) {
	return SelectInTenant[FarmaciaAlmacen](ctx, tenantID,
		`select id, tenant_id, nombre, codigo, tipo, coalesce(permite_compras,false) as permite_compras, coalesce(activo,true) as activo
		 from salud.farmacia_almacenes where tenant_id = ? order by nombre asc`,
		tenantID,
	)
}

func ListFarmaciaMovimientos(ctx context.Context, tenantID int64, limit int) ([]FarmaciaMovimiento, error) {
	limit = clampLimit(limit, 50, 200)
	return SelectInTenant[FarmaciaMovimiento](ctx, tenantID,
		`select id, tenant_id, almacen_id, medicamento_id, tipo, coalesce(cantidad,0)::float8 as cantidad, saldo_lote::float8 as saldo_lote, movimiento_hash, ocurrido_en
		 from salud.farmacia_movimientos where tenant_id = ? order by id desc limit ?`,
		tenantID, limit,
	)
}

func ListPosTurnos(ctx context.Context, tenantID int64, limit int) ([]PosTurno, error) {
	limit = clampLimit(limit, 30, 100)
	return SelectInTenant[PosTurno](ctx, tenantID,
		`select id, tenant_id, caja, estado, coalesce(fondo_inicial,0)::float8 as fondo_inicial, efectivo_esperado::float8 as efectivo_esperado, efectivo_contado::float8 as efectivo_contado, abierto_en, cerrado_en
		 from salud.pos_turnos where tenant_id = ? order by id desc limit ?`,
		tenantID, limit,
	)
}

func ListPosVentas(ctx context.Context, tenantID int64, limit int) ([]PosVenta, error) {
	limit = clampLimit(limit, 50, 200)
	return SelectInTenant[PosVenta](ctx, tenantID,
		`select id, tenant_id, folio, turno_id, coalesce(subtotal,0)::float8 as subtotal, coalesce(iva,0)::float8 as iva, coalesce(total,0)::float8 as total, metodo, estado, created_at
		 from salud.pos_ventas where tenant_id = ? order by id desc limit ?`,
		tenantID, limit,
	)
}

func ListComprasProveedores(ctx context.Context, tenantID int64) ([]CompraProveedor, error) {
	return SelectInTenant[CompraProveedor](ctx, tenantID,
		`select id, tenant_id, razon_social, nombre_comercial, rfc, coalesce(activo,true) as activo
		 from salud.compras_proveedores where tenant_id = ? order by razon_social asc`,
		tenantID,
	)
}

func ListComprasOrdenes(ctx context.Context, tenantID int64, limit int) ([]CompraOrden, error) {
	limit = clampLimit(limit, 50, 200)
	return SelectInTenant[CompraOrden](ctx, tenantID,
		`select id, tenant_id, folio, proveedor_id, estado, coalesce(subtotal,0)::float8 as subtotal, coalesce(iva,0)::float8 as iva, coalesce(total,0)::float8 as total, created_at
		 from salud.compras_ordenes where tenant_id = ? order by id desc limit ?`,
		tenantID, limit,
	)
}

func ListArticulosGenerales(ctx context.Context, tenantID int64, limit int) ([]ArticuloGeneral, error) {
	limit = clampLimit(limit, 50, 200)
	return SelectInTenant[ArticuloGeneral](ctx, tenantID,
		`select id, tenant_id, clave, nombre, categoria, coalesce(precio_venta,0)::float8 as precio_venta, coalesce(activo,true) as activo
		 from public.articulos_generales where tenant_id = ? order by nombre asc limit ?`,
		tenantID, limit,
	)
}
