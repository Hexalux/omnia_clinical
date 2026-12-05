package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestGuestCannotAccessDashboard(t *testing.T) {
	client := tests.New(t)

	client.Get("/dashboard").AssertRedirect("/login")
}

func TestUserWithActiveTenantCanLoginAccessDashboardAndLogout(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	tenant := models.Tenant{
		Name:     "Clínica Norte",
		IsActive: true,
		Estado:   "activo",
	}
	if err := model.Create(ctx, &tenant); err != nil {
		t.Fatalf("create tenant: %v", err)
	}

	hashed, err := hash.Make(ctx, "Secret2026!")
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}

	user := models.User{
		TenantID: &tenant.ID,
		Name:     "Dr. Carlos Vega",
		Email:    "carlos@clinicanorte.mx",
		Role:     "medico",
		Password: hashed,
	}
	if err := model.Create(ctx, &user); err != nil {
		t.Fatalf("create user: %v", err)
	}

	// Wrong password fails validation on email.
	client.Post("/login", url.Values{
		"email":    {"carlos@clinicanorte.mx"},
		"password": {"wrong-password"},
	}).AssertInvalid("email")

	// Valid login redirects to dashboard.
	client.Post("/login", url.Values{
		"email":    {"CARLOS@clinicanorte.mx"},
		"password": {"Secret2026!"},
	}).AssertRedirect("/dashboard")

	// Dashboard renders with active tenant and RLS enabled.
	client.Get("/dashboard").
		AssertOK().
		AssertInertia("Dashboard").
		AssertProp("rlsActive", true).
		AssertProp("tenant.name", "Clínica Norte").
		AssertProp("auth.user.email", "carlos@clinicanorte.mx")

	// Logout clears session and redirects to login.
	client.Post("/logout", nil).AssertRedirect("/login")
	client.Get("/dashboard").AssertRedirect("/login")
}

func TestUserWithoutTenantIsDeniedOnDashboard(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	hashed, err := hash.Make(ctx, "Secret2026!")
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}

	user := models.User{
		TenantID: nil,
		Name:     "Usuario Sin Clínica",
		Email:    "notenant@omnia.clinical",
		Role:     "medico",
		Password: hashed,
	}
	if err := model.Create(ctx, &user); err != nil {
		t.Fatalf("create user: %v", err)
	}

	client.ActingAs(&user).Get("/dashboard").AssertForbidden()
}

func TestUserWithDisabledTenantIsDeniedOnDashboard(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	tenant := models.Tenant{
		Name:     "Clínica Suspendida",
		IsActive: false,
		Estado:   "deshabilitado",
	}
	if err := model.Create(ctx, &tenant); err != nil {
		t.Fatalf("create tenant: %v", err)
	}

	hashed, err := hash.Make(ctx, "Secret2026!")
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}

	user := models.User{
		TenantID: &tenant.ID,
		Name:     "Dra. Inactiva",
		Email:    "disabled@omnia.clinical",
		Role:     "medico",
		Password: hashed,
	}
	if err := model.Create(ctx, &user); err != nil {
		t.Fatalf("create user: %v", err)
	}

	client.ActingAs(&user).Get("/dashboard").AssertForbidden()
}
