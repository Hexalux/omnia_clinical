package syncops

import (
	"encoding/json"
	"net/http"
	"strconv"

	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/tenancy"
)

type pushBody struct {
	Mutations []actions.SyncMutation `json:"mutations"`
}

func Push(r *web.Request) *web.Response {
	tenant, ok := tenancy.FromContext(r)
	if !ok || tenant.ID <= 0 {
		return web.Abort(http.StatusForbidden)
	}
	user := models.CurrentUser(r)
	if user == nil {
		return web.Abort(http.StatusUnauthorized)
	}
	r.Body = http.MaxBytesReader(nil, r.Body, 2*1024*1024)
	defer r.Body.Close()

	var body pushBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		return web.JSON(map[string]any{"error": "Cuerpo JSON invalido (maximo 2 MB)."}).WithStatus(http.StatusBadRequest)
	}
	results, err := actions.ApplySyncBatch(r, tenant.ID, user.ID, body.Mutations)
	if err != nil {
		return web.JSON(map[string]any{"error": err.Error()}).WithStatus(http.StatusUnprocessableEntity)
	}
	return web.JSON(map[string]any{
		"results": results,
		"count":   len(results),
	})
}

func Pull(r *web.Request) *web.Response {
	tenant, ok := tenancy.FromContext(r)
	if !ok || tenant.ID <= 0 {
		return web.Abort(http.StatusForbidden)
	}
	since, _ := strconv.ParseInt(r.URL.Query().Get("since"), 10, 64)
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	deltas, err := actions.ListSyncDeltas(r, tenant.ID, since, limit)
	if err != nil {
		return web.Fail(err)
	}
	nextCursor := since
	if len(deltas) > 0 {
		nextCursor = deltas[len(deltas)-1].ID
	}
	return web.JSON(map[string]any{
		"deltas":      deltas,
		"next_cursor": nextCursor,
	})
}

func Status(r *web.Request) *web.Response {
	tenant, ok := tenancy.FromContext(r)
	if !ok || tenant.ID <= 0 {
		return web.Abort(http.StatusForbidden)
	}
	summary, err := actions.GetSyncStatus(r, tenant.ID)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(summary)
}
