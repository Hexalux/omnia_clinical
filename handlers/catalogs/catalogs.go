package catalogs

import (
	"math"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/legacy"
	"app/security"
	"app/tenancy"
)

type StoreCatalogItem struct {
	Category   string  `json:"category"`
	Code       string  `json:"code"`
	Name       string  `json:"name"`
	Price      float64 `json:"price"`
	PriceCents int64   `json:"price_cents"`
}

func (f *StoreCatalogItem) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Category, rule.Required, rule.Max(60)),
		rule.Field(&f.Code, rule.Required, rule.Max(40)),
		rule.Field(&f.Name, rule.Required, rule.Max(150)),
		rule.Field(&f.Price, rule.Min(0)),
		rule.Field(&f.PriceCents, rule.Min(0)),
	)
}

func Index(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	page := legacy.ParsePageParams(r.URL.Query())

	items, meta, err := legacy.ListArticulosGeneralesPage(r, tenant.ID, page)
	if err != nil {
		return web.Fail(err)
	}
	branches, err := legacy.ListSucursales(r, tenant.ID)
	if err != nil {
		return web.Fail(err)
	}
	loincStudies, _ := actions.ListLabCatalogStudies(r, tenant.ID)

	return inertia.Render("Catalogs/Index", inertia.Props{
		"items":         items,
		"branches":      branches,
		"pagination":    meta,
		"loinc_studies": loincStudies,
	})
}

func Store(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	form, err := r.Validate[StoreCatalogItem]()
	if err != nil {
		return web.Fail(err)
	}

	price := math.Round(form.Price*100) / 100
	if price == 0 && form.PriceCents > 0 {
		price = float64(form.PriceCents) / 100.0
	}
	item, err := legacy.CreateArticuloGeneral(r, tenant.ID, form.Code, form.Name, form.Category, price)
	if err != nil {
		return web.Fail(err)
	}

	_ = security.RecordAudit(r, "catalog.item_created", "public.articulos_generales", item.ID, map[string]any{
		"clave":  item.Clave,
		"nombre": item.Nombre,
	})

	return web.RedirectRoute("catalogs.index").With("status", "Artículo agregado al catálogo en omnia_medical.")
}
