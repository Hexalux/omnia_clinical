package legacy

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.laravel.com/db"
)

type SucursalRecord struct {
	ID       int64   `json:"id" db:"id"`
	TenantID int64   `json:"tenant_id" db:"tenant_id"`
	Nombre   string  `json:"nombre" db:"nombre"`
	Clues    *string `json:"clues" db:"clues"`
	IsActive bool    `json:"is_active" db:"is_active"`
}

type CreateComprobanteInput struct {
	ReceiverRFC          string
	ReceiverName         string
	ReceiverPostalCode   string
	ReceiverFiscalRegime string
	UseCFDI              string
	Description          string
	Amount               float64
	Serie                string
	Folio                string
	UUIDSAT              string
	CadenaOriginal       string
	SelloEmisor          string
	XMLTimbrado          string
	Provider             string
}

func countInTenant(ctx context.Context, tenantID int64, sql string, args ...any) (int, error) {
	type cnt struct {
		C int `db:"c"`
	}
	var total int
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		r, err := db.SelectOne[cnt](txCtx, sql, args...)
		if err != nil {
			return err
		}
		total = r.C
		return nil
	})
	return total, err
}

func ListPatientsPage(ctx context.Context, tenantID int64, p PageParams) ([]PatientSummary, PageMeta, error) {
	total, err := countInTenant(ctx, tenantID,
		`select count(*)::int as c from salud.pacientes where tenant_id = ? and deleted_at is null`, tenantID)
	if err != nil {
		return nil, PageMeta{}, err
	}
	items, err := SelectInTenant[PatientSummary](ctx, tenantID,
		`select id, tenant_id, nombres, apellidos, sexo, telefono, entidad_residencia_clave, derechohabiencia_clave, codigo_postal
		 from salud.pacientes where tenant_id = ? and deleted_at is null order by id desc limit ? offset ?`,
		tenantID, p.PerPage, p.Offset,
	)
	return items, BuildPageMeta(p, total), err
}

func ListClinicalNotesPage(ctx context.Context, tenantID int64, p PageParams) ([]ClinicalNoteRecord, PageMeta, error) {
	total, err := countInTenant(ctx, tenantID,
		`select count(*)::int as c from salud.notas_clinicas where tenant_id = ?`, tenantID)
	if err != nil {
		return nil, PageMeta{}, err
	}
	items, err := SelectInTenant[ClinicalNoteRecord](ctx, tenantID,
		`select id, tenant_id, paciente_id, autor_id, tipo_nota, contenido, version, estado, firmada_en, firma_hash, created_at
		 from salud.notas_clinicas where tenant_id = ? order by id desc limit ? offset ?`,
		tenantID, p.PerPage, p.Offset,
	)
	return items, BuildPageMeta(p, total), err
}

func UpdateDraftClinicalNote(ctx context.Context, tenantID, noteID int64, contenido string) (ClinicalNoteRecord, error) {
	var out ClinicalNoteRecord
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		note, err := db.SelectOne[ClinicalNoteRecord](txCtx,
			`select id, tenant_id, paciente_id, autor_id, tipo_nota, contenido, version, estado, firmada_en, firma_hash, created_at
			 from salud.notas_clinicas where tenant_id = ? and id = ? for update`,
			tenantID, noteID,
		)
		if err != nil {
			return err
		}
		if note.FirmadaEn != nil || note.Estado == "firmada" {
			return ErrNoteAlreadySigned
		}
		out, err = db.SelectOne[ClinicalNoteRecord](txCtx,
			`update salud.notas_clinicas set contenido = ?, updated_at = now()
			 where tenant_id = ? and id = ?
			 returning id, tenant_id, paciente_id, autor_id, tipo_nota, contenido, version, estado, firmada_en, firma_hash, created_at`,
			strings.TrimSpace(contenido), tenantID, noteID,
		)
		return err
	})
	return out, err
}

func ListAgendaPage(ctx context.Context, tenantID int64, p PageParams) ([]AgendaCita, PageMeta, error) {
	total, err := countInTenant(ctx, tenantID,
		`select count(*)::int as c from salud.agenda_citas where tenant_id = ?`, tenantID)
	if err != nil {
		return nil, PageMeta{}, err
	}
	items, err := SelectInTenant[AgendaCita](ctx, tenantID,
		`select id, tenant_id, paciente_id, profesional_id, consultorio_id, tipo, estado, inicia_en, termina_en, motivo, prospecto_nombre,
		        google_event_id, google_calendar_id, google_meet_url, google_synced_at
		 from salud.agenda_citas where tenant_id = ? order by inicia_en desc limit ? offset ?`,
		tenantID, p.PerPage, p.Offset,
	)
	return items, BuildPageMeta(p, total), err
}

