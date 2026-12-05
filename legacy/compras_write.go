package legacy

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/db"
)

var ErrCompraAlreadyReceived = errors.New("la orden de compra ya fue recibida")

type CreateProveedorInput struct {
	RazonSocial     string `json:"razon_social"`
	NombreComercial string `json:"nombre_comercial,omitempty"`
	RFC             string `json:"rfc,omitempty"`
	Email           string `json:"email,omitempty"`
	Telefono        string `json:"telefono,omitempty"`
}

type CreateCompraOrdenInput struct {
	ProveedorID int64   `json:"proveedor_id"`
	AlmacenID   int64   `json:"almacen_id"`
	Subtotal    float64 `json:"subtotal"`
	IVA         float64 `json:"iva"`
	Total       float64 `json:"total"`
	Notas       string  `json:"notas,omitempty"`
}

func CreateComprasProveedor(ctx context.Context, tenantID int64, in CreateProveedorInput) (CompraProveedor, error) {
	var out CompraProveedor
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.SelectOne[CompraProveedor](txCtx,
			`insert into salud.compras_proveedores
			 (tenant_id, razon_social, nombre_comercial, rfc, email, telefono, activo, created_at, updated_at)
			 values (?, ?, ?, ?, ?, ?, true, now(), now())
			 returning id, tenant_id, razon_social, nombre_comercial, rfc, coalesce(activo,true) as activo`,
			tenantID, strings.TrimSpace(in.RazonSocial), nullableStr(in.NombreComercial),
			nullableStr(strings.ToUpper(in.RFC)), nullableStr(in.Email), nullableStr(in.Telefono),
		)
		return qerr
	})
	return out, err
}

func CreateCompraOrden(ctx context.Context, tenantID, userID int64, in CreateCompraOrdenInput) (CompraOrden, error) {
	now := time.Now().UTC()
	folio := fmt.Sprintf("OC-%s-%04d", now.Format("20060102"), now.UnixNano()%10000)
	emision := now.Format("2006-01-02")

	var out CompraOrden
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.SelectOne[CompraOrden](txCtx,
			`insert into salud.compras_ordenes
			 (tenant_id, folio, proveedor_id, almacen_id, creado_por, estado, fecha_emision, subtotal, iva, total, notas, created_at, updated_at)
			 values (?, ?, ?, ?, ?, 'borrador', ?::date, ?, ?, ?, ?, now(), now())
			 returning id, tenant_id, folio, proveedor_id, estado,
			           coalesce(subtotal,0)::float8 as subtotal, coalesce(iva,0)::float8 as iva, coalesce(total,0)::float8 as total, created_at`,
			tenantID, folio, in.ProveedorID, in.AlmacenID, userID, emision,
			roundCents(in.Subtotal), roundCents(in.IVA), roundCents(in.Total), nullableStr(in.Notas),
		)
		return qerr
	})
	return out, err
}

func ReceiveCompraOrden(ctx context.Context, tenantID, ordenID, userID int64) (CompraOrden, error) {
	var out CompraOrden
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		cur, err := db.SelectOne[CompraOrden](txCtx,
			`select id, tenant_id, folio, proveedor_id, estado,
			        coalesce(subtotal,0)::float8 as subtotal, coalesce(iva,0)::float8 as iva, coalesce(total,0)::float8 as total, created_at
			 from salud.compras_ordenes where tenant_id = ? and id = ? for update`,
			tenantID, ordenID,
		)
		if err != nil {
			return err
		}
		if cur.Estado == "recibida" {
			return ErrCompraAlreadyReceived
		}
		out, err = db.SelectOne[CompraOrden](txCtx,
			`update salud.compras_ordenes
			 set estado = 'recibida', autorizado_por = coalesce(autorizado_por, ?),
			     autorizada_en = coalesce(autorizada_en, now()), recibida_en = now(), updated_at = now()
			 where tenant_id = ? and id = ?
			 returning id, tenant_id, folio, proveedor_id, estado,
			           coalesce(subtotal,0)::float8 as subtotal, coalesce(iva,0)::float8 as iva, coalesce(total,0)::float8 as total, created_at`,
			userID, tenantID, ordenID,
		)
		return err
	})
	return out, err
}
