package feature_test

import (
	"net/http"
	"net/url"
	"testing"

	"go.laravel.com/hash"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func newClinicDoctor(t *testing.T, client *laraveltest.Client, email string) {
	t.Helper()
	ctx := client.Context()

	tenant := models.Tenant{Name: "Clínica Sur", IsActive: true, Estado: "activo"}
	if err := model.Create(ctx, &tenant); err != nil {
		t.Fatalf("create tenant: %v", err)
	}
	hashed, err := hash.Make(ctx, "Secret2026!")
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}
	user := models.User{TenantID: &tenant.ID, Name: "Dra. Ana Ruiz", Email: email, Role: "medico", Password: hashed}
	if err := model.Create(ctx, &user); err != nil {
		t.Fatalf("create user: %v", err)
	}
}

// A page saved by another tab, here the super admin panel, no longer ends a
// clinic user's login on a 403 page.
func TestLoginIgnoresSavedPageTheUserCannotOpen(t *testing.T) {
	client := tests.New(t)
	newClinicDoctor(t, client, "ana@clinicasur.mx")

	client.Get("/admin").AssertRedirect("/login")

	client.Post("/login", url.Values{
		"email":    {"ana@clinicasur.mx"},
		"password": {"Secret2026!"},
	}).AssertRedirect("/dashboard")
}

// A saved page the user can open is still where the login returns.
func TestLoginReturnsToSavedPageTheUserCanOpen(t *testing.T) {
	client := tests.New(t)
	newClinicDoctor(t, client, "ana@clinicasur.mx")

	client.Get("/profile").AssertRedirect("/login")

	client.Post("/login", url.Values{
		"email":    {"ana@clinicasur.mx"},
		"password": {"Secret2026!"},
	}).AssertRedirect("/profile")
}

// A page the user has no access to keeps its 403 and renders the Error page,
// which explains it in Spanish and links back home.
func TestForbiddenPageRendersErrorPage(t *testing.T) {
	client := tests.New(t)
	newClinicDoctor(t, client, "ana@clinicasur.mx")

	client.Post("/login", url.Values{
		"email":    {"ana@clinicasur.mx"},
		"password": {"Secret2026!"},
	}).AssertRedirect("/dashboard")

	client.Get("/admin").AssertForbidden().AssertInertia("Error")
	client.WithHeader("Accept", "application/json").Get("/admin").AssertForbidden()
}

// A super admin without a clinic who lands on the clinic dashboard goes to
// the platform indicators, both right after login and from the dashboard.
func TestSuperAdminWithoutClinicLandsOnIndicators(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	hashed, err := hash.Make(ctx, "Secret2026!")
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}
	admin := models.User{Name: "Plataforma", Email: "root@omnia.clinical", Role: "superadmin", Password: hashed}
	if err := model.Create(ctx, &admin); err != nil {
		t.Fatalf("create super admin: %v", err)
	}

	client.Post("/login", url.Values{
		"email":    {"root@omnia.clinical"},
		"password": {"Secret2026!"},
	}).AssertRedirect("/admin/indicadores")

	client.Get("/dashboard").AssertRedirect("/admin/indicadores")
}

// A tab opened before the session changed sends a stale token. The browser is
// sent back to the page with a message instead of the 419 page.
func TestStaleCSRFTokenSendsBrowserBack(t *testing.T) {
	client := tests.New(t)
	newClinicDoctor(t, client, "ana@clinicasur.mx")

	client.Get("/login").AssertOK()

	stale := client.WithoutRedirects().
		WithHeader("Sec-Fetch-Site", "none").
		WithHeader("Referer", "http://localhost/login").
		Post("/login", url.Values{
			"_token":   {"token-de-otra-pestana"},
			"email":    {"ana@clinicasur.mx"},
			"password": {"Secret2026!"},
		})
	stale.AssertStatus(http.StatusSeeOther)
	stale.AssertRedirect("/login")

	client.
		WithHeader("Sec-Fetch-Site", "none").
		WithHeader("Accept", "application/json").
		Post("/login", url.Values{
			"_token":   {"token-de-otra-pestana"},
			"email":    {"ana@clinicasur.mx"},
			"password": {"Secret2026!"},
		}).AssertStatus(419)
}
