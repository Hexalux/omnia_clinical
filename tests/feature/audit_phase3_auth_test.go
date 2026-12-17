package feature_test

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/handlers/activations"
	"app/mails"
	"app/models"
	"app/tests"
)

func TestPhase3PasswordResetAndThrottle(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)

	tenant := models.Tenant{Name: "Clínica Reset", IsActive: true, Estado: "activo"}
	if err := model.Create(client.Context(), &tenant); err != nil {
		t.Fatal(err)
	}
	user := client.Create(factories.User)
	_ = model.Update(client.Context(), &user, db.Values{"tenant_id": tenant.ID})

	client.Get("/forgot-password").AssertStatus(http.StatusOK)

	client.Post("/forgot-password", url.Values{"email": {user.Email}}).AssertRedirect("/forgot-password")

	sent := emails.Queued[mails.ResetPasswordNotification]()
	if len(sent) != 1 {
		t.Fatalf("queued %d ResetPasswordNotification emails, want 1", len(sent))
	}
	link, err := url.Parse(sent[0].Mailable.URL)
	if err != nil {
		t.Fatalf("invalid reset url %q: %v", sent[0].Mailable.URL, err)
	}
	token := strings.TrimPrefix(link.Path, "/reset-password/")

	client.Get(link.RequestURI()).AssertStatus(http.StatusOK)

	client.Post("/reset-password", url.Values{
		"token":                 {token},
		"email":                 {user.Email},
		"password":              {"NuevaClave#2026"},
		"password_confirmation": {"NuevaClave#2026"},
	}).AssertRedirect("/login")

	reloaded, err := model.Find[models.User](client.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !hash.Check("NuevaClave#2026", reloaded.Password) {
		t.Fatalf("expected password to be updated after reset")
	}

	// Throttling: 6 requests per minute allowed, 7th returns 429
	got429 := false
	for i := 0; i < 8; i++ {
		resp := client.Post("/forgot-password", url.Values{"email": {"nobody@example.com"}})
		if resp.Status == http.StatusTooManyRequests {
			got429 = true
			if resp.Header.Get("Retry-After") == "" {
				t.Errorf("expected Retry-After header on 429 response")
			}
			break
		}
	}
	if !got429 {
		t.Errorf("expected throttling 429 on POST /forgot-password")
	}
}

