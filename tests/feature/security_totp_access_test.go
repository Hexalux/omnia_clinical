package feature_test

import (
	"net/url"
	"testing"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
	"app/security"
	"app/tests"
)

func TestLicenseAndPermissionEnforcementOnSecurityRoute(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	tenant := models.Tenant{Name: "Clínica Sur", IsActive: true, Estado: "activo"}
	if err := model.Create(ctx, &tenant); err != nil {
		t.Fatalf("create tenant: %v", err)
	}

	hashed, err := hash.Make(ctx, "Secret2026!")
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}

	user := models.User{
		TenantID: &tenant.ID,
		Name:     "Dr. Luis Salas",
		Email:    "luis@clinicasur.mx",
		Role:     "medico",
		Password: hashed,
	}
	if err := model.Create(ctx, &user); err != nil {
		t.Fatalf("create user: %v", err)
	}

	// 1. Neither license nor permission -> 403.
	client.ActingAs(&user).Get("/seguridad").AssertForbidden()

	// 2. Grant permission, but clinic still lacks license -> 403.
	perm := models.UserPermission{UserID: user.ID, Permission: "seguridad.manage"}
	if err := model.Create(ctx, &perm); err != nil {
		t.Fatalf("create permission: %v", err)
	}
	client.ActingAs(&user).Get("/seguridad").AssertForbidden()

	// 3. Grant expired license -> 403.
	expired := time.Now().UTC().Add(-time.Hour)
	lic := models.TenantModule{
		TenantID:  tenant.ID,
		ModuleKey: "seguridad",
		Enabled:   true,
		ExpiresAt: &expired,
	}
	if err := model.Create(ctx, &lic); err != nil {
		t.Fatalf("create expired license: %v", err)
	}
	client.ActingAs(&user).Get("/seguridad").AssertForbidden()

	// 4. Renew license to future -> 200 OK with Inertia Security/Index.
	future := time.Now().UTC().Add(24 * time.Hour)
	lic.ExpiresAt = &future
	if err := model.Save(ctx, &lic); err != nil {
		t.Fatalf("renew license: %v", err)
	}

	client.ActingAs(&user).
		Get("/seguridad").
		AssertOK().
		AssertInertia("Security/Index").
		AssertProp("totpEnabled", false)
}

func TestFullTOTPEnrollmentAndLoginChallengeFlow(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	tenant := models.Tenant{Name: "Hospital Central", IsActive: true, Estado: "activo"}
	if err := model.Create(ctx, &tenant); err != nil {
		t.Fatalf("create tenant: %v", err)
	}

	hashed, err := hash.Make(ctx, "Secret2026!")
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}

	user := models.User{
		TenantID: &tenant.ID,
		Name:     "Dra. Ana Ríos",
		Email:    "ana@hospitalcentral.mx",
		Role:     "admin",
		Password: hashed,
	}
	if err := model.Create(ctx, &user); err != nil {
		t.Fatalf("create user: %v", err)
	}

	if err := model.Create(ctx, &models.TenantModule{TenantID: tenant.ID, ModuleKey: "seguridad", Enabled: true}); err != nil {
		t.Fatalf("create license: %v", err)
	}
	if err := model.Create(ctx, &models.UserPermission{UserID: user.ID, Permission: "seguridad.manage"}); err != nil {
		t.Fatalf("create permission: %v", err)
	}

	// Sign in normally (TOTP not yet enabled).
	client.Post("/login", url.Values{
		"email":    {"ana@hospitalcentral.mx"},
		"password": {"Secret2026!"},
	}).AssertRedirect("/dashboard")

	// Enable TOTP -> generates encrypted secret pending confirmation.
	client.Post("/seguridad/totp/enable", nil).AssertRedirect("/seguridad")

	reloaded, err := model.Find[models.User](ctx, user.ID)
	if err != nil {
		t.Fatalf("reload user: %v", err)
	}
	if reloaded.TOTPSecret == nil || *reloaded.TOTPSecret == "" || reloaded.TOTPConfirmedAt != nil {
		t.Fatalf("expected encrypted pending TOTP secret, got secret=%v confirmed=%v", reloaded.TOTPSecret, reloaded.TOTPConfirmedAt)
	}

	plainSecret, err := crypt.DecryptString(ctx, *reloaded.TOTPSecret)
	if err != nil {
		t.Fatalf("decrypt TOTP secret: %v", err)
	}

	// Wrong confirmation code is rejected.
	client.Post("/seguridad/totp/confirm", url.Values{"code": {"000000"}}).AssertInvalid("code")

	// Valid RFC 6238 code confirms TOTP.
	validCode, err := security.CodeAt(plainSecret, time.Now().UTC())
	if err != nil {
		t.Fatalf("compute TOTP code: %v", err)
	}
	client.Post("/seguridad/totp/confirm", url.Values{"code": {validCode}}).AssertRedirect("/seguridad")

	// Logout and re-login -> must be redirected to 2FA challenge, NOT dashboard.
	client.Post("/logout", nil).AssertRedirect("/login")

	client.Post("/login", url.Values{
		"email":    {"ana@hospitalcentral.mx"},
		"password": {"Secret2026!"},
	}).AssertRedirect("/two-factor-challenge")

	// User is NOT authenticated yet before passing 2FA.
	client.Get("/dashboard").AssertRedirect("/login")
	client.Get("/two-factor-challenge").AssertOK().AssertInertia("Auth/TwoFactorChallenge")

	// Wrong 2FA code fails validation.
	client.Post("/two-factor-challenge", url.Values{"code": {"999999"}}).AssertInvalid("code")

	// Valid 2FA code completes login and grants access to dashboard.
	validCode, err = security.CodeAt(plainSecret, time.Now().UTC())
	if err != nil {
		t.Fatalf("compute TOTP code: %v", err)
	}
	client.Post("/two-factor-challenge", url.Values{"code": {validCode}}).AssertRedirect("/dashboard")
	client.Get("/dashboard").AssertOK().AssertInertia("Dashboard")

	// Disable TOTP clears secret and confirmation.
	client.Delete("/seguridad/totp").AssertRedirect("/seguridad")
	afterDisable, err := model.Find[models.User](ctx, user.ID)
	if err != nil {
		t.Fatalf("reload user after disable: %v", err)
	}
	if afterDisable.HasTOTP() {
		t.Fatalf("expected TOTP to be disabled")
	}
}
