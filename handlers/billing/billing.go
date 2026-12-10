package billing

import (
	"bytes"
	"fmt"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	cfdi "app/billing"
	"app/clinicalpdf"
	"app/legacy"
	"app/models"
	"app/security"
	"app/tenancy"
)

type SaveProfileInput struct {
	RFC         string  `json:"rfc"`
	LegalName   string  `json:"legal_name"`
	TaxRegime   string  `json:"tax_regime"`
	PostalCode  string  `json:"postal_code"`
	CSDCerPEM   *string `json:"csd_cer_pem"`
	CSDKeyPEM   *string `json:"csd_key_pem"`
	CSDPassword *string `json:"csd_password"`
}

func (f *SaveProfileInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.RFC, rule.Required, rule.Min(12), rule.Max(13)),
		rule.Field(&f.LegalName, rule.Required, rule.Max(200)),
		rule.Field(&f.TaxRegime, rule.Required, rule.Max(10)),
		rule.Field(&f.PostalCode, rule.Required, rule.Min(5), rule.Max(5)),
	)
}

type StoreInvoiceInput struct {
	ReceptorRFC    string  `json:"receptor_rfc"`
	ReceptorName   string  `json:"receptor_name"`
	ReceptorZip    string  `json:"receptor_zip"`
	ReceptorRegime string  `json:"receptor_regime"`
	UsoCFDI        string  `json:"uso_cfdi"`
	FormaPago      *string `json:"forma_pago"`
	MetodoPago     *string `json:"metodo_pago"`
	Description    string  `json:"description"`
	SubtotalCents  int64   `json:"subtotal_cents"`
	TaxCents       int64   `json:"tax_cents"`
}

func (f *StoreInvoiceInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ReceptorRFC, rule.Required, rule.Min(12), rule.Max(13)),
		rule.Field(&f.ReceptorName, rule.Required, rule.Max(200)),
		rule.Field(&f.ReceptorZip, rule.Required, rule.Min(5), rule.Max(5)),
		rule.Field(&f.ReceptorRegime, rule.Required, rule.Max(10)),
		rule.Field(&f.UsoCFDI, rule.Required, rule.Max(10)),
		rule.Field(&f.Description, rule.Required, rule.Max(200)),
		rule.Field(&f.SubtotalCents, rule.Required, rule.Min(1)),
		rule.Field(&f.TaxCents, rule.Min(0)),
	)
}

func Index(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	page := legacy.ParsePageParams(r.URL.Query())

	csds, err := legacy.ListFacturacionCSDSafe(r, tenant.ID)
	if err != nil {
		return web.Fail(err)
	}
	var profilePtr *legacy.FacturacionCSDSafe
	if len(csds) > 0 {
		profilePtr = &csds[0]
	}

	invoices, meta, err := legacy.ListComprobantesPage(r, tenant.ID, page)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Billing/Index", inertia.Props{
		"profile":    profilePtr,
		"invoices":   invoices,
		"pagination": meta,
	})
}

func SaveProfile(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	form, err := r.Validate[SaveProfileInput]()
	if err != nil {
		return web.Fail(err)
	}

	in := legacy.UpsertCSDInput{
		RFC:           form.RFC,
		RazonSocial:   form.LegalName,
		RegimenFiscal: form.TaxRegime,
		CodigoPostal:  form.PostalCode,
	}

	if form.CSDCerPEM != nil && strings.TrimSpace(*form.CSDCerPEM) != "" {
		meta, err := cfdi.ParseCertificate(*form.CSDCerPEM)
		if err != nil {
			return web.Invalid("csd_cer_pem", err.Error())
		}
		in.NumeroCertificado = meta.NoCertificado
		in.CertificadoPEM = meta.CertPEM
		in.ValidoDesde = &meta.ValidoDesde
		in.ValidoHasta = &meta.ValidoHasta
	}

	if form.CSDKeyPEM != nil && strings.TrimSpace(*form.CSDKeyPEM) != "" {
		normKey, err := cfdi.NormalizePrivateKeyPEM(*form.CSDKeyPEM)
		if err != nil {
			return web.Invalid("csd_key_pem", err.Error())
		}
		enc, err := security.EncryptVersioned(normKey)
		if err != nil {
			return web.Fail(err)
		}
		in.KeyEnc = enc
	}

	if form.CSDPassword != nil && strings.TrimSpace(*form.CSDPassword) != "" {
		enc, err := security.EncryptVersioned(strings.TrimSpace(*form.CSDPassword))
		if err != nil {
			return web.Fail(err)
		}
		in.PasswordEnc = enc
	}

	csd, err := legacy.UpsertFacturacionCSDWithCert(r, tenant.ID, in)
	if err != nil {
		return web.Fail(err)
	}

	_ = security.RecordAudit(r, "billing.csd_saved", "public.facturacion_csd", csd.ID, map[string]any{"rfc": csd.RFC})
	return web.RedirectRoute("billing.index").With("status", "Perfil fiscal CSD guardado correctamente.")
}

