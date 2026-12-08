package feature_test

import (
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestPhase3AgendaCatalogsAndAuditLogs(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	tenant := models.Tenant{Name: "Clínica Agenda", IsActive: true, Estado: "activo"}
	if err := model.Create(ctx, &tenant); err != nil {
		t.Fatalf("create tenant: %v", err)
	}

	hashed, _ := hash.Make(ctx, "Secret2026!")
	user := models.User{
		TenantID: &tenant.ID,
		Name:     "Dra. Sofía Ruiz",
		Email:    "sofia@omnia.clinical",
		Role:     "medico",
		Password: hashed,
	}
	if err := model.Create(ctx, &user); err != nil {
		t.Fatalf("create user: %v", err)
	}

	_ = model.Create(ctx, &models.TenantModule{TenantID: tenant.ID, ModuleKey: "agenda", Enabled: true})
	_ = model.Create(ctx, &models.UserPermission{UserID: user.ID, Permission: "agenda.read"})
	_ = model.Create(ctx, &models.UserPermission{UserID: user.ID, Permission: "agenda.write"})

	// Create appointment
	client.ActingAs(&user).Post("/agenda", url.Values{
		"patient_name":  {"Juan Pérez"},
		"patient_phone": {"5512345678"},
		"starts_at":     {"2026-12-10T10:00"},
		"duration_min":  {"30"},
		"reason":        {"Consulta general"},
	}).AssertRedirect("/agenda")

	client.ActingAs(&user).Get("/agenda").AssertOK().AssertInertia("Agenda/Index")

	appt, err := model.Query[models.Appointment]().WhereEq("tenant_id", tenant.ID).First(ctx)
	if err != nil {
		t.Fatalf("find appointment: %v", err)
	}

	// Confirm appointment
	client.ActingAs(&user).Patch("/agenda/"+strconv.FormatInt(appt.ID, 10), url.Values{
		"status": {"confirmed"},
	}).AssertRedirect("/agenda")

	updated, err := model.Find[models.Appointment](ctx, appt.ID)
	if err != nil || updated.Status != "confirmed" {
		t.Fatalf("expected confirmed status, got %q (err=%v)", updated.Status, err)
	}

	// Create catalog item
	client.ActingAs(&user).Post("/catalogos", url.Values{
		"category":    {"consulta"},
		"code":        {"CONS-01"},
		"name":        {"Consulta General"},
		"price_cents": {"65000"},
	}).AssertRedirect("/catalogos")

	client.ActingAs(&user).Get("/catalogos").AssertOK().AssertInertia("Catalogs/Index")

	// Verify audit logs were recorded for all 3 operations
	logs, err := model.Query[models.AuditLog]().WhereEq("tenant_id", tenant.ID).Get(ctx)
	if err != nil {
		t.Fatalf("query audit logs: %v", err)
	}
	if len(logs) < 3 {
		t.Fatalf("expected at least 3 audit log entries, got %d", len(logs))
	}
}
