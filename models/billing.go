package models

import "time"

type FiscalProfile struct {
	ID               int64     `json:"id"`
	TenantID         int64     `json:"tenant_id"`
	RFC              string    `json:"rfc"`
	LegalName        string    `json:"legal_name"`
	TaxRegime        string    `json:"tax_regime"`
	PostalCode       string    `json:"postal_code"`
	CSDNoCertificado *string   `json:"csd_no_certificado"`
	CSDKeyEncrypted  *string   `json:"-"`
	CSDCerPEM        *string   `json:"-"`
	PACMode          string    `json:"pac_mode" db:",default"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

type CfdiInvoice struct {
	ID             int64      `json:"id"`
	TenantID       int64      `json:"tenant_id"`
	Serie          string     `json:"serie" db:",default"`
	Folio          int        `json:"folio"`
	ReceptorRFC    string     `json:"receptor_rfc"`
	ReceptorName   string     `json:"receptor_name"`
	ReceptorZip    string     `json:"receptor_zip"`
	ReceptorRegime string     `json:"receptor_regime"`
	UsoCFDI        string     `json:"uso_cfdi"`
	FormaPago      string     `json:"forma_pago" db:",default"`
	MetodoPago     string     `json:"metodo_pago" db:",default"`
	SubtotalCents  int64      `json:"subtotal_cents" db:",default"`
	TaxCents       int64      `json:"tax_cents" db:",default"`
	TotalCents     int64      `json:"total_cents" db:",default"`
	Status         string     `json:"status" db:",default"`
	UUIDSAT        *string    `json:"uuid_sat" db:"uuid_sat"`
	CadenaOriginal *string    `json:"cadena_original"`
	XMLContent     *string    `json:"-"`
	StampedAt      *time.Time `json:"stamped_at"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}