func StoreInvoice(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	form, err := r.Validate[StoreInvoiceInput]()
	if err != nil {
		return web.Fail(err)
	}

	emitter, err := legacy.GetActiveFacturacionCSDSecrets(r, tenant.ID)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Invalid("receptor_rfc", "Configura primero el perfil fiscal emisor CSD.")
		}
		return web.Fail(err)
	}

	pac := cfdi.NewPACClientFromEnv()
	formaPago := "01"
	if form.FormaPago != nil && strings.TrimSpace(*form.FormaPago) != "" {
		formaPago = strings.TrimSpace(*form.FormaPago)
	}
	metodoPago := "PUE"
	if form.MetodoPago != nil && strings.TrimSpace(*form.MetodoPago) != "" {
		metodoPago = strings.TrimSpace(*form.MetodoPago)
	}

	totalCents := form.SubtotalCents + form.TaxCents
	now := time.Now().UTC()
	folio := fmt.Sprintf("%d", now.Unix()%1000000)

	profileModel := models.FiscalProfile{
		RFC:        emitter.RFC,
		LegalName:  emitter.RazonSocial,
		TaxRegime:  emitter.RegimenFiscal,
		PostalCode: emitter.CodigoPostal,
	}
	invModel := models.CfdiInvoice{
		Serie:          "A",
		Folio:          int(now.Unix() % 1000000),
		FormaPago:      formaPago,
		MetodoPago:     metodoPago,
		ReceptorRFC:    strings.ToUpper(strings.TrimSpace(form.ReceptorRFC)),
		ReceptorName:   strings.TrimSpace(form.ReceptorName),
		ReceptorZip:    strings.TrimSpace(form.ReceptorZip),
		ReceptorRegime: strings.TrimSpace(form.ReceptorRegime),
		UsoCFDI:        strings.ToUpper(strings.TrimSpace(form.UsoCFDI)),
		SubtotalCents:  form.SubtotalCents,
		TaxCents:       form.TaxCents,
		TotalCents:     totalCents,
	}
	concept := cfdi.Concept{
		ClaveProdServ: "85121600",
		ClaveUnidad:   "E48",
		Descripcion:   strings.TrimSpace(form.Description),
		Cantidad:      1,
		ValorUnitario: form.SubtotalCents,
	}

	var noCert, certBase64, keyPEM string
	if emitter.CertificadoPEM != "" && emitter.CertificadoPEM != "PEM-PENDING" {
		if meta, err := cfdi.ParseCertificate(emitter.CertificadoPEM); err == nil {
			noCert = meta.NoCertificado
			certBase64 = meta.CertBase64
		}
	}
	if emitter.LlavePrivadaEnc != "" && emitter.LlavePrivadaEnc != "not-configured" {
		if dec, err := security.DecryptVersioned(emitter.LlavePrivadaEnc); err == nil {
			keyPEM = dec
		}
	}

	if pac.Mode == "formas_digitales" && (certBase64 == "" || keyPEM == "") {
		return web.Invalid("receptor_rfc", "Para timbrar con Formas Digitales debes cargar primero tu certificado (.cer) y llave privada (.key PEM) en el perfil fiscal CSD.")
	}

	fecha := now.Format("2006-01-02T15:04:05")
	cadena := cfdi.BuildCadenaOriginalWithCert(profileModel, invModel, concept, fecha, noCert)

	sello := ""
	if keyPEM != "" {
		signed, err := cfdi.SignRSA(cadena, []byte(keyPEM))
		if err != nil {
			return web.Invalid("receptor_rfc", "Error al sellar CFDI con la llave privada CSD: "+err.Error())
		}
		sello = signed
	}

	xmlDoc, err := cfdi.BuildXMLWithCert(profileModel, invModel, concept, fecha, sello, noCert, certBase64)
	if err != nil {
		return web.Fail(err)
	}

	stamped, err := pac.Stamp(r, cfdi.StampRequest{
		DocumentType: "I",
		XMLSellado:   xmlDoc,
		ReceiverRFC:  invModel.ReceptorRFC,
		ReceiverName: invModel.ReceptorName,
		Total:        float64(totalCents) / 100.0,
	})
	if err != nil {
		return web.Fail(err)
	}

	selloStore := sello
	if selloStore == "" {
		selloStore = stamped.SelloSAT
	}

	comp, err := legacy.CreateFacturacionComprobante(r, tenant.ID, user.ID, legacy.CreateComprobanteInput{
		ReceiverRFC:          invModel.ReceptorRFC,
		ReceiverName:         invModel.ReceptorName,
		ReceiverPostalCode:   invModel.ReceptorZip,
		ReceiverFiscalRegime: invModel.ReceptorRegime,
		UseCFDI:              invModel.UsoCFDI,
		Description:          concept.Descripcion,
		Amount:               float64(totalCents) / 100.0,
		Serie:                "A",
		Folio:                folio,
		UUIDSAT:              stamped.UUIDSAT,
		CadenaOriginal:       cadena,
		SelloEmisor:          selloStore,
		XMLTimbrado:          stamped.XMLTimbrado,
		Provider:             stamped.Provider,
	})
	if err != nil {
		return web.Fail(err)
	}

	_ = security.RecordAudit(r, "billing.cfdi_stamped", "public.facturacion_comprobantes", comp.ID, map[string]any{"uuid_sat": stamped.UUIDSAT, "provider": stamped.Provider})
	return web.RedirectRoute("billing.index").With("status", "CFDI 4.0 timbrado correctamente (UUID: "+stamped.UUIDSAT+").")
}