func TestPhase3TenantActivationAndThrottle(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)

	tenant := models.Tenant{Name: "Clínica Pendiente", IsActive: false, Estado: "pendiente"}
	if err := model.Create(client.Context(), &tenant); err != nil {
		t.Fatal(err)
	}
	user := client.Create(factories.User)
	_ = model.Update(client.Context(), &user, db.Values{
		"tenant_id":                tenant.ID,
		"email_verified_at":        nil,
		"password_change_required": true,
	})
	user, _ = model.Find[models.User](client.Context(), user.ID)

	rawToken, err := activations.IssueToken(client.Context(), &user, tenant.Name)
	if err != nil {
		t.Fatalf("IssueToken failed: %v", err)
	}

	sent := emails.Queued[mails.TenantAdminInvitation]()
	if len(sent) != 1 {
		t.Fatalf("queued %d TenantAdminInvitation emails, want 1", len(sent))
	}

	client.Get("/activar-cuenta/" + rawToken + "?email=" + url.QueryEscape(user.Email)).AssertStatus(http.StatusOK)

	client.Post("/activar-cuenta", url.Values{
		"token":                 {rawToken},
		"email":                 {user.Email},
		"password":              {"Activada#2026!"},
		"password_confirmation": {"Activada#2026!"},
		"accept_terms":          {"1"},
	}).AssertRedirect("/login")

	reloadedUser, err := model.Find[models.User](client.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !hash.Check("Activada#2026!", reloadedUser.Password) {
		t.Errorf("expected activated user password to match")
	}
	if reloadedUser.EmailVerifiedAt == nil {
		t.Errorf("expected email_verified_at to be set on activation")
	}
	if reloadedUser.PasswordChangeRequired {
		t.Errorf("expected password_change_required to be false after activation")
	}

	reloadedTenant, err := model.Find[models.Tenant](client.Context(), tenant.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !reloadedTenant.IsActive || reloadedTenant.Estado != "activo" {
		t.Errorf("expected tenant to be active, got is_active=%v estado=%q", reloadedTenant.IsActive, reloadedTenant.Estado)
	}

	// Single-use token: second attempt must fail validation
	client.Post("/activar-cuenta", url.Values{
		"token":                 {rawToken},
		"email":                 {user.Email},
		"password":              {"OtraClave#2026!"},
		"password_confirmation": {"OtraClave#2026!"},
	}).AssertInvalid("email")
}

func TestPhase3ForcedPasswordChangeMiddleware(t *testing.T) {
	client := tests.New(t)

	tenant := models.Tenant{Name: "Clínica TempPass", IsActive: true, Estado: "activo"}
	if err := model.Create(client.Context(), &tenant); err != nil {
		t.Fatal(err)
	}
	hashed, _ := hash.Make(client.Context(), "TempPass#123")
	user := client.Create(factories.User)
	_ = model.Update(client.Context(), &user, db.Values{
		"tenant_id":                tenant.ID,
		"password":                 hashed,
		"password_change_required": true,
	})
	user, _ = model.Find[models.User](client.Context(), user.ID)

	// Blocked from dashboard until password is changed
	client.ActingAs(&user).Get("/dashboard").AssertRedirect("/password/cambiar")
	client.ActingAs(&user).Get("/password/cambiar").AssertStatus(http.StatusOK)

	// Reject same password as temporary
	client.ActingAs(&user).Put("/password/cambiar", url.Values{
		"current_password":      {"TempPass#123"},
		"password":              {"TempPass#123"},
		"password_confirmation": {"TempPass#123"},
	}).AssertInvalid("password")

	// Accept distinct new password
	client.ActingAs(&user).Put("/password/cambiar", url.Values{
		"current_password":      {"TempPass#123"},
		"password":              {"FinalPass#2026"},
		"password_confirmation": {"FinalPass#2026"},
	}).AssertRedirect("/dashboard")

	reloaded, _ := model.Find[models.User](client.Context(), user.ID)
	if reloaded.PasswordChangeRequired {
		t.Fatalf("expected password_change_required=false after change")
	}

	// Now dashboard is accessible
	client.ActingAs(&reloaded).Get("/dashboard").AssertStatus(http.StatusOK)
}

func TestPhase3EmailVerificationAndThrottle(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)

	tenant := models.Tenant{Name: "Clínica Verify", IsActive: true, Estado: "activo"}
	if err := model.Create(client.Context(), &tenant); err != nil {
		t.Fatal(err)
	}
	user := client.Create(factories.User)
	_ = model.Update(client.Context(), &user, db.Values{
		"tenant_id":         tenant.ID,
		"email_verified_at": nil,
	})
	user, _ = model.Find[models.User](client.Context(), user.ID)

	client.ActingAs(&user).Get("/verify-email").AssertStatus(http.StatusOK)
	client.ActingAs(&user).Post("/email/verification-notification", nil).AssertRedirect("/verify-email")

	sent := emails.Queued[auth.VerificationEmail]()
	if len(sent) != 1 {
		t.Fatalf("queued %d verification emails, want 1", len(sent))
	}
	link, err := url.Parse(sent[0].Mailable.URL)
	if err != nil {
		t.Fatalf("invalid verification url: %v", err)
	}

	client.ActingAs(&user).Get(link.RequestURI()).AssertRedirect("/dashboard")

	reloaded, _ := model.Find[models.User](client.Context(), user.ID)
	if reloaded.EmailVerifiedAt == nil {
		t.Fatalf("expected email_verified_at to be populated")
	}

	// Throttle check on verification resend (>6/min -> 429)
	unverified := client.Create(factories.User)
	_ = model.Update(client.Context(), &unverified, db.Values{"tenant_id": tenant.ID, "email_verified_at": nil})
	unverified, _ = model.Find[models.User](client.Context(), unverified.ID)

	got429 := false
	for i := 0; i < 8; i++ {
		resp := client.ActingAs(&unverified).Post("/email/verification-notification", nil)
		if resp.Status == http.StatusTooManyRequests {
			got429 = true
			break
		}
	}
	if !got429 {
		t.Errorf("expected 429 throttle on POST /email/verification-notification")
	}
}

