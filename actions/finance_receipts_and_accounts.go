package actions

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"math"
	"strings"
	"time"

	"go.laravel.com/db"

	"app/legacy"
	"app/security"
)

type BillingCustomer struct {
	ID            int64     `json:"id" db:"id"`
	TenantID      int64     `json:"tenant_id" db:"tenant_id"`
	PacienteID    *int64    `json:"paciente_id" db:"paciente_id"`
	RazonSocial   string    `json:"razon_social" db:"razon_social"`
	RFC           string    `json:"rfc" db:"rfc"`
	RegimenFiscal *string   `json:"regimen_fiscal" db:"regimen_fiscal"`
	CodigoPostal  *string   `json:"codigo_postal" db:"codigo_postal"`
	UsoCFDI       string    `json:"uso_cfdi" db:"uso_cfdi"`
	Email         *string   `json:"email" db:"email"`
	Telefono      *string   `json:"telefono" db:"telefono"`
	CreatedAt     time.Time `json:"created_at" db:"created_at"`
}

type TenantSocialProfile struct {
	TenantID   int64   `json:"tenant_id" db:"tenant_id"`
	Facebook   *string `json:"facebook" db:"facebook"`
	Instagram  *string `json:"instagram" db:"instagram"`
	TikTok     *string `json:"tiktok" db:"tiktok"`
	WhatsApp   *string `json:"whatsapp" db:"whatsapp"`
	Website    *string `json:"website" db:"website"`
	MensajePie string  `json:"mensaje_pie" db:"mensaje_pie"`
}

type SalesReceiptLine struct {
	Cantidad       float64 `json:"cantidad"`
	Tipo           string  `json:"tipo"` // producto | tratamiento | servicio
	Descripcion    string  `json:"descripcion"`
	PrecioUnitario float64 `json:"precio_unitario"`
	ImporteLinea   float64 `json:"importe_linea"`
}

type SalesReceipt struct {
	ID                int64     `json:"id" db:"id"`
	TenantID          int64     `json:"tenant_id" db:"tenant_id"`
	SucursalID        *int64    `json:"sucursal_id" db:"sucursal_id"`
	PacienteID        *int64    `json:"paciente_id" db:"paciente_id"`
	BillingCustomerID *int64    `json:"billing_customer_id" db:"billing_customer_id"`
	Folio             string    `json:"folio" db:"folio"`
	ClinicaNombre     string    `json:"clinica_nombre" db:"clinica_nombre"`
	SucursalDireccion *string   `json:"sucursal_direccion" db:"sucursal_direccion"`
	SucursalTelefono  *string   `json:"sucursal_telefono" db:"sucursal_telefono"`
	ClienteNombre     string    `json:"cliente_nombre" db:"cliente_nombre"`
	RequiereFactura   bool      `json:"requiere_factura" db:"requiere_factura"`
	MetodoPago        string    `json:"metodo_pago" db:"metodo_pago"`
	Estado            string    `json:"estado" db:"estado"`
	Subtotal          float64   `json:"subtotal" db:"subtotal"`
	IVA               float64   `json:"iva" db:"iva"`
	Total             float64   `json:"total" db:"total"`
	ItemsJSON         string    `json:"items_json" db:"items_json"`
	RedesSocialesJSON *string   `json:"redes_sociales_json" db:"redes_sociales_json"`
	Notas             *string   `json:"notas" db:"notas"`
	CreatedAt         time.Time `json:"created_at" db:"created_at"`
}

type CreateSalesReceiptInput struct {
	TenantID          int64
	SucursalID        *int64
	PacienteID        *int64
	CreatedByUserID   *int64
	ClinicaNombre     string
	SucursalDireccion string
	SucursalTelefono  string
	ClienteNombre     string
	MetodoPago        string
	AplicarIVA        bool
	RequiereFactura   bool
	// Optional fiscal customer (only created/linked when RequiereFactura is true)
	FacturaRazonSocial string
	FacturaRFC         string
	FacturaRegimen     string
	FacturaCP          string
	FacturaUsoCFDI     string
	FacturaEmail       string
	FacturaTelefono    string
	Items              []SalesReceiptLine
	Notas              string
}

