package feature_test

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
	"app/tests"
)

func TestPrintingHandlersAndQueueActions(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	tenant := models.Tenant{Name: "Clínica UI Impresión", IsActive: true, Estado: "activo"}
	if err := model.Create(ctx, &tenant); err != nil {
		t.Fatalf("create tenant: %v", err)
	}
	hashed, _ := hash.Make(ctx, "Secret2026!")
	admin := models.User{
		TenantID: &tenant.ID,
		Name:     "Admin Impresión",
		Email:    fmt.Sprintf("admin.print.%d@omnia.mx", time.Now().UnixNano()),
		Role:     "tenant_admin",
		Password: hashed,
	}
	if err := model.Create(ctx, &admin); err != nil {
		t.Fatalf("create admin: %v", err)
	}
	_ = model.Create(ctx, &models.TenantModule{TenantID: tenant.ID, ModuleKey: "integracion", Enabled: true})

	authed := client.ActingAs(&admin)

	// Panel loads cleanly.
	authed.Get("/configuracion/impresion").AssertOK()

	// Create location + printer + test job.
	authed.PostJSON("/configuracion/impresion/ubicaciones", map[string]any{
		"sucursal_id": 1,
		"kind":        "urgencias",
		"name":        "Urgencias Adultos Triage",
	}).AssertRedirect("/configuracion/impresion")

	authed.PostJSON("/configuracion/impresion/impresoras", map[string]any{
		"sucursal_id":     1,
		"name":            "Térmica Urgencias",
		"connection_type": "network",
		"target_address":  "192.168.10.20:9100",
		"paper_format":    "80mm",
		"role":            "ticket",
	}).AssertRedirect("/configuracion/impresion")

	authed.PostJSON("/configuracion/impresion/cola/prueba", map[string]any{
		"sucursal_id": 1,
		"title":       "Prueba UI Urgencias",
	}).AssertRedirect("/configuracion/impresion")

	jobs, err := actions.ListPrintJobs(ctx, tenant.ID, "", 10)
	if err != nil || len(jobs) == 0 {
		t.Fatalf("expected enqueued test job, got %d err=%v", len(jobs), err)
	}
	jobID := jobs[0].ID

	// Cancel and retry through HTTP handlers.
	authed.PostJSON(fmt.Sprintf("/configuracion/impresion/cola/%d/cancelar", jobID), map[string]any{}).
		AssertRedirect("/configuracion/impresion")
	authed.PostJSON(fmt.Sprintf("/configuracion/impresion/cola/%d/reintentar", jobID), map[string]any{}).
		AssertRedirect("/configuracion/impresion")

	// Rotate branch token via JSON endpoint.
	tokRes := authed.PostJSON("/configuracion/impresion/sucursales/1/token", map[string]any{})
	if tokRes.Status != 200 {
		t.Fatalf("expected 200 rotating token, got %d body=%s", tokRes.Status, tokRes.Body)
	}
	var tokPayload struct {
		OK    bool   `json:"ok"`
		Token string `json:"token"`
	}
	if err := json.Unmarshal([]byte(tokRes.Body), &tokPayload); err != nil || !tokPayload.OK || tokPayload.Token == "" {
		t.Fatalf("unexpected token payload: %s err=%v", tokRes.Body, err)
	}
}
