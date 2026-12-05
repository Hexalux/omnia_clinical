package legacy

import (
	"context"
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
	return db.Select[FacturacionComprobante](Conn(ctx),
		`select id, tenant_id, paciente_id, uuid_sat, status, document_type, serie, folio,
		        receiver_rfc, receiver_name, use_cfdi, coalesce(amount,0)::float8 as amount,
		        provider, tipo_complemento, stamped_at, cancelled_at, created_at
		 from public.facturacion_comprobantes where tenant_id = ? order by id desc limit ?`,
		tenantID, limit,
	)
}

func ListFacturacionCSDSafe(ctx context.Context, tenantID int64) ([]FacturacionCSDSafe, error) {
	return db.Select[FacturacionCSDSafe](Conn(ctx),
		`select id, tenant_id, rfc, razon_social, regimen_fiscal, codigo_postal,
		        numero_certificado, valido_desde, valido_hasta, coalesce(activo,false) as activo
		 from public.facturacion_csd where tenant_id = ? order by id desc`,
		tenantID,
	)
}