type UnifiedTimelineEntry struct {
	Fuente   string    `json:"fuente"` // nota_venta | cobro | cotizacion | hospital_cargo | hospital_pago
	Folio    string    `json:"folio"`
	Concepto string    `json:"concepto"`
	Monto    float64   `json:"monto"`
	Estado   string    `json:"estado"`
	Metodo   string    `json:"metodo"`
	Fecha    time.Time `json:"fecha"`
	PrintURL string    `json:"print_url,omitempty"`
	CuentaID *int64    `json:"cuenta_id,omitempty"`
	Admision *int64    `json:"admision_id,omitempty"`
}

type PatientUnifiedFinancialAccount struct {
	PacienteID             int64                         `json:"paciente_id"`
	PacienteNombre         string                        `json:"paciente_nombre"`
	TotalPagadoAmbulatorio float64                       `json:"total_pagado_ambulatorio"`
	SaldoHospitalAbierto   float64                       `json:"saldo_hospital_abierto"`
	TotalHospitalPagado    float64                       `json:"total_hospital_pagado"`
	HospitalAccounts       []legacy.CuentaPacienteRecord `json:"hospital_accounts"`
	Receipts               []SalesReceipt                `json:"receipts"`
	Timeline               []UnifiedTimelineEntry        `json:"timeline"`
}

func generateReceiptFolio() string {
	var b [4]byte
	_, _ = rand.Read(b[:])
	return fmt.Sprintf("NV-%s-%s", time.Now().UTC().Format("20060102"), strings.ToUpper(hex.EncodeToString(b[:])))
}

func GetTenantSocialProfile(ctx context.Context, tenantID int64) TenantSocialProfile {
	rec, err := db.SelectOne[TenantSocialProfile](ctx,
		`select tenant_id, facebook, instagram, tiktok, whatsapp, website, mensaje_pie
		 from public.tenant_social_profiles where tenant_id = ? limit 1`,
		tenantID,
	)
	if err != nil {
		return TenantSocialProfile{TenantID: tenantID, MensajePie: "¡Gracias por su compra!"}
	}
	return rec
}

func SaveTenantSocialProfile(ctx context.Context, in TenantSocialProfile) (TenantSocialProfile, error) {
	if in.TenantID <= 0 {
		return TenantSocialProfile{}, errors.New("tenant_id obligatorio")
	}
	pie := strings.TrimSpace(in.MensajePie)
	if pie == "" {
		pie = "¡Gracias por su compra!"
	}
	deref := func(p *string) string {
		if p == nil {
			return ""
		}
		return strings.TrimSpace(*p)
	}
	now := time.Now().UTC()
	return db.SelectOne[TenantSocialProfile](ctx,
		`insert into public.tenant_social_profiles
		 (tenant_id, facebook, instagram, tiktok, whatsapp, website, mensaje_pie, created_at, updated_at)
		 values (?, ?, ?, ?, ?, ?, ?, ?, ?)
		 on conflict (tenant_id) do update set
		   facebook = excluded.facebook,
		   instagram = excluded.instagram,
		   tiktok = excluded.tiktok,
		   whatsapp = excluded.whatsapp,
		   website = excluded.website,
		   mensaje_pie = excluded.mensaje_pie,
		   updated_at = excluded.updated_at
		 returning tenant_id, facebook, instagram, tiktok, whatsapp, website, mensaje_pie`,
		in.TenantID, nullIfEmpty(deref(in.Facebook)), nullIfEmpty(deref(in.Instagram)),
		nullIfEmpty(deref(in.TikTok)), nullIfEmpty(deref(in.WhatsApp)), nullIfEmpty(deref(in.Website)),
		pie, now, now,
	)
}