func TestPhase3PasswordConfirmationAndProfile(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)

	tenant := models.Tenant{Name: "Clínica Profile", IsActive: true, Estado: "activo"}
	if err := model.Create(client.Context(), &tenant); err != nil {
		t.Fatal(err)
	}
	hashed, _ := hash.Make(client.Context(), "ProfilePass#1")
	user := client.Create(factories.User)
	_ = model.Update(client.Context(), &user, db.Values{
		"tenant_id": tenant.ID,
		"password":  hashed,
	})
	user, _ = model.Find[models.User](client.Context(), user.ID)

	// Confirm password
	client.ActingAs(&user).Get("/confirm-password").AssertStatus(http.StatusOK)
	client.ActingAs(&user).Post("/confirm-password", url.Values{
		"password": {"wrong-pass"},
	}).AssertInvalid("password")
	client.ActingAs(&user).Post("/confirm-password", url.Values{
		"password": {"ProfilePass#1"},
	}).AssertRedirect("/dashboard")

	// Profile view & update email (resets email_verified_at and queues verification mail)
	client.ActingAs(&user).Get("/profile").AssertStatus(http.StatusOK)
	client.ActingAs(&user).Patch("/profile", url.Values{
		"name":  {"Dra. Actualizada"},
		"email": {"nuevo-perfil@omnia.clinical"},
	}).AssertRedirect("/profile")

	reloaded, _ := model.Find[models.User](client.Context(), user.ID)
	if reloaded.Name != "Dra. Actualizada" || reloaded.Email != "nuevo-perfil@omnia.clinical" {
		t.Fatalf("profile update did not persist: %+v", reloaded)
	}
	if reloaded.EmailVerifiedAt != nil {
		t.Errorf("expected email_verified_at to be cleared on email change")
	}
	if len(emails.Queued[auth.VerificationEmail]()) == 0 {
		t.Errorf("expected verification email to be queued after email change")
	}

	// Profile delete requires valid password
	client.ActingAs(&reloaded).DeleteJSON("/profile", map[string]string{
		"password": "bad-password",
	}).AssertInvalid("password")

	client.ActingAs(&reloaded).DeleteJSON("/profile", map[string]string{
		"password": "ProfilePass#1",
	}).AssertRedirect("/")

	if _, err := model.Find[models.User](client.Context(), user.ID); !db.IsNotFound(err) {
		t.Errorf("expected deleted user to be not found, err=%v", err)
	}
}

func TestPhase3RegistrationGateAndPlatformTestMail(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)

	// Gate open when 0 super_admin exist
	client.Get("/register").AssertStatus(http.StatusOK)
	client.Post("/register", url.Values{
		"name":                  {"Super Admin Inicial"},
		"email":                 {"superadmin@omnia.clinical"},
		"password":              {"SuperSecret#2026"},
		"password_confirmation": {"SuperSecret#2026"},
	}).AssertRedirect("/dashboard")

	// Now gate must be closed (404)
	client.Post("/logout", nil)
	client.Get("/register").AssertStatus(http.StatusNotFound)
	client.Post("/register", url.Values{
		"name":                  {"Intruder"},
		"email":                 {"intruder@omnia.clinical"},
		"password":              {"SuperSecret#2026"},
		"password_confirmation": {"SuperSecret#2026"},
	}).AssertStatus(http.StatusNotFound)

	// PlatformTestMail from Super-Admin
	tenant := models.Tenant{Name: "Clínica Admin Mail", IsActive: true, Estado: "activo"}
	_ = model.Create(client.Context(), &tenant)
	admins, _ := db.Select[models.User](client.Context(), `select * from users where email = ?`, "superadmin@omnia.clinical")
	if len(admins) != 1 {
		t.Fatalf("expected 1 superadmin user, got %d", len(admins))
	}
	admin := admins[0]
	_ = model.Update(client.Context(), &admin, db.Values{"tenant_id": tenant.ID})
	admin, _ = model.Find[models.User](client.Context(), admin.ID)

	client.ActingAs(&admin).Post("/admin/mail/test", url.Values{
		"email": {"ops@omnia.clinical"},
	}).AssertRedirect("/admin")

	sent := emails.Queued[mails.PlatformTestMail]()
	if len(sent) != 1 {
		t.Fatalf("queued %d PlatformTestMail emails, want 1", len(sent))
	}
	if sent[0].Mailable.RequestedBy != "superadmin@omnia.clinical" {
		t.Errorf("unexpected RequestedBy: %q", sent[0].Mailable.RequestedBy)
	}
}
