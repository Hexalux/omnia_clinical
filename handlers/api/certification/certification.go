package certification

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"

	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	cert "app/certification"
	"app/tenancy"
)

func legacyContext(r *web.Request) context.Context {
	cfg := config.From(r)
	if _, ok := cfg.Database.Connections["legacy_omnia"]; ok {
		return db.Connection(r, "legacy_omnia")
	}
	return r
}

func Guides(*web.Request) *web.Response {
	return web.JSON(map[string]any{
		"guides": cert.OfficialGuides,
	})
}

func EvaluateNom024(r *web.Request) *web.Response {
	tenant, ok := tenancy.FromContext(r)
	if !ok {
		return web.Abort(http.StatusForbidden)
	}

	report := cert.EvaluateNom024(legacyContext(r), tenant.ID)
	return web.JSON(report)
}

func ValidateGuide(r *web.Request) *web.Response {
	guia := r.PathValue("guia")

	var payload map[string]any
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		return web.JSON(map[string]string{"error": "JSON inválido."}).WithStatus(http.StatusBadRequest)
	}

	result := cert.ValidateGIIS(legacyContext(r), guia, payload)
	status := http.StatusOK
	if !result.Valid {
		status = http.StatusUnprocessableEntity
	}
	return web.JSON(result).WithStatus(status)
}

type ExportRequest struct {
	GuiaTipo string            `json:"guia_tipo"`
	Formato  string            `json:"formato"`
	Records  []cert.DgisRecord `json:"records"`
}

func (f *ExportRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.GuiaTipo, rule.Required),
		rule.Field(&f.Formato, rule.Required),
		rule.Field(&f.Records, rule.Required, rule.Min(1)),
	)
}

func ExportDgis(r *web.Request) *web.Response {
	form, err := r.Validate[ExportRequest]()
	if err != nil {
		return web.Fail(err)
	}

	out, err := cert.RenderDgisBatch(form.GuiaTipo, form.Formato, form.Records)
	if err != nil {
		return web.JSON(map[string]string{"error": err.Error()}).WithStatus(http.StatusUnprocessableEntity)
	}

	return web.JSON(out)
}

func SearchDgisCatalog(r *web.Request) *web.Response {
	cat := r.PathValue("catalogo")
	q := r.URL.Query().Get("q")
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))

	items, err := cert.SearchDgisCatalog(legacyContext(r), cat, q, limit)
	if err != nil {
		return web.JSON(map[string]string{"error": err.Error()}).WithStatus(http.StatusBadRequest)
	}

	return web.JSON(map[string]any{
		"catalog": cat,
		"count":   len(items),
		"items":   items,
	})
}

func SearchSatCatalog(r *web.Request) *web.Response {
	cat := r.PathValue("catalogo")
	q := r.URL.Query().Get("q")

	items, err := cert.SearchSatCatalog(cat, q)
	if err != nil {
		return web.JSON(map[string]string{"error": err.Error()}).WithStatus(http.StatusBadRequest)
	}

	return web.JSON(map[string]any{
		"catalog": cat,
		"count":   len(items),
		"items":   items,
	})
}