func CreateSalesReceipt(ctx context.Context, in CreateSalesReceiptInput) (SalesReceipt, error) {
	if in.TenantID <= 0 {
		return SalesReceipt{}, errors.New("tenant_id obligatorio")
	}
	cleanItems := make([]SalesReceiptLine, 0, len(in.Items))
	subtotal := 0.0
	for idx, it := range in.Items {
		desc := strings.TrimSpace(it.Descripcion)
		if desc == "" && it.PrecioUnitario == 0 {
			// Renglón vacío que el formulario deja al final: se ignora.
			continue
		}
		if desc == "" || it.Cantidad <= 0 || it.PrecioUnitario < 0 ||
			math.IsNaN(it.Cantidad) || math.IsInf(it.Cantidad, 0) ||
			math.IsNaN(it.PrecioUnitario) || math.IsInf(it.PrecioUnitario, 0) {
			return SalesReceipt{}, fmt.Errorf("el concepto %d no es válido: necesita descripción, cantidad mayor a cero y precio no negativo", idx+1)
		}
		tipo := strings.ToLower(strings.TrimSpace(it.Tipo))
		if tipo != "producto" && tipo != "tratamiento" && tipo != "servicio" {
			tipo = "servicio"
		}
		lineTotal := math.Round(it.Cantidad*it.PrecioUnitario*100) / 100
		cleanItems = append(cleanItems, SalesReceiptLine{
			Cantidad:       it.Cantidad,
			Tipo:           tipo,
			Descripcion:    desc,
			PrecioUnitario: math.Round(it.PrecioUnitario*100) / 100,
			ImporteLinea:   lineTotal,
		})
		subtotal += lineTotal
	}
	if len(cleanItems) == 0 {
		return SalesReceipt{}, errors.New("agrega al menos un producto, tratamiento o servicio con cantidad y precio válidos")
	}
	subtotal = math.Round(subtotal*100) / 100
	iva := 0.0
	if in.AplicarIVA {
		iva = math.Round(subtotal*0.16*100) / 100
	}
	total := math.Round((subtotal+iva)*100) / 100

	clienteNombre := strings.TrimSpace(in.ClienteNombre)
	var factRFC, factRazon, factUso string
	if in.RequiereFactura {
		factRFC = strings.ToUpper(strings.TrimSpace(in.FacturaRFC))
		factRazon = strings.TrimSpace(in.FacturaRazonSocial)
		if factRFC == "" || factRazon == "" {
			return SalesReceipt{}, errors.New("para emitir factura debes capturar Razón Social y RFC del cliente")
		}
		factUso = strings.ToUpper(strings.TrimSpace(in.FacturaUsoCFDI))
		if factUso == "" {
			factUso = "G03"
		}
		if clienteNombre == "" {
			clienteNombre = factRazon
		}
	}
	if clienteNombre == "" {
		clienteNombre = "Público en General"
	}

	metodo := strings.ToLower(strings.TrimSpace(in.MetodoPago))
	if metodo != "efectivo" && metodo != "tarjeta" && metodo != "transferencia" && metodo != "mixto" {
		metodo = "efectivo"
	}
	clinica := strings.TrimSpace(in.ClinicaNombre)
	if clinica == "" {
		clinica = "Omnia Clinical"
	}

	itemsRaw, _ := json.Marshal(cleanItems)
	socials := GetTenantSocialProfile(ctx, in.TenantID)
	socialsRaw, _ := json.Marshal(socials)
	folio := generateReceiptFolio()
	now := time.Now().UTC()

	var rec SalesReceipt
	err := db.Transaction(ctx, func(txCtx context.Context) error {
		var customerID *int64
		if in.RequiereFactura {
			cust, err := db.SelectOne[BillingCustomer](txCtx,
				`insert into public.billing_customers
				 (tenant_id, paciente_id, razon_social, rfc, regimen_fiscal, codigo_postal, uso_cfdi, email, telefono, created_at, updated_at)
				 values (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
				 returning id, tenant_id, paciente_id, razon_social, rfc, regimen_fiscal, codigo_postal, uso_cfdi, email, telefono, created_at`,
				in.TenantID, in.PacienteID, factRazon, factRFC, nullIfEmpty(in.FacturaRegimen), nullIfEmpty(in.FacturaCP),
				factUso, nullIfEmpty(in.FacturaEmail), nullIfEmpty(in.FacturaTelefono), now, now,
			)
			if err != nil {
				return err
			}
			customerID = &cust.ID
		}

		var err error
		rec, err = db.SelectOne[SalesReceipt](txCtx,
			`insert into public.sales_receipts
			 (tenant_id, sucursal_id, paciente_id, billing_customer_id, created_by_user_id, folio,
			  clinica_nombre, sucursal_direccion, sucursal_telefono, cliente_nombre, requiere_factura,
			  metodo_pago, estado, subtotal, iva, total, items_json, redes_sociales_json, notas, created_at, updated_at)
			 values (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'pagada', ?, ?, ?, ?, ?, ?, ?, ?)
			 returning id, tenant_id, sucursal_id, paciente_id, billing_customer_id, folio,
			           clinica_nombre, sucursal_direccion, sucursal_telefono, cliente_nombre, requiere_factura,
			           metodo_pago, estado, subtotal::float8 as subtotal, iva::float8 as iva, total::float8 as total,
			           items_json, redes_sociales_json, notas, created_at`,
			in.TenantID, in.SucursalID, in.PacienteID, customerID, in.CreatedByUserID, folio,
			clinica, nullIfEmpty(in.SucursalDireccion), nullIfEmpty(in.SucursalTelefono), clienteNombre, in.RequiereFactura,
			metodo, subtotal, iva, total, string(itemsRaw), string(socialsRaw), nullIfEmpty(in.Notas), now, now,
		)
		return err
	})
	if err != nil {
		return SalesReceipt{}, err
	}
	_ = security.RecordAudit(ctx, "finance.sales_receipt_created", "public.sales_receipts", rec.ID, map[string]any{
		"folio":            rec.Folio,
		"total":            rec.Total,
		"requiere_factura": rec.RequiereFactura,
		"paciente_id":      rec.PacienteID,
	})
	return rec, nil
}

