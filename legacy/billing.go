package legacy

import (
	"context"
	"strings"
	"time"

	"go.laravel.com/db"
)

type FacturacionComprobante struct {
	ID              int64      `json:"id" db:"id"`
	TenantID        int64      `json:"tenant_id" db:"tenant_id"`
	PacienteID      *int64     `json:"paciente_id" db:"paciente_id"`
	UUIDSAT         *string    `json:"uuid_sat" db:"uuid_sat"`
	Status          string     `json:"status" db:"status"`
	DocumentType    *string    `json:"document_type" db:"document_type"`
	Serie           *string    `json:"serie" db:"serie"`
	Folio           *string    `json:"folio" db:"folio"`
	ReceiverRFC     *string    `json:"receiver_rfc" db:"receiver_rfc"`
	ReceiverName    *string    `json:"receiver_name" db:"receiver_name"`
	UseCFDI         *string    `json:"use_cfdi" db:"use_cfdi"`
	Amount          float64    `json:"amount" db:"amount"`
	Provider        *string    `json:"provider" db:"provider"`
	TipoComplemento *string    `json:"tipo_complemento" db:"tipo_complemento"`
	StampedAt       *time.Time `json:"stamped_at" db:"stamped_at"`
	CancelledAt     *time.Time `json:"cancelled_at" db:"cancelled_at"`
	CreatedAt       time.Time  `json:"created_at" db:"created_at"`
}

// FacturacionCSDSafe strictly omits llave_privada_pem and password_cifrado.
type FacturacionCSDSafe struct {
	ID                int64      `json:"id" db:"id"`
	TenantID          int64      `json:"tenant_id" db:"tenant_id"`
	RFC               string     `json:"rfc" db:"rfc"`
	RazonSocial       string     `json:"razon_social" db:"razon_social"`
	RegimenFiscal     string     `json:"regimen_fiscal" db:"regimen_fiscal"`
	CodigoPostal      string     `json:"codigo_postal" db:"codigo_postal"`
	NumeroCertificado *string    `json:"numero_certificado" db:"numero_certificado"`
	ValidoDesde       *time.Time `json:"valido_desde" db:"valido_desde"`
	ValidoHasta       *time.Time `json:"valido_hasta" db:"valido_hasta"`
	Activo            bool       `json:"activo" db:"activo"`
}

func ListFacturacionComprobantes(ctx context.Context, tenantID int64, limit int) ([]FacturacionComprobante, error) {
	limit = clampLimit(limit, 50, 200)
	return SelectInTenant[FacturacionComprobante](ctx, tenantID,
		`select id, tenant_id, paciente_id, uuid_sat, status, document_type, serie, folio,
		        receiver_rfc, receiver_name, use_cfdi, coalesce(amount,0)::float8 as amount,
		        provider, tipo_complemento, stamped_at, cancelled_at, created_at
		 from public.facturacion_comprobantes where tenant_id = ? order by id desc limit ?`,
		tenantID, limit,
	)
}

func ListFacturacionCSDSafe(ctx context.Context, tenantID int64) ([]FacturacionCSDSafe, error) {
	return SelectInTenant[FacturacionCSDSafe](ctx, tenantID,
		`select id, tenant_id, rfc, razon_social, regimen_fiscal, codigo_postal,
		        numero_certificado, valido_desde, valido_hasta, coalesce(activo,false) as activo
		 from public.facturacion_csd where tenant_id = ? order by id desc`,
		tenantID,
	)
}

type FacturacionComprobanteXML struct {
	ID          int64   `json:"id" db:"id"`
	Serie       *string `json:"serie" db:"serie"`
	Folio       *string `json:"folio" db:"folio"`
	UUIDSAT     *string `json:"uuid_sat" db:"uuid_sat"`
	Status      string  `json:"status" db:"status"`
	XMLTimbrado *string `json:"xml_timbrado" db:"xml_timbrado"`
}

func GetFacturacionComprobanteXML(ctx context.Context, tenantID, id int64) (FacturacionComprobanteXML, error) {
	var out FacturacionComprobanteXML
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.SelectOne[FacturacionComprobanteXML](txCtx,
			`select id, serie, folio, uuid_sat, status, xml_timbrado
			 from public.facturacion_comprobantes where tenant_id = ? and id = ?`,
			tenantID, id,
		)
		return qerr
	})
	return out, err
}

// FacturacionCSDSecrets is strictly server-side; never serialize to HTTP or Inertia responses.
type FacturacionCSDSecrets struct {
	ID                int64      `json:"-" db:"id"`
	TenantID          int64      `json:"-" db:"tenant_id"`
	RFC               string     `json:"-" db:"rfc"`
	RazonSocial       string     `json:"-" db:"razon_social"`
	RegimenFiscal     string     `json:"-" db:"regimen_fiscal"`
	CodigoPostal      string     `json:"-" db:"codigo_postal"`
	NumeroCertificado string     `json:"-" db:"numero_certificado"`
	CertificadoPEM    string     `json:"-" db:"certificado_pem"`
	LlavePrivadaEnc   string     `json:"-" db:"llave_privada_pem"`
	PasswordCifrado   string     `json:"-" db:"password_cifrado"`
	ValidoDesde       *time.Time `json:"-" db:"valido_desde"`
	ValidoHasta       *time.Time `json:"-" db:"valido_hasta"`
}

