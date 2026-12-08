package pharmacy

import (
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/legacy"
	"app/security"
	"app/tenancy"
)

type StoreItemInput struct {
	SKU            string  `json:"sku"`
	Name           string  `json:"name"`
	LotNumber      *string `json:"lot_number"`
	ExpiresOn      *string `json:"expires_on"`
	UnitPriceCents int64   `json:"unit_price_cents"`
}

func (f *StoreItemInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.SKU, rule.Required, rule.Max(40)),
		rule.Field(&f.Name, rule.Required, rule.Max(160)),
		rule.Field(&f.UnitPriceCents, rule.Min(0)),
	)
}

func Index(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	page := legacy.ParsePageParams(r.URL.Query())

	items, meta, err := legacy.ListMedicamentosPage(r, tenant.ID, page)
	if err != nil {
		return web.Fail(err)
	}
	ledger, err := legacy.ListFarmaciaMovimientos(r, tenant.ID, page.PerPage)
	if err != nil {
		return web.Fail(err)
	}
	sales, err := legacy.ListPosVentas(r, tenant.ID, page.PerPage)
	if err != nil {
		return web.Fail(err)
	}
	employees, err := legacy.ListEmpleadosSafe(r, tenant.ID, page.PerPage)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Pharmacy/Index", inertia.Props{
		"items":      items,
		"ledger":     ledger,
		"sales":      sales,
		"employees":  employees,
		"pagination": meta,
	})
}

func StoreItem(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	form, err := r.Validate[StoreItemInput]()
	if err != nil {
		return web.Fail(err)
	}

	med, err := legacy.CreateMedicamento(r, tenant.ID, legacy.CreateMedicamentoInput{
		NombreComercial: form.Name,
		PrincipioActivo: form.SKU,
		PrecioVenta:     float64(form.UnitPriceCents) / 100.0,
	})
	if err != nil {
		return web.Fail(err)
	}

	_ = security.RecordAudit(r, "pharmacy.item_created", "salud.medicamentos", med.ID, map[string]any{"nombre": med.NombreComercial})
	return web.RedirectRoute("pharmacy.index").With("status", "Medicamento registrado en omnia_medical.")
}

func StoreMovement(r *web.Request) *web.Response {
	return web.RedirectRoute("pharmacy.index").With("status", "Usa el flujo de lotes/POS de omnia_medical para movimientos.")
}

func StoreSale(r *web.Request) *web.Response {
	return web.RedirectRoute("pharmacy.index").With("status", "Usa /api/v1/abasto/pos/ventas con turno abierto.")
}

func StoreEmployee(r *web.Request) *web.Response {
	return web.RedirectRoute("pharmacy.index").With("status", "Alta de personal gestionada en RRHH omnia_medical.")
}