func ListSalesReceipts(ctx context.Context, tenantID int64, pacienteID int64, limit int) ([]SalesReceipt, error) {
	if limit <= 0 || limit > 100 {
		limit = 40
	}
	return db.Select[SalesReceipt](ctx,
		`select id, tenant_id, sucursal_id, paciente_id, billing_customer_id, folio,
		        clinica_nombre, sucursal_direccion, sucursal_telefono, cliente_nombre, requiere_factura,
		        metodo_pago, estado, subtotal::float8 as subtotal, iva::float8 as iva, total::float8 as total,
		        items_json, redes_sociales_json, notas, created_at
		 from public.sales_receipts
		 where tenant_id = ?
		   and (? <= 0 or paciente_id = ?)
		 order by created_at desc
		 limit ?`,
		tenantID, pacienteID, pacienteID, limit,
	)
}

func FindSalesReceiptForTenant(ctx context.Context, tenantID, id int64) (SalesReceipt, error) {
	return db.SelectOne[SalesReceipt](ctx,
		`select id, tenant_id, sucursal_id, paciente_id, billing_customer_id, folio,
		        clinica_nombre, sucursal_direccion, sucursal_telefono, cliente_nombre, requiere_factura,
		        metodo_pago, estado, subtotal::float8 as subtotal, iva::float8 as iva, total::float8 as total,
		        items_json, redes_sociales_json, notas, created_at
		 from public.sales_receipts
		 where tenant_id = ? and id = ?
		 limit 1`,
		tenantID, id,
	)
}

