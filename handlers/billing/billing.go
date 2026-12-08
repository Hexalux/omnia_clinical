package billing

import (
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
	"app/legacy"
	"app/models"
	"app/security"
	"app/tenancy"
)

type SaveProfileInput struct {
	RFC        string  `json:"rfc"`
	LegalName  string  `json:"legal_name"`
	TaxRegime  string  `json:"tax_regime"`
	PostalCode string  `json:"postal_code"`
	CSDKeyPEM  *string `json:"csd_key_pem"`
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
	ReceptorRFC    string `json:"receptor_rfc"`
	ReceptorName   string `json:"receptor_name"`
	ReceptorZip    string `json:"receptor_zip"`
	ReceptorRegime string `json:"receptor_regime"`
	UsoCFDI        string `json:"uso_cfdi"`
	Description    string `json:"description"`
	SubtotalCents  int64  `json:"subtotal_cents"`
	TaxCents       int64  `json:"tax_cents"`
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

	keyEnc := ""
	if form.CSDKeyPEM != nil && *form.CSDKeyPEM != "" {
		enc, err := security.EncryptVersioned(*form.CSDKeyPEM)
		if err != nil {
			return web.Fail(err)
		}
		keyEnc = enc
	}

	csd, err := legacy.UpsertFacturacionCSD(r, tenant.ID, form.RFC, form.LegalName, form.TaxRegime, form.PostalCode, keyEnc)
	if err != nil {
		return web.Fail(err)
	}

	_ = security.RecordAudit(r, "billing.csd_saved", "public.facturacion_csd", csd.ID, map[string]any{"rfc": csd.RFC})
	return web.RedirectRoute("billing.index").With("status", "Perfil fiscal CSD guardado en omnia_medical.")
}

func StoreInvoice(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	form, err := r.Validate[StoreInvoiceInput]()
	if err != nil {
		return web.Fail(err)
	}

	csds, err := legacy.ListFacturacionCSDSafe(r, tenant.ID)
	if err != nil {
		return web.Fail(err)
	}
	if len(csds) == 0 {
		return web.Invalid("receptor_rfc", "Configura primero el perfil fiscal emisor CSD.")
	}
	emitter := csds[0]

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
		FormaPago:      "01",
		MetodoPago:     "PUE",
		ReceptorRFC:    form.ReceptorRFC,
		ReceptorName:   form.ReceptorName,
		ReceptorZip:    form.ReceptorZip,
		ReceptorRegime: form.ReceptorRegime,
		UsoCFDI:        form.UsoCFDI,
		SubtotalCents:  form.SubtotalCents,
		TaxCents:       form.TaxCents,
		TotalCents:     totalCents,
	}
	concept := cfdi.Concept{
		ClaveProdServ: "85121600",
		ClaveUnidad:   "E48",
		Descripcion:   form.Description,
		Cantidad:      1,
		ValorUnitario: form.SubtotalCents,
	}

	fecha := now.Format("2006-01-02T15:04:05")
	cadena := cfdi.BuildCadenaOriginal(profileModel, invModel, concept, fecha)
	xmlDoc, err := cfdi.BuildXML(profileModel, invModel, concept, fecha, "")
	if err != nil {
		return web.Fail(err)
	}

	pac := cfdi.NewPACClientFromEnv()
	stamped, err := pac.Stamp(r, cfdi.StampRequest{
		DocumentType: "I",
		XMLSellado:   xmlDoc,
		ReceiverRFC:  form.ReceptorRFC,
		ReceiverName: form.ReceptorName,
		Total:        float64(totalCents) / 100.0,
	})
	if err != nil {
		return web.Fail(err)
	}

	comp, err := legacy.CreateFacturacionComprobante(r, tenant.ID, user.ID, legacy.CreateComprobanteInput{
		ReceiverRFC:          form.ReceptorRFC,
		ReceiverName:         form.ReceptorName,
		ReceiverPostalCode:   form.ReceptorZip,
		ReceiverFiscalRegime: form.ReceptorRegime,
		UseCFDI:              form.UsoCFDI,
		Description:          form.Description,
		Amount:               float64(totalCents) / 100.0,
		Serie:                "A",
		Folio:                folio,
		UUIDSAT:              stamped.UUIDSAT,
		CadenaOriginal:       cadena,
		SelloEmisor:          stamped.SelloSAT,
		XMLTimbrado:          stamped.XMLTimbrado,
		Provider:             stamped.Provider,
	})
	if err != nil {
		return web.Fail(err)
	}

	_ = security.RecordAudit(r, "billing.cfdi_stamped", "public.facturacion_comprobantes", comp.ID, map[string]any{"uuid_sat": stamped.UUIDSAT})
	return web.RedirectRoute("billing.index").With("status", "CFDI 4.0 timbrado y guardado en omnia_medical.")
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
	uid := ""
	if comp.UUIDSAT != nil {
		uid = *comp.UUIDSAT
	}
	pac := cfdi.NewPACClientFromEnv()
	if uid != "" {
		if _, err := pac.Cancel(r, cfdi.CancelRequest{UUIDSAT: uid, Motivo: motivo}); err != nil {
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
