package health

import (
	"net/http"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/docs"
	"app/legacy"
	"app/observability"
	"app/version"
)

func Healthz(*web.Request) *web.Response {
	return web.JSON(map[string]any{
		"status":         "ok",
		"version":        version.Version,
		"commit":         version.Commit,
		"uptime_seconds": int64(time.Since(observability.StartedAt).Seconds()),
		"timestamp":      time.Now().UTC().Format(time.RFC3339),
	})
}

func Readyz(r *web.Request) *web.Response {
	type one struct {
		OK int `db:"ok"`
	}
	type roleRow struct {
		Role string `db:"role"`
	}

	checks := map[string]any{}
	healthy := true

	if _, err := db.SelectOne[one](r, "select 1 as ok"); err != nil {
		checks["db_default"] = err.Error()
		healthy = false
	} else {
		checks["db_default"] = "ok"
	}

	if _, err := db.SelectOne[one](legacy.Conn(r), "select 1 as ok"); err != nil {
		checks["db_legacy_omnia"] = err.Error()
		healthy = false
	} else {
		checks["db_legacy_omnia"] = "ok"
	}

	if row, err := db.SelectOne[roleRow](legacy.TenantConn(r), "select current_user::text as role"); err != nil {
		checks["db_legacy_rls"] = err.Error()
		healthy = false
	} else {
		checks["db_legacy_rls"] = map[string]any{"status": "ok", "role": row.Role}
	}

	status := http.StatusOK
	label := "ready"
	if !healthy {
		status = http.StatusServiceUnavailable
		label = "degraded"
	}
	res := web.JSON(map[string]any{
		"status": label,
		"checks": checks,
	})
	res.Status = status
	return res
}

func Metrics(*web.Request) *web.Response {
	return web.Text(observability.RenderPrometheus()).WithHeader("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
}

func OpenAPI(*web.Request) *web.Response {
	return web.Text(string(docs.OpenAPISpec)).WithHeader("Content-Type", "application/yaml; charset=utf-8")
}