// GetPatientUnifiedFinancialAccount (Option A): combines outpatient receipts/POS/cobros/cotizaciones
// with Hospital Accounts (cuentas_paciente) into one unified timeline in Finance while keeping each
// hospital admission's open balance clearly separable for discharge checkout and invoicing.
func GetPatientUnifiedFinancialAccount(ctx context.Context, tenantID, pacienteID int64, pacienteNombre string) PatientUnifiedFinancialAccount {
	out := PatientUnifiedFinancialAccount{
		PacienteID:       pacienteID,
		PacienteNombre:   pacienteNombre,
		HospitalAccounts: []legacy.CuentaPacienteRecord{},
		Receipts:         []SalesReceipt{},
		Timeline:         []UnifiedTimelineEntry{},
	}
	if tenantID <= 0 || pacienteID <= 0 {
		return out
	}

	if receipts, err := ListSalesReceipts(ctx, tenantID, pacienteID, 50); err == nil {
		out.Receipts = receipts
		for _, r := range receipts {
			out.Timeline = append(out.Timeline, UnifiedTimelineEntry{
				Fuente:   "nota_venta",
				Folio:    r.Folio,
				Concepto: fmt.Sprintf("Nota de venta (%s)", r.ClienteNombre),
				Monto:    r.Total,
				Estado:   r.Estado,
				Metodo:   r.MetodoPago,
				Fecha:    r.CreatedAt,
				PrintURL: fmt.Sprintf("/finanzas/notas-venta/%d/imprimir", r.ID),
			})
		}
	}

	if tableExists(ctx, "salud.cobros") {
		type cobroRow struct {
			ID          int64     `db:"id"`
			Concepto    string    `db:"concepto"`
			Descripcion *string   `db:"descripcion"`
			Monto       float64   `db:"monto"`
			Metodo      string    `db:"metodo"`
			Estado      string    `db:"estado"`
			CreatedAt   time.Time `db:"created_at"`
		}
		if rows, err := legacy.SelectInTenant[cobroRow](ctx, tenantID,
			`select id, concepto, descripcion, coalesce(monto,0)::float8 as monto, coalesce(metodo,'') as metodo,
			        coalesce(estado,'pagado') as estado, coalesce(cobrado_en, created_at, now()) as created_at
			 from salud.cobros
			 where tenant_id = ? and paciente_id = ?
			 order by id desc limit 40`,
			tenantID, pacienteID,
		); err == nil {
			for _, c := range rows {
				desc := c.Concepto
				if c.Descripcion != nil && *c.Descripcion != "" {
					desc = *c.Descripcion
				}
				out.Timeline = append(out.Timeline, UnifiedTimelineEntry{
					Fuente:   "cobro",
					Folio:    fmt.Sprintf("COB-%d", c.ID),
					Concepto: desc,
					Monto:    c.Monto,
					Estado:   c.Estado,
					Metodo:   c.Metodo,
					Fecha:    c.CreatedAt,
				})
			}
		}
	}

	if tableExists(ctx, "public.cuentas_paciente") {
		if accs, err := legacy.SelectInTenant[legacy.CuentaPacienteRecord](ctx, tenantID,
			`select id, tenant_id, paciente_id, admision_id, coalesce(saldo,0)::float8 as saldo, estado, categoria,
			        factura_uuid, factura_folio, coalesce(created_at, now()) as created_at
			 from public.cuentas_paciente
			 where tenant_id = ? and paciente_id = ?
			 order by id desc limit 20`,
			tenantID, pacienteID,
		); err == nil {
			out.HospitalAccounts = accs
			for _, acc := range accs {
				accID := acc.ID
				if _, movs, pagos, derr := legacy.GetCuentaDetail(ctx, tenantID, acc.ID); derr == nil {
					for _, m := range movs {
						if strings.EqualFold(m.Tipo, "abono") {
							// Los abonos ya aparecen como pagos (cuenta_pagos); no se muestran como cargo.
							continue
						}
						out.Timeline = append(out.Timeline, UnifiedTimelineEntry{
							Fuente:   "hospital_cargo",
							Folio:    fmt.Sprintf("HOSP-C%d", acc.ID),
							Concepto: fmt.Sprintf("[%s] %s", m.Rubro, m.Concepto),
							Monto:    m.Importe,
							Estado:   acc.Estado,
							Metodo:   "cargo_cuenta",
							Fecha:    m.CreatedAt,
							PrintURL: fmt.Sprintf("/hospital/cuentas/%d/imprimir", acc.ID),
							CuentaID: &accID,
							Admision: acc.AdmisionID,
						})
					}
					for _, p := range pagos {
						out.Timeline = append(out.Timeline, UnifiedTimelineEntry{
							Fuente:   "hospital_pago",
							Folio:    fmt.Sprintf("HOSP-P%d", p.ID),
							Concepto: fmt.Sprintf("Abono a Cuenta Hospitalaria #%d", acc.ID),
							Monto:    p.Importe,
							Estado:   "pagado",
							Metodo:   p.Metodo,
							Fecha:    p.CreatedAt,
							PrintURL: fmt.Sprintf("/hospital/cuentas/%d/imprimir", acc.ID),
							CuentaID: &accID,
							Admision: acc.AdmisionID,
						})
					}
				}
			}
		}
	}

	// Los totales se calculan sobre todo el historial del paciente, no solo sobre lo que se muestra.
	type sumRow struct {
		Total float64 `db:"total"`
	}
	if rows, err := db.Select[sumRow](ctx,
		`select coalesce(sum(total), 0)::float8 as total from public.sales_receipts
		 where tenant_id = ? and paciente_id = ? and estado = 'pagada'`,
		tenantID, pacienteID,
	); err == nil && len(rows) == 1 {
		out.TotalPagadoAmbulatorio += rows[0].Total
	}
	if tableExists(ctx, "salud.cobros") {
		if rows, err := legacy.SelectInTenant[sumRow](ctx, tenantID,
			`select coalesce(sum(monto), 0)::float8 as total from salud.cobros
			 where tenant_id = ? and paciente_id = ? and coalesce(estado, 'pagado') = 'pagado'`,
			tenantID, pacienteID,
		); err == nil && len(rows) == 1 {
			out.TotalPagadoAmbulatorio += rows[0].Total
		}
	}
	if tableExists(ctx, "public.cuentas_paciente") {
		if rows, err := legacy.SelectInTenant[sumRow](ctx, tenantID,
			`select coalesce(sum(saldo), 0)::float8 as total from public.cuentas_paciente
			 where tenant_id = ? and paciente_id = ? and estado = 'abierta'`,
			tenantID, pacienteID,
		); err == nil && len(rows) == 1 {
			out.SaldoHospitalAbierto = rows[0].Total
		}
		if rows, err := legacy.SelectInTenant[sumRow](ctx, tenantID,
			`select coalesce(sum(p.importe), 0)::float8 as total
			 from public.cuenta_pagos p
			 join public.cuentas_paciente c on c.id = p.cuenta_id and c.tenant_id = p.tenant_id
			 where p.tenant_id = ? and c.paciente_id = ?`,
			tenantID, pacienteID,
		); err == nil && len(rows) == 1 {
			out.TotalHospitalPagado = rows[0].Total
		}
	}

	out.TotalPagadoAmbulatorio = math.Round(out.TotalPagadoAmbulatorio*100) / 100
	out.SaldoHospitalAbierto = math.Round(out.SaldoHospitalAbierto*100) / 100
	out.TotalHospitalPagado = math.Round(out.TotalHospitalPagado*100) / 100
	return out
}