func DownloadXML(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	id, err := r.PathInt("comprobante")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	comp, err := legacy.GetFacturacionComprobanteXML(r, tenant.ID, id)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	if comp.XMLTimbrado == nil || strings.TrimSpace(*comp.XMLTimbrado) == "" {
		return web.Abort(http.StatusNotFound)
	}
	serie := "A"
	if comp.Serie != nil && *comp.Serie != "" {
		serie = *comp.Serie
	}
	folio := fmt.Sprintf("%d", comp.ID)
	if comp.Folio != nil && *comp.Folio != "" {
		folio = *comp.Folio
	}
	filename := fmt.Sprintf("CFDI-%s-%s.xml", serie, folio)
	return web.Text(*comp.XMLTimbrado).
		WithHeader("Content-Type", "application/xml; charset=utf-8").
		WithHeader("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
}

func DownloadPDF(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	id, err := r.PathInt("comprobante")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	comp, err := legacy.GetFacturacionComprobantePrint(r, tenant.ID, id)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}

	emitter, _ := legacy.GetActiveFacturacionCSDSecrets(r, tenant.ID)
	xmlStr := derefStr(comp.XMLTimbrado)

	serie := derefStr(comp.Serie)
	if serie == "" {
		serie = "A"
	}
	folio := derefStr(comp.Folio)
	if folio == "" {
		folio = fmt.Sprintf("%d", comp.ID)
	}
	totalStr := cfdi.ExtractXMLAttr(xmlStr, "Total")
	if totalStr == "" {
		totalStr = fmt.Sprintf("%.2f", comp.Amount)
	}
	subTotalStr := cfdi.ExtractXMLAttr(xmlStr, "SubTotal")
	if subTotalStr == "" {
		subTotalStr = totalStr
	}
	taxStr := cfdi.ExtractXMLAttr(xmlStr, "TotalImp")
	if taxStr == "" {
		taxStr = "0.00"
	}
	desc := cfdi.ExtractXMLAttr(xmlStr, "Descripcion")
	if desc == "" {
		desc = "Servicios médicos profesionales"
	}
	noCert := cfdi.ExtractXMLAttr(xmlStr, "NoCertificado")
	if noCert == "" {
		noCert = emitter.NumeroCertificado
	}
	selloEmisor := cfdi.ExtractXMLAttr(xmlStr, "Sello")
	if selloEmisor == "" {
		selloEmisor = derefStr(comp.SelloEmisor)
	}
	fechaTimbrado := comp.CreatedAt.UTC().Format("2006-01-02 15:04:05 UTC")
	if comp.StampedAt != nil {
		fechaTimbrado = comp.StampedAt.UTC().Format("2006-01-02 15:04:05 UTC")
	}

	htmlStr, err := cfdi.RenderCFDIHTML(cfdi.CFDIPrintData{
		Serie:          serie,
		Folio:          folio,
		UUIDSAT:        derefStr(comp.UUIDSAT),
		Status:         comp.Status,
		FechaTimbrado:  fechaTimbrado,
		Provider:       derefStr(comp.Provider),
		EmitterRFC:     emitter.RFC,
		EmitterName:    emitter.RazonSocial,
		EmitterRegime:  emitter.RegimenFiscal,
		EmitterZip:     emitter.CodigoPostal,
		NoCertificado:  noCert,
		ReceiverRFC:    derefStr(comp.ReceiverRFC),
		ReceiverName:   derefStr(comp.ReceiverName),
		ReceiverZip:    derefStr(comp.ReceiverPostalCode),
		ReceiverRegime: derefStr(comp.ReceiverFiscalRegime),
		UseCFDI:        derefStr(comp.UseCFDI),
		FormaPago:      cfdi.ExtractXMLAttr(xmlStr, "FormaPago"),
		MetodoPago:     cfdi.ExtractXMLAttr(xmlStr, "MetodoPago"),
		Description:    desc,
		SubTotal:       subTotalStr,
		Tax:            taxStr,
		Total:          totalStr,
		CadenaOriginal: derefStr(comp.CadenaOriginal),
		SelloEmisor:    selloEmisor,
		SelloSAT:       cfdi.ExtractXMLAttr(xmlStr, "SelloSAT"),
	})
	if err != nil {
		return web.Fail(err)
	}

	raw, contentType, mode, err := clinicalpdf.RenderHTMLToPDF(r, htmlStr)
	if err != nil {
		return web.Fail(err)
	}

	ext := "pdf"
	if !strings.HasPrefix(contentType, "application/pdf") {
		ext = "html"
	}
	filename := fmt.Sprintf("CFDI-%s-%s.%s", serie, folio, ext)
	return web.Attachment(filename, bytes.NewReader(raw)).
		WithHeader("Content-Type", contentType).
		WithHeader("Content-Disposition", fmt.Sprintf(`inline; filename="%s"`, filename)).
		WithHeader("X-PDF-Renderer", mode)
}

