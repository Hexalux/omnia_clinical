package feature_test

import (
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/legacy"
	"app/mails"
	"app/models"
	"app/tests"
)

func TestAdminRegisterClinicSendsActivationEmail(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	emails := mailtest.New(client)

	suffix := strconv.FormatInt(time.Now().UnixNano(), 36)
	platformEmail := "plataforma-" + suffix + "@omnia.clinical"
	platform := models.Tenant{Name: "Plataforma Hexalux " + suffix, Email: &platformEmail, IsActive: true, Estado: "activo"}
	if err := model.Create(ctx, &platform); err != nil {
		t.Fatal(err)
	}
	hashed, _ := hash.Make(ctx, "Secret2026!")
	super := models.User{TenantID: &platform.ID, Name: "Super Admin", Email: "super-alta-" + suffix + "@omnia.clinical", Role: "superadmin", Password: hashed}
	if err := model.Create(ctx, &super); err != nil {
		t.Fatal(err)
	}

	clinicName := "Clínica Alta Correo " + suffix
	adminEmail := "dueña." + suffix + "@clinica-alta.mx"

	// The panel's Inertia form posts JSON.
	client.ActingAs(&super).PostJSON("/admin/tenants", map[string]any{
		"name":  clinicName,
		"email": strings.ToUpper(adminEmail[:1]) + adminEmail[1:],
	}).AssertRedirect("/admin")

	queued := emails.Queued[mails.TenantAdminInvitation]()
	if len(queued) != 1 {
		t.Fatalf("queued %d TenantAdminInvitation emails, want 1", len(queued))
	}

	type tenantRow struct {
		ID          int64  `db:"id"`
		OwnerUserID *int64 `db:"owner_user_id"`
	}
	tenant, err := db.SelectOne[tenantRow](legacy.Conn(ctx), `select id, owner_user_id from public.tenants where name = ? limit 1`, clinicName)
	if err != nil {
		t.Fatalf("tenant not created: %v", err)
	}
	users, err := db.Select[models.User](ctx, `select * from users where email = ?`, adminEmail)
	if err != nil || len(users) != 1 {
		t.Fatalf("expected one clinic admin user, got %d (err=%v)", len(users), err)
	}
	admin := users[0]
	if admin.TenantID == nil || *admin.TenantID != tenant.ID {
		t.Errorf("clinic admin not linked to the new clinic: %+v", admin.TenantID)
	}
	if admin.Role != "tenant_admin" || !admin.PasswordChangeRequired {
		t.Errorf("unexpected clinic admin: role=%q password_change_required=%v", admin.Role, admin.PasswordChangeRequired)
	}
	if tenant.OwnerUserID == nil || *tenant.OwnerUserID != admin.ID {
		t.Errorf("clinic owner not set to the invited admin: %+v", tenant.OwnerUserID)
	}

	// "Reenviar activación" finds the clinic admin through row-level security and sends right away.
	client.ActingAs(&super).Post("/admin/tenants/"+strconv.FormatInt(tenant.ID, 10)+"/reenviar-activacion", url.Values{}).
		AssertRedirect("/admin")
	sent := emails.Sent[mails.TenantAdminInvitation]()
	if len(sent) != 1 {
		t.Fatalf("sent %d TenantAdminInvitation emails on resend, want 1", len(sent))
	}
	if got := sent[0].Mailable.URL; !strings.Contains(got, "/activar-cuenta/") || !strings.Contains(got, url.QueryEscape(adminEmail)) {
		t.Errorf("resent activation link %q does not point to the clinic admin", got)
	}

	// Registering another clinic with an email that already has a user is rejected without sending mail.
	client.ActingAs(&super).Post("/admin/tenants", url.Values{
		"name":  {"Clínica Repetida " + suffix},
		"email": {adminEmail},
	}).AssertRedirect("/admin")
	if got := len(emails.Queued[mails.TenantAdminInvitation]()); got != 1 {
		t.Fatalf("queued %d TenantAdminInvitation emails after duplicate email, want 1", got)
	}
	type countRow struct {
		C int `db:"c"`
	}
	dup, _ := db.SelectOne[countRow](legacy.Conn(ctx), `select count(*)::int as c from public.tenants where name = ?`, "Clínica Repetida "+suffix)
	if dup.C != 0 {
		t.Errorf("clinic with duplicate admin email should not be created")
	}
}
