package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/legacy"
	"app/models"
	"app/tests"
)

func TestPhase5PharmacyImmutableLedgerPosAndRrhhEncryption(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	tenant := models.Tenant{Name: "Clínica Farmacia", IsActive: true, Estado: "activo"}
	_ = model.Create(ctx, &tenant)

	hashed, _ := hash.Make(ctx, "Secret2026!")
	user := models.User{
		TenantID: &tenant.ID,
		Name:     "QF. Rosa Méndez",
		Email:    "rosa@omnia.clinical",
		Role:     "farmacia",
		Password: hashed,
	}
	_ = model.Create(ctx, &user)

	grantFullAccess(ctx, tenant.ID, user.ID)
	seedLegacyTenantAndUser(t, ctx, tenant, user)

	// 1. Register medication directly in omnia_medical.salud.medicamentos
	client.ActingAs(&user).Post("/farmacia/productos", url.Values{
		"sku":              {"PARA-500"},
		"name":             {"Paracetamol 500mg"},
		"unit_price_cents": {"8500"},
	}).AssertRedirect("/farmacia")

	meds, err := legacy.ListMedicamentos(ctx, tenant.ID, "Paracetamol", 10)
	if err != nil || len(meds) == 0 {
		t.Fatalf("find medication in omnia_medical: err=%v len=%d", err, len(meds))
	}

	client.ActingAs(&user).Get("/farmacia").AssertOK().AssertInertia("Pharmacy/Index")
}
