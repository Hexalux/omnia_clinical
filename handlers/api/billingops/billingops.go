package billingops

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"strconv"

	"go.laravel.com/web"

	"app/billing"
	"app/clinicalpdf"
	"app/legacy"
	"app/tenancy"
)

func Comprobantes(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	items, err := legacy.ListFacturacionComprobantes(r, tenant.ID, limit)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"count": len(items), "items": items})
}

func CSDs(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	items, err := legacy.ListFacturacionCSDSafe(r, tenant.ID)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"count": len(items), "items": items})
}

func TimbrarPAC(r *web.Request) *web.Response {
	var in billing.StampRequest
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		res := web.JSON(map[string]string{"error": "payload JSON inválido"})
		res.Status = http.StatusUnprocessableEntity
		return res
	}
	pac := billing.NewPACClientFromEnv()
	out, err := pac.Stamp(r, in)
	if err != nil {
		res := web.JSON(map[string]string{"error": err.Error()})
		res.Status = http.StatusUnprocessableEntity
		return res
	}
	return web.JSON(out)
}

func CancelarPAC(r *web.Request) *web.Response {
	var in billing.CancelRequest
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		res := web.JSON(map[string]string{"error": "payload JSON inválido"})
		res.Status = http.StatusUnprocessableEntity
		return res
	}
	pac := billing.NewPACClientFromEnv()
	out, err := pac.Cancel(r, in)
	if err != nil {
		res := web.JSON(map[string]string{"error": err.Error()})
		res.Status = http.StatusUnprocessableEntity
		return res
	}
	return web.JSON(out)
}

func RenderClinicalDocument(r *web.Request) *web.Response {
	var doc clinicalpdf.ClinicalDocument
	if err := json.NewDecoder(r.Body).Decode(&doc); err != nil {
		res := web.JSON(map[string]string{"error": "payload JSON inválido"})
		res.Status = http.StatusUnprocessableEntity
		return res
	}
	content, contentType, engine, err := clinicalpdf.RenderOutput(r, doc)
	if err != nil {
		res := web.JSON(map[string]string{"error": err.Error()})
		res.Status = http.StatusUnprocessableEntity
		return res
	}
	return web.JSON(map[string]any{
		"engine":         engine,
		"content_type":   contentType,
		"size_bytes":     len(content),
		"content_base64": base64.StdEncoding.EncodeToString(content),
	})
}
