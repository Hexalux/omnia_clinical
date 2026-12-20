package aisettings

import (
	"net/http"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/integrations"
	"app/models"
	"app/security"
	"app/support"
	"app/tenancy"
)

type saveAIRequest struct {
	Provider     string            `json:"provider"`
	Model        string            `json:"model"`
	KeySource    string            `json:"key_source"`
	APIKey       string            `json:"api_key"`
	SystemPrompt string            `json:"system_prompt"`
	Enabled      security.FlexBool `json:"enabled"`
}

func canManageAI(r *web.Request) bool {
	u := models.CurrentUser(r)
	if u == nil {
		return false
	}
	if _, inSupport := support.FromContext(r); inSupport {
		allowed, err := security.HasPermission(r, u, "seguridad.manage")
		return err == nil && allowed
	}
	role := strings.ToLower(strings.TrimSpace(u.Role))
	if role == "superadmin" || role == "super_admin" || role == "tenant_admin" || role == "admin" {
		return true
	}
	allowed, err := security.HasPermission(r, u, "seguridad.manage")
	return err == nil && allowed
}

func Index(r *web.Request) *web.Response {
	if !canManageAI(r) {
		return web.Abort(http.StatusForbidden)
	}
	tenant, ok := tenancy.FromContext(r)
	if !ok {
		return web.Abort(http.StatusForbidden)
	}
	settings, _ := actions.GetTenantAISettings(r, tenant.ID)

	platformAvailable := map[string]bool{
		"GEMINI":    integrations.GetPlatformSetting(r, "PLATFORM_GEMINI_API_KEY") != "",
		"ANTHROPIC": integrations.GetPlatformSetting(r, "PLATFORM_ANTHROPIC_API_KEY") != "",
		"OPENAI":    integrations.GetPlatformSetting(r, "PLATFORM_OPENAI_API_KEY") != "",
	}

	return inertia.Render("Settings/AIProviders", inertia.Props{
		"settings":           settings,
		"catalog":            actions.AIModelCatalog,
		"platform_available": platformAvailable,
		"default_prompt":     actions.DefaultMedicalReceptionSystemPrompt,
	})
}

func Store(r *web.Request) *web.Response {
	if !canManageAI(r) {
		return web.Abort(http.StatusForbidden)
	}
	tenant, ok := tenancy.FromContext(r)
	if !ok {
		return web.Abort(http.StatusForbidden)
	}
	form, err := r.Bind[saveAIRequest]()
	if err != nil {
		return web.Fail(err)
	}
	saved, err := actions.SaveTenantAISettings(r, actions.SaveTenantAISettingsInput{
		TenantID:     tenant.ID,
		Provider:     form.Provider,
		Model:        form.Model,
		KeySource:    form.KeySource,
		APIKey:       form.APIKey,
		SystemPrompt: form.SystemPrompt,
		Enabled:      bool(form.Enabled),
	})
	if err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Invalid("model", err.Error())
	}
	_ = security.RecordAudit(r, "ai.settings_saved", "public.tenant_ai_settings", saved.ID, map[string]any{
		"tenant_id":  tenant.ID,
		"provider":   saved.Provider,
		"model":      saved.Model,
		"key_source": saved.KeySource,
		"enabled":    saved.Enabled,
	})
	inertia.Flash(r, "toast", "Motor de IA actualizado correctamente.")
	return web.Redirect("/configuracion/ia")
}

func SuggestReply(r *web.Request) *web.Response {
	tenant, ok := tenancy.FromContext(r)
	if !ok {
		return web.Abort(http.StatusForbidden)
	}
	convID, err := r.PathInt("id")
	if err != nil || convID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	msgs, _ := actions.ListConversationMessages(r, tenant.ID, convID, 20)
	lastInbound := ""
	for i := len(msgs) - 1; i >= 0; i-- {
		if msgs[i].Direction == "inbound" {
			lastInbound = msgs[i].Body
			break
		}
	}
	if lastInbound == "" {
		return web.JSON(map[string]string{"error": "No hay mensaje entrante del paciente para sugerir respuesta."}).WithStatus(http.StatusUnprocessableEntity)
	}
	res, err := actions.GenerateAssistantReply(r, tenant.ID, lastInbound)
	if err != nil {
		return web.JSON(map[string]string{"error": err.Error()}).WithStatus(http.StatusUnprocessableEntity)
	}
	return web.JSON(res)
}
