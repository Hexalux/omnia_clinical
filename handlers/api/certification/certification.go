package certification

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/cache"
	cert "app/certification"
	"app/models"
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

func AllowedGuides(r *web.Request) *web.Response {
	tenant, ok := tenancy.FromContext(r)
	if !ok {
		return web.Abort(http.StatusForbidden)
	}
	user := models.CurrentUser(r)
	if user == nil {
		return web.Abort(http.StatusUnauthorized)
	}

	guides, err := cert.AllowedGuidesForUser(legacyContext(r), tenant.ID, user.ID, user.Role)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"guides": guides})
}

type SyncGuidesInput struct {
	Guias []string `json:"guias"`
}

func (f *SyncGuidesInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Guias, rule.Max(20)),
	)
}

func SyncSpecialtyGuides(r *web.Request) *web.Response {
	tenant, ok := tenancy.FromContext(r)
	if !ok {
		return web.Abort(http.StatusForbidden)
	}
	espID, err := r.PathInt("especialidad")
	if err != nil || espID <= 0 {
		return web.Abort(http.StatusNotFound)
	}

	form, err := r.Validate[SyncGuidesInput]()
	if err != nil {
		return web.Fail(err)
	}

	if err := cert.SyncSpecialtyGuides(legacyContext(r), tenant.ID, espID, form.Guias); err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"synced": true, "especialidad_id": espID})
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

func ListEvaluations(r *web.Request) *web.Response {
	tenant, ok := tenancy.FromContext(r)
	if !ok {
		return web.Abort(http.StatusForbidden)
	}
	guia := r.URL.Query().Get("guia_tipo")
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))

	items, err := cert.ListEvaluations(legacyContext(r), tenant.ID, guia, limit)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"count": len(items), "items": items})
}

func StoreEvaluation(r *web.Request) *web.Response {
	tenant, ok := tenancy.FromContext(r)
	if !ok {
		return web.Abort(http.StatusForbidden)
	}
	user := models.CurrentUser(r)
	if user == nil {
		return web.Abort(http.StatusUnauthorized)
	}

	var in cert.CreateEvaluationInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		return web.JSON(map[string]string{"error": "JSON inválido."}).WithStatus(http.StatusBadRequest)
	}
	if in.PacienteID <= 0 || in.GuiaTipo == "" {
		return web.JSON(map[string]string{"error": "paciente_id y guia_tipo son obligatorios."}).WithStatus(http.StatusUnprocessableEntity)
	}

	ev, err := cert.CreateEvaluation(legacyContext(r), tenant.ID, user.ID, in)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(ev).WithStatus(http.StatusCreated)
}

func SignEvaluation(r *web.Request) *web.Response {
	tenant, ok := tenancy.FromContext(r)
	if !ok {
		return web.Abort(http.StatusForbidden)
	}
	user := models.CurrentUser(r)
	if user == nil {
		return web.Abort(http.StatusUnauthorized)
	}
	evalID, err := r.PathInt("id")
	if err != nil || evalID <= 0 {
		return web.Abort(http.StatusNotFound)
	}

	ev, err := cert.SignEvaluation(legacyContext(r), tenant.ID, user.ID, evalID)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		if errors.Is(err, cert.ErrEvaluationAlreadySigned) || errors.Is(err, cert.ErrEvaluationNotValidated) {
			return web.JSON(map[string]string{"error": err.Error()}).WithStatus(http.StatusConflict)
		}
		return web.Fail(err)
	}
	return web.JSON(ev)
}

type ExportRequest struct {
	GuiaTipo      string            `json:"guia_tipo"`
	Formato       string            `json:"formato"`
	PeriodoInicio string            `json:"periodo_inicio"`
	PeriodoFin    string            `json:"periodo_fin"`
	SucursalID    *int64            `json:"sucursal_id"`
	Records       []cert.DgisRecord `json:"records"`
}

func (f *ExportRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.GuiaTipo, rule.Required),
		rule.Field(&f.Formato, rule.Required),
	)
}