func UpdateAgendaCitaStatus(ctx context.Context, tenantID, citaID int64, estado string) (AgendaCita, error) {
	st := strings.TrimSpace(estado)
	var out AgendaCita
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.SelectOne[AgendaCita](txCtx,
			`update salud.agenda_citas
			 set estado = ?,
			     llego_en = case when ? = 'llego' then coalesce(llego_en, now()) else llego_en end,
			     en_consulta_en = case when ? = 'en_consulta' then coalesce(en_consulta_en, now()) else en_consulta_en end,
			     fin_consulta_en = case when ? in ('fin_consulta','completada') then coalesce(fin_consulta_en, now()) else fin_consulta_en end,
			     updated_at = now()
			 where tenant_id = ? and id = ?
			 returning id, tenant_id, paciente_id, profesional_id, consultorio_id, tipo, estado, inicia_en, termina_en, motivo, prospecto_nombre,
			           llego_en, en_consulta_en, fin_consulta_en, coalesce(pago_estado, 'pendiente') as pago_estado,
			           google_event_id, google_calendar_id, google_meet_url, google_synced_at`,
			st, st, st, st, tenantID, citaID,
		)
		return qerr
	})
	return out, err
}

func UpdateAgendaCitaPagoEstado(ctx context.Context, tenantID, citaID int64, pagoEstado string) (AgendaCita, error) {
	ps := strings.TrimSpace(pagoEstado)
	var out AgendaCita
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.SelectOne[AgendaCita](txCtx,
			`update salud.agenda_citas
			 set pago_estado = ?,
			     estado = case
			         when ? in ('pagado','incluido_paquete') and estado in ('fin_consulta','en_consulta','llego','confirmada','programada') then 'completada'
			         else estado
			     end,
			     fin_consulta_en = case
			         when ? in ('pagado','incluido_paquete') then coalesce(fin_consulta_en, now())
			         else fin_consulta_en
			     end,
			     updated_at = now()
			 where tenant_id = ? and id = ?
			 returning id, tenant_id, paciente_id, profesional_id, consultorio_id, tipo, estado, inicia_en, termina_en, motivo, prospecto_nombre,
			           llego_en, en_consulta_en, fin_consulta_en, coalesce(pago_estado, 'pendiente') as pago_estado,
			           google_event_id, google_calendar_id, google_meet_url, google_synced_at`,
			ps, ps, ps, tenantID, citaID,
		)
		return qerr
	})
	return out, err
}

func ListMedicamentosPage(ctx context.Context, tenantID int64, p PageParams) ([]MedicamentoRecord, PageMeta, error) {
	total, err := countInTenant(ctx, tenantID,
		`select count(*)::int as c from salud.medicamentos where tenant_id = ? and deleted_at is null`, tenantID)
	if err != nil {
		return nil, PageMeta{}, err
	}
	items, err := SelectInTenant[MedicamentoRecord](ctx, tenantID,
		`select id, tenant_id, nombre_comercial, principio_activo, coalesce(stock_actual,0)::float8 as stock_actual,
		        coalesce(precio_venta,0)::float8 as precio_venta, controlado::text as controlado, coalesce(activo,true) as activo
		 from salud.medicamentos where tenant_id = ? and deleted_at is null order by nombre_comercial asc limit ? offset ?`,
		tenantID, p.PerPage, p.Offset,
	)
	return items, BuildPageMeta(p, total), err
}

func ListSucursales(ctx context.Context, tenantID int64) ([]SucursalRecord, error) {
	return SelectInTenant[SucursalRecord](ctx, tenantID,
		`select id, tenant_id, nombre, clues, coalesce(is_active,true) as is_active
		 from public.sucursales where tenant_id = ? order by nombre asc`,
		tenantID,
	)
}