var salesReceiptPrintTmpl = template.Must(template.New("sales-receipt").Parse(`<!doctype html>
<html lang="es">
<head>
<meta charset="utf-8" />
<title>Nota de Venta {{.Rec.Folio}}</title>
<style>
  body { font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif; color: #0f172a; margin: 24px auto; max-width: 540px; font-size: 13px; line-height: 1.5; }
  .card { border: 1px solid #cbd5e1; border-radius: 12px; padding: 20px; background: #fff; }
  .head { text-align: center; border-bottom: 2px solid #0f172a; padding-bottom: 12px; margin-bottom: 14px; }
  .clinic { font-size: 18px; font-weight: 800; }
  .meta { font-size: 11px; color: #475569; }
  .folio { margin-top: 6px; display: inline-block; font-family: monospace; font-size: 13px; font-weight: 700; background: #f1f5f9; padding: 3px 10px; border-radius: 6px; }
  .client { font-size: 12px; background: #f8fafc; border: 1px solid #e2e8f0; border-radius: 8px; padding: 8px 10px; margin-bottom: 12px; }
  table { width: 100%; border-collapse: collapse; margin: 10px 0; font-size: 12px; }
  th { text-align: left; border-bottom: 1px solid #94a3b8; padding: 6px 4px; font-size: 11px; text-transform: uppercase; color: #334155; }
  td { border-bottom: 1px solid #e2e8f0; padding: 6px 4px; vertical-align: top; }
  .num { text-align: right; white-space: nowrap; }
  .totals { margin-top: 12px; border-top: 2px solid #0f172a; padding-top: 10px; }
  .tot-row { display: flex; justify-content: space-between; font-size: 13px; margin-bottom: 3px; }
  .tot-final { font-size: 16px; font-weight: 800; }
  .footer { margin-top: 18px; text-align: center; border-top: 1px dashed #cbd5e1; padding-top: 12px; }
  .thanks { font-size: 14px; font-weight: 700; color: #0f172a; }
  .socials { margin-top: 6px; font-size: 11px; color: #334155; }
  @media print { body { margin: 0; } .no-print { display: none; } .card { border: none; } }
</style>
</head>
<body>
  <div class="no-print" style="text-align:right;margin-bottom:10px;">
    <button onclick="window.print()" style="padding:6px 14px;background:#0f172a;color:#fff;border:none;border-radius:6px;cursor:pointer;font-weight:600;">Imprimir Nota</button>
  </div>
  <div class="card">
    <div class="head">
      <div class="clinic">{{.Rec.ClinicaNombre}}</div>
      {{if .Direccion}}<div class="meta">{{.Direccion}}</div>{{end}}
      {{if .Telefono}}<div class="meta">Tel: {{.Telefono}}</div>{{end}}
      <div class="folio">FOLIO: {{.Rec.Folio}}</div>
      <div class="meta" style="margin-top:4px;">Fecha: {{.Fecha}} · Pago: {{.Rec.MetodoPago}}</div>
    </div>

    <div class="client">
      <div><strong>Cliente / Paciente:</strong> {{.Rec.ClienteNombre}}</div>
      {{if .Rec.RequiereFactura}}<div class="meta">Factura solicitada · Datos fiscales registrados para timbrado CFDI 4.0</div>{{end}}
    </div>

    <table>
      <thead>
        <tr>
          <th>Cant.</th>
          <th>Producto / Tratamiento / Servicio</th>
          <th class="num">P. Unit.</th>
          <th class="num">Total línea</th>
        </tr>
      </thead>
      <tbody>
        {{range .Items}}
        <tr>
          <td>{{printf "%g" .Cantidad}}</td>
          <td>{{.Descripcion}} <span class="meta">({{.Tipo}})</span></td>
          <td class="num">${{printf "%.2f" .PrecioUnitario}}</td>
          <td class="num"><strong>${{printf "%.2f" .ImporteLinea}}</strong></td>
        </tr>
        {{end}}
      </tbody>
    </table>

    <div class="totals">
      <div class="tot-row"><span>Subtotal:</span><span>${{printf "%.2f" .Rec.Subtotal}}</span></div>
      {{if gt .Rec.IVA 0.0}}
      <div class="tot-row"><span>IVA (16%):</span><span>${{printf "%.2f" .Rec.IVA}}</span></div>
      {{end}}
      <div class="tot-row tot-final"><span>TOTAL:</span><span>${{printf "%.2f" .Rec.Total}} MXN</span></div>
    </div>

    <div class="footer">
      <div class="thanks">{{.MensajePie}}</div>
      {{if .SocialLines}}
      <div class="socials">
        {{range .SocialLines}}<div>{{.}}</div>{{end}}
      </div>
      {{end}}
      <div class="meta" style="margin-top:8px;">Comprobante contable trazable · Folio único {{.Rec.Folio}}</div>
    </div>
  </div>
</body>
</html>`))

