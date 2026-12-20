package printagent

import (
	"net/http"
	"strings"

	"go.laravel.com/web"

	"app/actions"
	"app/integrations"
)

func extractToken(r *web.Request) string {
	if tok := strings.TrimSpace(r.Header.Get("X-Print-Agent-Token")); tok != "" {
		return tok
	}
	auth := strings.TrimSpace(r.Header.Get("Authorization"))
	if strings.HasPrefix(strings.ToLower(auth), "bearer ") {
		return strings.TrimSpace(auth[7:])
	}
	return ""
}

type heartbeatRequest struct {
	InstallationID string `json:"installation_id"`
	Name           string `json:"name"`
	Platform       string `json:"platform"`
	Version        string `json:"version"`
	InstallType    string `json:"install_type"`
	Capabilities   any    `json:"capabilities"`
}

func Heartbeat(r *web.Request) *web.Response {
	tenantID, sucursalID, ok := actions.ResolvePrintAgentKey(r, extractToken(r))
	if !ok {
		return web.JSON(map[string]string{"error": "Token de agente inválido o revocado."}).WithStatus(http.StatusUnauthorized)
	}
	form, err := r.Bind[heartbeatRequest]()
	if err != nil {
		return web.JSON(map[string]string{"error": "Payload de latido inválido."}).WithStatus(http.StatusUnprocessableEntity)
	}
	agent, err := actions.RecordAgentHeartbeat(
		r, tenantID, sucursalID,
		form.InstallationID, form.Name, form.Platform, form.Version, form.InstallType, form.Capabilities,
	)
	if err != nil {
		return web.JSON(map[string]string{"error": err.Error()}).WithStatus(http.StatusUnprocessableEntity)
	}
	latest := integrations.GetPlatformSetting(r, "PRINT_AGENT_LATEST_VERSION")
	downloadURL := integrations.GetPlatformSetting(r, "PRINT_AGENT_WINDOWS_URL")
	cleanLatest := strings.TrimPrefix(strings.TrimSpace(latest), "v")
	cleanCur := strings.TrimPrefix(strings.TrimSpace(agent.Version), "v")
	updateAvailable := cleanLatest != "" && cleanCur != cleanLatest

	return web.JSON(map[string]any{
		"ok":               true,
		"agent_id":         agent.ID,
		"tenant_id":        tenantID,
		"sucursal_id":      sucursalID,
		"latest_version":   latest,
		"update_available": updateAvailable,
		"download_url":     downloadURL,
		"revoked":          agent.RevokedAt != nil,
	})
}

type claimRequest struct {
	InstallationID string `json:"installation_id"`
	Name           string `json:"name"`
	Version        string `json:"version"`
}

func ClaimJob(r *web.Request) *web.Response {
	tenantID, sucursalID, ok := actions.ResolvePrintAgentKey(r, extractToken(r))
	if !ok {
		return web.JSON(map[string]string{"error": "Token de agente inválido."}).WithStatus(http.StatusUnauthorized)
	}
	form, err := r.Bind[claimRequest]()
	if err != nil {
		return web.JSON(map[string]string{"error": "Solicitud inválida."}).WithStatus(http.StatusUnprocessableEntity)
	}
	agent, err := actions.RecordAgentHeartbeat(r, tenantID, sucursalID, form.InstallationID, form.Name, "windows", form.Version, "windows-exe", nil)
	if err != nil {
		return web.JSON(map[string]string{"error": err.Error()}).WithStatus(http.StatusUnprocessableEntity)
	}
	if agent.RevokedAt != nil {
		return web.JSON(map[string]string{"error": "Este equipo fue revocado."}).WithStatus(http.StatusForbidden)
	}
	job, err := actions.ClaimNextPrintJob(r, tenantID, sucursalID, agent.ID)
	if err != nil {
		return web.JSON(map[string]string{"error": err.Error()}).WithStatus(http.StatusInternalServerError)
	}
	return web.JSON(map[string]any{
		"ok":  true,
		"job": job,
	})
}

type ackRequest struct {
	AgentID int64  `json:"agent_id"`
	OK      bool   `json:"ok"`
	Error   string `json:"error"`
}

func AckJob(r *web.Request) *web.Response {
	tenantID, _, ok := actions.ResolvePrintAgentKey(r, extractToken(r))
	if !ok {
		return web.JSON(map[string]string{"error": "Token de agente inválido."}).WithStatus(http.StatusUnauthorized)
	}
	jobID, err := r.PathInt("id")
	if err != nil || jobID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Bind[ackRequest]()
	if err != nil {
		return web.JSON(map[string]string{"error": "Payload de confirmación inválido."}).WithStatus(http.StatusUnprocessableEntity)
	}
	if err := actions.AckPrintJob(r, tenantID, jobID, form.AgentID, form.OK, form.Error); err != nil {
		return web.JSON(map[string]string{"error": err.Error()}).WithStatus(http.StatusInternalServerError)
	}
	return web.JSON(map[string]bool{"ok": true})
}