func ListArticulosGeneralesPage(ctx context.Context, tenantID int64, p PageParams) ([]ArticuloGeneral, PageMeta, error) {
	total, err := countInTenant(ctx, tenantID,
		`select count(*)::int as c from public.articulos_generales where tenant_id = ?`, tenantID)
	if err != nil {
		return nil, PageMeta{}, err
	}
	items, err := SelectInTenant[ArticuloGeneral](ctx, tenantID,
		`select id, tenant_id, clave, nombre, categoria, coalesce(precio_venta,0)::float8 as precio_venta, coalesce(activo,true) as activo
		 from public.articulos_generales where tenant_id = ? order by nombre asc limit ? offset ?`,
		tenantID, p.PerPage, p.Offset,
	)
	return items, BuildPageMeta(p, total), err
}

func CreateArticuloGeneral(ctx context.Context, tenantID int64, clave, nombre, categoria string, precioVenta float64) (ArticuloGeneral, error) {
	var out ArticuloGeneral
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.SelectOne[ArticuloGeneral](txCtx,
			`insert into public.articulos_generales
			 (tenant_id, clave, nombre, categoria, costo_compra, precio_venta, activo, created_at, updated_at)
			 values (?, ?, ?, ?, 0, ?, true, now(), now())
			 returning id, tenant_id, clave, nombre, categoria, coalesce(precio_venta,0)::float8 as precio_venta, coalesce(activo,true) as activo`,
			tenantID, strings.TrimSpace(clave), strings.TrimSpace(nombre), strings.TrimSpace(categoria), roundCents(precioVenta),
		)
		return qerr
	})
	return out, err
}

type UpsertCSDInput struct {
	RFC               string
	RazonSocial       string
	RegimenFiscal     string
	CodigoPostal      string
	NumeroCertificado string
	CertificadoPEM    string
	KeyEnc            string
	PasswordEnc       string
	ValidoDesde       *time.Time
	ValidoHasta       *time.Time
}

func UpsertFacturacionCSD(ctx context.Context, tenantID int64, rfc, razonSocial, regimenFiscal, codigoPostal, keyEnc string) (FacturacionCSDSafe, error) {
	return UpsertFacturacionCSDWithCert(ctx, tenantID, UpsertCSDInput{
		RFC:           rfc,
		RazonSocial:   razonSocial,
		RegimenFiscal: regimenFiscal,
		CodigoPostal:  codigoPostal,
		KeyEnc:        keyEnc,
	})
}

func UpsertFacturacionCSDWithCert(ctx context.Context, tenantID int64, in UpsertCSDInput) (FacturacionCSDSafe, error) {
	var out FacturacionCSDSafe
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		existing, err := db.Select[FacturacionCSDSecrets](txCtx,
			`select id, tenant_id, rfc, razon_social, regimen_fiscal, codigo_postal,
			        coalesce(numero_certificado,'') as numero_certificado,
			        coalesce(certificado_pem,'') as certificado_pem,
			        coalesce(llave_privada_pem,'') as llave_privada_pem,
			        coalesce(password_cifrado,'') as password_cifrado,
			        valido_desde, valido_hasta
			 from public.facturacion_csd where tenant_id = ? order by id desc limit 1`,
			tenantID,
		)
		if err != nil {
			return err
		}

		numCert := strings.TrimSpace(in.NumeroCertificado)
		certPEM := strings.TrimSpace(in.CertificadoPEM)
		keyEnc := strings.TrimSpace(in.KeyEnc)
		passEnc := strings.TrimSpace(in.PasswordEnc)
		validoDesde := in.ValidoDesde
		validoHasta := in.ValidoHasta

		if len(existing) == 0 {
			if numCert == "" {
				numCert = fmt.Sprintf("CSD-%d-%d", tenantID, time.Now().Unix()%100000)
			}
			if certPEM == "" {
				certPEM = "PEM-PENDING"
			}
			if keyEnc == "" {
				keyEnc = "not-configured"
			}
			if passEnc == "" {
				passEnc = "ENC-PENDING"
			}
			out, err = db.SelectOne[FacturacionCSDSafe](txCtx,
				`insert into public.facturacion_csd
				 (tenant_id, rfc, razon_social, regimen_fiscal, codigo_postal, numero_certificado,
				  certificado_pem, llave_privada_pem, password_cifrado, valido_desde, valido_hasta, activo, created_at, updated_at)
				 values (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, true, now(), now())
				 returning id, tenant_id, rfc, razon_social, regimen_fiscal, codigo_postal,
				           numero_certificado, valido_desde, valido_hasta, coalesce(activo,false) as activo`,
				tenantID, strings.ToUpper(strings.TrimSpace(in.RFC)), strings.TrimSpace(in.RazonSocial),
				strings.TrimSpace(in.RegimenFiscal), strings.TrimSpace(in.CodigoPostal), numCert,
				certPEM, keyEnc, passEnc, validoDesde, validoHasta,
			)
			return err
		}

		prev := existing[0]
		if numCert == "" {
			numCert = prev.NumeroCertificado
		}
		if certPEM == "" {
			certPEM = prev.CertificadoPEM
		}
		if keyEnc == "" {
			keyEnc = prev.LlavePrivadaEnc
		}
		if passEnc == "" {
			passEnc = prev.PasswordCifrado
		}
		if validoDesde == nil {
			validoDesde = prev.ValidoDesde
		}
		if validoHasta == nil {
			validoHasta = prev.ValidoHasta
		}

		out, err = db.SelectOne[FacturacionCSDSafe](txCtx,
			`update public.facturacion_csd
			 set rfc = ?, razon_social = ?, regimen_fiscal = ?, codigo_postal = ?,
			     numero_certificado = ?, certificado_pem = ?, llave_privada_pem = ?,
			     password_cifrado = ?, valido_desde = ?, valido_hasta = ?, updated_at = now()
			 where tenant_id = ? and id = ?
			 returning id, tenant_id, rfc, razon_social, regimen_fiscal, codigo_postal,
			           numero_certificado, valido_desde, valido_hasta, coalesce(activo,false) as activo`,
			strings.ToUpper(strings.TrimSpace(in.RFC)), strings.TrimSpace(in.RazonSocial),
			strings.TrimSpace(in.RegimenFiscal), strings.TrimSpace(in.CodigoPostal),
			numCert, certPEM, keyEnc, passEnc, validoDesde, validoHasta, tenantID, prev.ID,
		)
		return err
	})
	return out, err
}