func RenderSalesReceiptHTML(rec SalesReceipt) (string, error) {
	var items []SalesReceiptLine
	_ = json.Unmarshal([]byte(rec.ItemsJSON), &items)

	var social TenantSocialProfile
	if rec.RedesSocialesJSON != nil && strings.TrimSpace(*rec.RedesSocialesJSON) != "" {
		_ = json.Unmarshal([]byte(*rec.RedesSocialesJSON), &social)
	}
	mensajePie := strings.TrimSpace(social.MensajePie)
	if mensajePie == "" {
		mensajePie = "¡Gracias por su compra!"
	}

	var socialLines []string
	addSocial := func(label string, val *string) {
		if val != nil && strings.TrimSpace(*val) != "" {
			socialLines = append(socialLines, label+": "+strings.TrimSpace(*val))
		}
	}
	addSocial("Facebook", social.Facebook)
	addSocial("Instagram", social.Instagram)
	addSocial("TikTok", social.TikTok)
	addSocial("WhatsApp", social.WhatsApp)
	addSocial("Web", social.Website)

	deref := func(p *string) string {
		if p == nil {
			return ""
		}
		return strings.TrimSpace(*p)
	}

	var buf bytes.Buffer
	if err := salesReceiptPrintTmpl.Execute(&buf, map[string]any{
		"Rec":         rec,
		"Direccion":   deref(rec.SucursalDireccion),
		"Telefono":    deref(rec.SucursalTelefono),
		"Fecha":       rec.CreatedAt.Format("02/01/2006 15:04"),
		"Items":       items,
		"MensajePie":  mensajePie,
		"SocialLines": socialLines,
	}); err != nil {
		return "", err
	}
	return buf.String(), nil
}