func CancelInvoice(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	id, err := r.PathInt("comprobante")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	comp, err := legacy.GetFacturacionComprobanteXML(r, tenant.ID, id)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	motivo := strings.TrimSpace(r.FormValue("motivo"))
	if motivo == "" {
		motivo = "02"
	}
	folioSust := strings.TrimSpace(r.FormValue("folio_sustitucion"))
	uid := derefStr(comp.UUIDSAT)

	pac := cfdi.NewPACClientFromEnv()
	if uid != "" {
		cancelReq := cfdi.CancelRequest{
			UUIDSAT:          uid,
			Motivo:           motivo,
			FolioSustitucion: folioSust,
		}
		if emitter, err := legacy.GetActiveFacturacionCSDSecrets(r, tenant.ID); err == nil {
			cancelReq.EmitterRFC = emitter.RFC
			if emitter.CertificadoPEM != "" && emitter.CertificadoPEM != "PEM-PENDING" {
				cancelReq.CertPEM = emitter.CertificadoPEM
			}
			if emitter.LlavePrivadaEnc != "" && emitter.LlavePrivadaEnc != "not-configured" {
				if dec, err := security.DecryptVersioned(emitter.LlavePrivadaEnc); err == nil {
					cancelReq.KeyPEM = dec
				}
			}
			if emitter.PasswordCifrado != "" && emitter.PasswordCifrado != "ENC-PENDING" {
				if dec, err := security.DecryptVersioned(emitter.PasswordCifrado); err == nil {
					cancelReq.KeyPass = dec
				}
			}
		}
		if _, err := pac.Cancel(r, cancelReq); err != nil {
			return web.Fail(err)
		}
	}
	if _, err := legacy.CancelFacturacionComprobante(r, tenant.ID, id); err != nil {
		return web.Fail(err)
	}
	_ = security.RecordAudit(r, "billing.cfdi_cancelled", "public.facturacion_comprobantes", id, map[string]any{"motivo": motivo})
	return web.RedirectRoute("billing.index").With("status", "Comprobante CFDI cancelado.")
}

func SearchProductos(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	items, err := legacy.SearchFacturacionProductos(r, tenant.ID, q, 25)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{
		"count": len(items),
		"items": items,
	})
}

func derefStr(s *string) string {
	if s == nil {
		return ""
	}
	return strings.TrimSpace(*s)
}
