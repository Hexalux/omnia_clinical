package feature_test

import (
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/legacy"
	"app/models"
	"app/tests"
)

func TestPhase3AgendaCatalogsAndAuditLogs(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	tenant := models.Tenant{Name: "Clínica Agenda", IsActive: true, Estado: "activo"}
	_ = model.Create(ctx, &tenant)

	hashed, _ := hash.Make(ctx, "Secret2026!")
	user := models.User{
		TenantID: &tenant.ID,
		Name:     "Dra. Sofía Ruiz",
		Email:    "sofia@omnia.clinical",
		Role:     "medico",
		Password: hashed,
	}
	_ = model.Create(ctx, &user)

	grantFullAccess(ctx, tenant.ID, user.ID)
	seedLegacyTenantAndUser(t, ctx, tenant, user)

	// Create appointment in omnia_medical.salud.agenda_citas
	client.ActingAs(&user).Post("/agenda", url.Values{
		"patient_name":  {"Juan Pérez"},
		"patient_phone": {"5512345678"},
		"starts_at":     {"2026-12-10T10:00"},
		"duration_min":  {"30"},
		"reason":        {"Consulta general"},
	}).AssertRedirect("/agenda")

	client.ActingAs(&user).Get("/agenda").AssertOK().AssertInertia("Agenda/Index")

	appts, err := legacy.ListAgenda(ctx, tenant.ID, "", 10)
	if err != nil || len(appts) == 0 {
		t.Fatalf("find appointment in omnia_medical: err=%v len=%d", err, len(appts))
	}

	// Confirm appointment
	client.ActingAs(&user).Patch("/agenda/"+strconv.FormatInt(appts[0].ID, 10), url.Values{
		"status": {"confirmed"},
	}).AssertRedirect("/agenda")

	// Add catalog item to omnia_medical.public.articulos_generales
	client.ActingAs(&user).Post("/catalogos", url.Values{
		"category":    {"consulta"},
		"code":        {"CONS-GEN"},
		"name":        {"Consulta Medicina General"},
		"price_cents": {"80000"},
	}).AssertRedirect("/catalogos")

	client.ActingAs(&user).Get("/catalogos").AssertOK().AssertInertia("Catalogs/Index")
}
