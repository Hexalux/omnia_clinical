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

func TestPhase5PharmacyImmutableLedgerPosAndRrhhEncryption(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	tenant := models.Tenant{Name: "Farmacia Omnia", IsActive: true, Estado: "activo"}
	if err := model.Create(ctx, &tenant); err != nil {
		t.Fatalf("create tenant: %v", err)
	}

	hashed, _ := hash.Make(ctx, "Secret2026!")
	user := models.User{
		TenantID: &tenant.ID,
		Name:     "QF. Rosa Méndez",
		Email:    "rosa@omnia.clinical",
		Role:     "farmacia",
		Password: hashed,
	}
	if err := model.Create(ctx, &user); err != nil {
		t.Fatalf("create user: %v", err)
	}

	_ = model.Create(ctx, &models.TenantModule{TenantID: tenant.ID, ModuleKey: "farmacia", Enabled: true})
	_ = model.Create(ctx, &models.UserPermission{UserID: user.ID, Permission: "farmacia.read"})
	_ = model.Create(ctx, &models.UserPermission{UserID: user.ID, Permission: "farmacia.write"})

	// 1. Register medication
	client.ActingAs(&user).Post("/farmacia/productos", url.Values{
		"sku":              {"PARA-500"},
		"name":             {"Paracetamol 500mg"},
		"unit_price_cents": {"8500"},
	}).AssertRedirect("/farmacia")

	item, err := model.Query[models.PharmacyItem]().WhereEq("tenant_id", tenant.ID).First(ctx)
	if err != nil {
		t.Fatalf("find pharmacy item: %v", err)
	}

	// 2. Append entrada (+20), dispensacion (-5) -> balance 15; attempt -30 -> rejected (no negative stock).
	client.ActingAs(&user).Post("/farmacia/movimientos", url.Values{
		"item_id":       {strconv.FormatInt(item.ID, 10)},
		"movement_type": {"entrada"},
		"quantity":      {"20"},
		"reference":     {"FAC-100"},
	}).AssertRedirect("/farmacia")

	client.ActingAs(&user).Post("/farmacia/movimientos", url.Values{
		"item_id":       {strconv.FormatInt(item.ID, 10)},
		"movement_type": {"dispensacion"},
		"quantity":      {"5"},
		"reference":     {"REC-201"},
	}).AssertRedirect("/farmacia")

	client.ActingAs(&user).Post("/farmacia/movimientos", url.Values{
		"item_id":       {strconv.FormatInt(item.ID, 10)},
		"movement_type": {"dispensacion"},
		"quantity":      {"30"},
	}).AssertInvalid("quantity")

	entries, err := model.Query[models.PharmacyLedger]().WhereEq("tenant_id", tenant.ID).OrderBy("id").Get(ctx)
	if err != nil || len(entries) != 2 || entries[1].BalanceAfter != 15 {
		t.Fatalf("expected 2 ledger entries with balance 15, got len=%d (err=%v)", len(entries), err)
	}

	// 3. POS Sale
	client.ActingAs(&user).Post("/farmacia/pos", url.Values{
		"patient_name":   {"Pedro Gómez"},
		"payment_method": {"tarjeta"},
		"subtotal_cents": {"10000"},
		"tax_cents":      {"1600"},
	}).AssertRedirect("/farmacia")

	sale, err := model.Query[models.POSSale]().WhereEq("tenant_id", tenant.ID).First(ctx)
	if err != nil || sale.TotalCents != 11600 {
		t.Fatalf("expected POS total 11600, got %+v (err=%v)", sale, err)
	}

	// 4. RRHH Employee with encrypted RFC & NSS (never exposed in Inertia page)
	client.ActingAs(&user).Post("/farmacia/personal", url.Values{
		"full_name":          {"Enf. Laura Torres"},
		"role_title":         {"Enfermería"},
		"rfc":                {"TOLX880512ABC"},
		"nss":                {"12345678901"},
		"daily_salary_cents": {"75000"},
	}).AssertRedirect("/farmacia")

	client.ActingAs(&user).Get("/farmacia").
		AssertOK().
		AssertInertia("Pharmacy/Index").
		AssertDontSee("TOLX880512ABC").
		AssertDontSee("12345678901")
}