func ExportDgis(r *web.Request) *web.Response {
	form, err := r.Validate[ExportRequest]()
	if err != nil {
		return web.Fail(err)
	}

	// If explicit records are passed, render directly (stateless fast path).
	if len(form.Records) > 0 {
		out, err := cert.RenderDgisBatch(form.GuiaTipo, form.Formato, form.Records)
		if err != nil {
			return web.JSON(map[string]string{"error": err.Error()}).WithStatus(http.StatusUnprocessableEntity)
		}
		return web.JSON(out)
	}

	// Otherwise query validated/signed evaluations and persist batch into salud.dgis_lotes_exportacion.
	tenant, ok := tenancy.FromContext(r)
	if !ok {
		return web.Abort(http.StatusForbidden)
	}
	user := models.CurrentUser(r)
	if user == nil {
		return web.Abort(http.StatusUnauthorized)
	}

	batch, err := cert.GenerateAndPersistBatch(
		legacyContext(r),
		tenant.ID,
		user.ID,
		form.GuiaTipo,
		form.Formato,
		form.PeriodoInicio,
		form.PeriodoFin,
		form.SucursalID,
	)
	if err != nil {
		return web.JSON(map[string]string{"error": err.Error()}).WithStatus(http.StatusUnprocessableEntity)
	}
	return web.JSON(batch).WithStatus(http.StatusCreated)
}

func ListBatches(r *web.Request) *web.Response {
	tenant, ok := tenancy.FromContext(r)
	if !ok {
		return web.Abort(http.StatusForbidden)
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))

	items, err := cert.ListBatches(legacyContext(r), tenant.ID, limit)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"count": len(items), "items": items})
}

func DownloadBatch(r *web.Request) *web.Response {
	tenant, ok := tenancy.FromContext(r)
	if !ok {
		return web.Abort(http.StatusForbidden)
	}
	id, err := r.PathInt("id")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}

	batch, err := cert.DownloadBatch(legacyContext(r), tenant.ID, id)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	return web.JSON(batch)
}

func SearchDgisCatalog(r *web.Request) *web.Response {
	cat := r.PathValue("catalogo")
	q := r.URL.Query().Get("q")
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))

	cacheKey := "dgis:" + cat + ":" + q + ":" + strconv.Itoa(limit)
	if cached, ok := cache.CatalogCache.Get(cacheKey); ok {
		items := cached.([]cert.CatalogEntry)
		return web.JSON(map[string]any{
			"catalog": cat,
			"count":   len(items),
			"items":   items,
		}).WithHeader("X-Cache", "HIT")
	}

	items, err := cert.SearchDgisCatalog(legacyContext(r), cat, q, limit)
	if err != nil {
		return web.JSON(map[string]string{"error": err.Error()}).WithStatus(http.StatusBadRequest)
	}
	cache.CatalogCache.Set(cacheKey, items)

	return web.JSON(map[string]any{
		"catalog": cat,
		"count":   len(items),
		"items":   items,
	}).WithHeader("X-Cache", "MISS")
}

func SearchSatCatalog(r *web.Request) *web.Response {
	cat := r.PathValue("catalogo")
	q := r.URL.Query().Get("q")

	cacheKey := "sat:" + cat + ":" + q
	if cached, ok := cache.CatalogCache.Get(cacheKey); ok {
		items := cached.([]cert.CatalogEntry)
		return web.JSON(map[string]any{
			"catalog": cat,
			"count":   len(items),
			"items":   items,
		}).WithHeader("X-Cache", "HIT")
	}

	items, err := cert.SearchSatCatalog(cat, q)
	if err != nil {
		return web.JSON(map[string]string{"error": err.Error()}).WithStatus(http.StatusBadRequest)
	}
	cache.CatalogCache.Set(cacheKey, items)

	return web.JSON(map[string]any{
		"catalog": cat,
		"count":   len(items),
		"items":   items,
	}).WithHeader("X-Cache", "MISS")
}