func ListComprobantesPage(ctx context.Context, tenantID int64, p PageParams) ([]FacturacionComprobante, PageMeta, error) {
	total, err := countInTenant(ctx, tenantID,
		`select count(*)::int as c from public.facturacion_comprobantes where tenant_id = ?`, tenantID)
	if err != nil {
		return nil, PageMeta{}, err
	}
	items, err := SelectInTenant[FacturacionComprobante](ctx, tenantID,
		`select id, tenant_id, paciente_id, uuid_sat, status, document_type, serie, folio,
		        receiver_rfc, receiver_name, use_cfdi, coalesce(amount,0)::float8 as amount,
		        provider, tipo_complemento, stamped_at, cancelled_at, created_at
		 from public.facturacion_comprobantes where tenant_id = ? order by id desc limit ? offset ?`,
		tenantID, p.PerPage, p.Offset,
	)
	return items, BuildPageMeta(p, total), err
}

func CreateFacturacionComprobante(ctx context.Context, tenantID, userID int64, in CreateComprobanteInput) (FacturacionComprobante, error) {
	idem := uuid.NewString()
	provider := in.Provider
	if provider == "" {
		provider = "simulation"
	}
	var out FacturacionComprobante
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.SelectOne[FacturacionComprobante](txCtx,
			`insert into public.facturacion_comprobantes
			 (tenant_id, created_by, idempotency_key, uuid_sat, status, document_type,
			  receiver_rfc, receiver_name, receiver_postal_code, receiver_fiscal_regime, use_cfdi,
			  amount, description, provider, serie, folio, cadena_original, sello_emisor, xml_timbrado, stamped_at, created_at, updated_at)
			 values (?, ?, ?, ?, 'stamped', 'I', ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, now(), now(), now())
			 returning id, tenant_id, paciente_id, uuid_sat, status, document_type, serie, folio,
			           receiver_rfc, receiver_name, use_cfdi, coalesce(amount,0)::float8 as amount,
			           provider, tipo_complemento, stamped_at, cancelled_at, created_at`,
			tenantID, userID, idem, nullableStr(in.UUIDSAT),
			strings.ToUpper(strings.TrimSpace(in.ReceiverRFC)), strings.TrimSpace(in.ReceiverName),
			strings.TrimSpace(in.ReceiverPostalCode), strings.TrimSpace(in.ReceiverFiscalRegime),
			strings.TrimSpace(in.UseCFDI), roundCents(in.Amount), strings.TrimSpace(in.Description),
			provider, nullableStr(in.Serie), nullableStr(in.Folio),
			nullableStr(in.CadenaOriginal), nullableStr(in.SelloEmisor), nullableStr(in.XMLTimbrado),
		)
		return qerr
	})
	return out, err
}
