package catalogs

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/security"
	"app/tenancy"
)

type StoreCatalogItem struct {
	Category   string `json:"category"`
	Code       string `json:"code"`
	Name       string `json:"name"`
	PriceCents int64  `json:"price_cents"`
}

func (f *StoreCatalogItem) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Category, rule.Required, rule.Max(60)),
		rule.Field(&f.Code, rule.Required, rule.Max(40)),
		rule.Field(&f.Name, rule.Required, rule.Max(150)),
		rule.Field(&f.PriceCents, rule.Min(0)),
	)
}

func Index(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)

	items, err := model.Query[models.CatalogItem]().
		WhereEq("tenant_id", tenant.ID).
		OrderBy("category").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	branches, err := model.Query[models.Branch]().
		WhereEq("tenant_id", tenant.ID).
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Catalogs/Index", inertia.Props{
		"items":    items,
		"branches": branches,
	})
}

func Store(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)

	form, err := r.Validate[StoreCatalogItem]()
	if err != nil {
		return web.Fail(err)
	}

	item := models.CatalogItem{
		TenantID:   tenant.ID,
		Category:   form.Category,
		Code:       form.Code,
		Name:       form.Name,
		PriceCents: form.PriceCents,
		IsActive:   true,
	}
	if err := model.Create(r, &item); err != nil {
		return web.Fail(err)
	}

	_ = security.RecordAudit(r, "catalog.item_created", "catalog_items", item.ID, map[string]any{
		"code": item.Code,
		"name": item.Name,
	})

	return web.RedirectRoute("catalogs.index").With("status", "Servicio agregado al catálogo.")
}
