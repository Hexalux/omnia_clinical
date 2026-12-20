package feature_test

import (
	"encoding/json"
	"testing"

	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
	"app/tests"
)

func TestTenantAdminOnboardingTourLifecycle(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	tenant := models.Tenant{Name: "Clínica Onboarding Test", IsActive: true, Estado: "activo"}
	if err := model.Create(ctx, &tenant); err != nil {
		t.Fatalf("create tenant: %v", err)
	}
	hashed, _ := hash.Make(ctx, "Secret2026!")

	admin := models.User{
		TenantID: &tenant.ID,
		Name:     "Titular Onboarding",
		Email:    "titular.onboarding@omnia.mx",
		Role:     "tenant_admin",
		Password: hashed,
	}
	if err := model.Create(ctx, &admin); err != nil {
		t.Fatalf("create admin: %v", err)
	}

	medico := models.User{
		TenantID: &tenant.ID,
		Name:     "Dr. Onboarding",
		Email:    "medico.onboarding@omnia.mx",
		Role:     "medico",
		Password: hashed,
	}
	if err := model.Create(ctx, &medico); err != nil {
		t.Fatalf("create medico: %v", err)
	}

	// Default state auto-starts for a fresh tenant_admin.
	initial, err := actions.GetUserOnboardingState(ctx, admin.ID, tenant.ID, actions.TenantAdminTourKey)
	if err != nil || !initial.ShouldAutoStart || initial.CurrentStep != 0 {
		t.Fatalf("expected initial auto-start state, got %+v err=%v", initial, err)
	}

	// Non-admin role is forbidden.
	medicoRes := client.ActingAs(&medico).PostJSON("/onboarding/estado", map[string]any{
		"tour_key":     actions.TenantAdminTourKey,
		"action":       "progress",
		"current_step": 1,
	})
	if medicoRes.Status != 403 {
		t.Fatalf("expected 403 for medico, got %d body=%s", medicoRes.Status, medicoRes.Body)
	}

	authed := client.ActingAs(&admin)

	// Invalid action returns 422.
	badRes := authed.PostJSON("/onboarding/estado", map[string]any{
		"tour_key": actions.TenantAdminTourKey,
		"action":   "unknown",
	})
	if badRes.Status != 422 {
		t.Fatalf("expected 422 for invalid action, got %d", badRes.Status)
	}

	// Invalid tour key returns 422.
	badKeyRes := authed.PostJSON("/onboarding/estado", map[string]any{
		"tour_key": "other_tour_v1",
		"action":   "progress",
	})
	if badKeyRes.Status != 422 {
		t.Fatalf("expected 422 for invalid tour_key, got %d", badKeyRes.Status)
	}

	decodeState := func(body string) actions.OnboardingState {
		t.Helper()
		var payload struct {
			OK    bool                    `json:"ok"`
			State actions.OnboardingState `json:"state"`
		}
		if err := json.Unmarshal([]byte(body), &payload); err != nil {
			t.Fatalf("decode response JSON: %v body=%s", err, body)
		}
		if !payload.OK {
			t.Fatalf("expected ok=true, got body=%s", body)
		}
		return payload.State
	}

	// Progress persists current step while staying auto-start eligible.
	progRes := authed.PostJSON("/onboarding/estado", map[string]any{
		"tour_key":     actions.TenantAdminTourKey,
		"action":       "progress",
		"current_step": 3,
	})
	if progRes.Status != 200 {
		t.Fatalf("expected 200 for progress, got %d body=%s", progRes.Status, progRes.Body)
	}
	progState := decodeState(progRes.Body)
	if progState.CurrentStep != 3 || !progState.ShouldAutoStart {
		t.Fatalf("unexpected progress state: %+v", progState)
	}

	// Dismiss stops auto-start.
	dismissRes := authed.PostJSON("/onboarding/estado", map[string]any{
		"tour_key":     actions.TenantAdminTourKey,
		"action":       "dismiss",
		"current_step": 3,
	})
	if dismissRes.Status != 200 {
		t.Fatalf("expected 200 for dismiss, got %d body=%s", dismissRes.Status, dismissRes.Body)
	}
	dismissState := decodeState(dismissRes.Body)
	if dismissState.ShouldAutoStart || dismissState.DismissedAt == nil {
		t.Fatalf("unexpected dismiss state: %+v", dismissState)
	}

	// Restart resets progress and re-enables auto-start.
	restartRes := authed.PostJSON("/onboarding/estado", map[string]any{
		"tour_key": actions.TenantAdminTourKey,
		"action":   "restart",
	})
	if restartRes.Status != 200 {
		t.Fatalf("expected 200 for restart, got %d body=%s", restartRes.Status, restartRes.Body)
	}
	restartState := decodeState(restartRes.Body)
	if restartState.CurrentStep != 0 || !restartState.ShouldAutoStart || restartState.DismissedAt != nil || restartState.CompletedAt != nil {
		t.Fatalf("unexpected restart state: %+v", restartState)
	}

	// Complete marks finished and disables auto-start.
	completeRes := authed.PostJSON("/onboarding/estado", map[string]any{
		"tour_key":     actions.TenantAdminTourKey,
		"action":       "complete",
		"current_step": 7,
	})
	if completeRes.Status != 200 {
		t.Fatalf("expected 200 for complete, got %d body=%s", completeRes.Status, completeRes.Body)
	}
	completeState := decodeState(completeRes.Body)
	if completeState.ShouldAutoStart || completeState.CompletedAt == nil || completeState.CurrentStep != 7 {
		t.Fatalf("unexpected complete state: %+v", completeState)
	}
}
