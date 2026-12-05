package billing

import (
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	cfdi "app/billing"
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

	var profilePtr *models.FiscalProfile
	if p, err := model.Query[models.FiscalProfile]().WhereEq("tenant_id", tenant.ID).First(r); err == nil {
		profilePtr = &p
	}

	invoices, err := model.Query[models.CfdiInvoice]().WhereEq("tenant_id", tenant.ID).OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Billing/Index", inertia.Props{
		"profile":  profilePtr,
		"invoices": invoices,
	})
}

func SaveProfile(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	form, err := r.Validate[SaveProfileInput]()
	if err != nil {
		return web.Fail(err)
	}

	var keyEnc *string
	if form.CSDKeyPEM != nil && *form.CSDKeyPEM != "" {
		enc, err := crypt.EncryptString(r, *form.CSDKeyPEM)
		if err != nil {
			return web.Fail(err)
		}
		keyEnc = &enc
	}

	existing, err := model.Query[models.FiscalProfile]().WhereEq("tenant_id", tenant.ID).First(r)
	if err != nil {
		if !db.IsNotFound(err) {
			return web.Fail(err)
		}
		profile := models.FiscalProfile{
			TenantID:        tenant.ID,
			RFC:             form.RFC,
			LegalName:       form.LegalName,
			TaxRegime:       form.TaxRegime,
			PostalCode:      form.PostalCode,
			CSDKeyEncrypted: keyEnc,
			PACMode:         "simulation",
		}
		if err := model.Create(r, &profile); err != nil {
			return web.Fail(err)
		}
	} else {
		vals := db.Values{
			"rfc":         form.RFC,
			"legal_name":  form.LegalName,
			"tax_regime":  form.TaxRegime,
			"postal_code": form.PostalCode,
		}
		if keyEnc != nil {
			vals["csd_key_encrypted"] = *keyEnc
		}
		if err := model.Update(r, &existing, vals); err != nil {
			return web.Fail(err)
		}
	}

	_ = security.RecordAudit(r, "billing.profile_saved", "fiscal_profiles", tenant.ID, map[string]any{"rfc": form.RFC})

	return web.RedirectRoute("billing.index").With("status", "Perfil fiscal del emisor actualizado.")
}

func StoreInvoice(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	form, err := r.Validate[StoreInvoiceInput]()
	if err != nil {
		return web.Fail(err)
	}

	profile, err := model.Query[models.FiscalProfile]().WhereEq("tenant_id", tenant.ID).First(r)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Invalid("receptor_rfc", "Configura primero el perfil fiscal del emisor.")
		}
		return web.Fail(err)
	}

	existing, err := model.Query[models.CfdiInvoice]().WhereEq("tenant_id", tenant.ID).OrderBy("folio").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	nextFolio := 1
	if len(existing) > 0 {
		nextFolio = existing[len(existing)-1].Folio + 1
	}

	inv := models.CfdiInvoice{
		TenantID:       tenant.ID,
		Serie:          "A",
		Folio:          nextFolio,
		ReceptorRFC:    form.ReceptorRFC,
		ReceptorName:   form.ReceptorName,
		ReceptorZip:    form.ReceptorZip,
		ReceptorRegime: form.ReceptorRegime,
		UsoCFDI:        form.UsoCFDI,
		FormaPago:      "01",
		MetodoPago:     "PUE",
		SubtotalCents:  form.SubtotalCents,
		TaxCents:       form.TaxCents,
		TotalCents:     form.SubtotalCents + form.TaxCents,
		Status:         "stamped",
	}

	concept := cfdi.Concept{
		ClaveProdServ: "85121600",
		ClaveUnidad:   "E48",
		Descripcion:   form.Description,
		Cantidad:      1,
		ValorUnitario: form.SubtotalCents,
	}

	fecha := time.Now().UTC().Format("2006-01-02T15:04:05")
	cadena := cfdi.BuildCadenaOriginal(profile, inv, concept, fecha)

	var sello string
	if profile.CSDKeyEncrypted != nil && *profile.CSDKeyEncrypted != "" {
		plainKey, err := crypt.DecryptString(r, *profile.CSDKeyEncrypted)
		if err == nil {
			if sig, err := cfdi.SignRSA(cadena, []byte(plainKey)); err == nil {
				sello = sig
			}
		}
	}

	xmlStr, err := cfdi.BuildXML(profile, inv, concept, fecha, sello)
	if err != nil {
		return web.Fail(err)
	}

	uuidSAT, stampedAt := cfdi.StampSimulation()
	inv.UUIDSAT = &uuidSAT
	inv.CadenaOriginal = &cadena
	inv.XMLContent = &xmlStr
	inv.StampedAt = &stampedAt

	if err := model.Create(r, &inv); err != nil {
		return web.Fail(err)
	}

	_ = security.RecordAudit(r, "cfdi.stamped", "cfdi_invoices", inv.ID, map[string]any{
		"uuid_sat": uuidSAT,
		"total":    inv.TotalCents,
	})

	return web.RedirectRoute("billing.index").With("status", "CFDI 4.0 timbrado: "+uuidSAT)
}
