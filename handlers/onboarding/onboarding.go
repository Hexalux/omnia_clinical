package onboarding

import (
	"net/http"
	"strings"

	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/security"
)

type updateOnboardingRequest struct {
	TourKey     string `json:"tour_key"`
	Action      string `json:"action"`
	CurrentStep int    `json:"current_step"`
}

func Update(r *web.Request) *web.Response {
	u := models.CurrentUser(r)
	if u == nil {
		return web.Abort(http.StatusUnauthorized)
	}
	if !actions.IsTenantAdminRole(u.Role) {
		return web.JSON(map[string]string{
			"error": "El tour guiado de administración está disponible solo para titulares y administradores de clínica.",
		}).WithStatus(http.StatusForbidden)
	}
	if u.TenantID == nil || *u.TenantID <= 0 {
		return web.JSON(map[string]string{
			"error": "No hay una clínica activa asociada a tu cuenta.",
		}).WithStatus(http.StatusForbidden)
	}

	form, err := r.Bind[updateOnboardingRequest]()
	if err != nil {
		return web.JSON(map[string]string{"error": "Solicitud de onboarding inválida."}).WithStatus(http.StatusUnprocessableEntity)
	}

	tourKey := strings.TrimSpace(form.TourKey)
	if tourKey == "" {
		tourKey = actions.TenantAdminTourKey
	}
	if !actions.IsValidOnboardingTourKey(tourKey) {
		return web.JSON(map[string]string{"error": "Tour de onboarding no reconocido."}).WithStatus(http.StatusUnprocessableEntity)
	}

	action := strings.ToLower(strings.TrimSpace(form.Action))
	switch action {
	case "progress", "complete", "dismiss", "restart":
	default:
		return web.JSON(map[string]string{"error": "Acción de onboarding inválida."}).WithStatus(http.StatusUnprocessableEntity)
	}

	state, err := actions.UpsertUserOnboardingState(r, u.ID, *u.TenantID, tourKey, action, form.CurrentStep)
	if err != nil {
		return web.JSON(map[string]string{"error": "No fue posible guardar el estado del recorrido."}).WithStatus(http.StatusInternalServerError)
	}

	if action != "progress" {
		_ = security.RecordAudit(r, "onboarding."+action, "public.user_onboarding_states", u.ID, map[string]any{
			"tenant_id":    *u.TenantID,
			"tour_key":     tourKey,
			"current_step": state.CurrentStep,
		})
	}

	return web.JSON(map[string]any{
		"ok":    true,
		"state": state,
	})
}