func GetActiveFacturacionCSDSecrets(ctx context.Context, tenantID int64) (FacturacionCSDSecrets, error) {
	var out FacturacionCSDSecrets
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.SelectOne[FacturacionCSDSecrets](txCtx,
			`select id, tenant_id, rfc, razon_social, regimen_fiscal, codigo_postal,
			        coalesce(numero_certificado,'') as numero_certificado,
			        coalesce(certificado_pem,'') as certificado_pem,
			        coalesce(llave_privada_pem,'') as llave_privada_pem,
			        coalesce(password_cifrado,'') as password_cifrado,
			        valido_desde, valido_hasta
			 from public.facturacion_csd where tenant_id = ? order by id desc limit 1`,
			tenantID,
		)
		return qerr
	})
	return out, err
}

type FacturacionComprobantePrint struct {
	ID                   int64      `db:"id"`
	Serie                *string    `db:"serie"`
	Folio                *string    `db:"folio"`
	UUIDSAT              *string    `db:"uuid_sat"`
	Status               string     `db:"status"`
	DocumentType         *string    `db:"document_type"`
	ReceiverRFC          *string    `db:"receiver_rfc"`
	ReceiverName         *string    `db:"receiver_name"`
	ReceiverPostalCode   *string    `db:"receiver_postal_code"`
	ReceiverFiscalRegime *string    `db:"receiver_fiscal_regime"`
	UseCFDI              *string    `db:"use_cfdi"`
	Amount               float64    `db:"amount"`
	CadenaOriginal       *string    `db:"cadena_original"`
	SelloEmisor          *string    `db:"sello_emisor"`
	XMLTimbrado          *string    `db:"xml_timbrado"`
	Provider             *string    `db:"provider"`
	StampedAt            *time.Time `db:"stamped_at"`
	CreatedAt            time.Time  `db:"created_at"`
}

func GetFacturacionComprobantePrint(ctx context.Context, tenantID, id int64) (FacturacionComprobantePrint, error) {
	var out FacturacionComprobantePrint
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.SelectOne[FacturacionComprobantePrint](txCtx,
			`select id, serie, folio, uuid_sat, status, document_type,
			        receiver_rfc, receiver_name, receiver_postal_code, receiver_fiscal_regime,
			        use_cfdi, coalesce(amount,0)::float8 as amount,
			        cadena_original, sello_emisor, xml_timbrado, provider, stamped_at, created_at
			 from public.facturacion_comprobantes where tenant_id = ? and id = ?`,
			tenantID, id,
		)
		return qerr
	})
	return out, err
}

func CancelFacturacionComprobante(ctx context.Context, tenantID, id int64) (FacturacionComprobante, error) {
	var out FacturacionComprobante
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.SelectOne[FacturacionComprobante](txCtx,
			`update public.facturacion_comprobantes
			 set status = 'cancelled', cancelled_at = now(), updated_at = now()
			 where tenant_id = ? and id = ?
			 returning id, tenant_id, paciente_id, uuid_sat, status, document_type, serie, folio,
			           receiver_rfc, receiver_name, use_cfdi, coalesce(amount,0)::float8 as amount,
			           provider, tipo_complemento, stamped_at, cancelled_at, created_at`,
			tenantID, id,
		)
		return qerr
	})
	return out, err
}

type FacturacionProductoItem struct {
	ID     int64   `json:"id" db:"id"`
	Origen string  `json:"origen" db:"origen"`
	Clave  string  `json:"clave" db:"clave"`
	Nombre string  `json:"nombre" db:"nombre"`
	Precio float64 `json:"precio" db:"precio"`
}

func SearchFacturacionProductos(ctx context.Context, tenantID int64, q string, limit int) ([]FacturacionProductoItem, error) {
	limit = clampLimit(limit, 25, 100)
	like := "%" + strings.TrimSpace(q) + "%"
	return SelectInTenant[FacturacionProductoItem](ctx, tenantID,
		`select id, 'articulo' as origen, clave, nombre, coalesce(precio_venta,0)::float8 as precio
		 from public.articulos_generales
		 where tenant_id = ? and (clave ilike ? or nombre ilike ?)
		 union all
		 select id, 'medicamento' as origen, coalesce(principio_activo, 'MED') as clave, nombre_comercial as nombre, coalesce(precio_venta,0)::float8 as precio
		 from salud.medicamentos
		 where tenant_id = ? and deleted_at is null and (nombre_comercial ilike ? or coalesce(principio_activo,'') ilike ?)
		 order by nombre asc limit ?`,
		tenantID, like, like, tenantID, like, like, limit,
	)
}
