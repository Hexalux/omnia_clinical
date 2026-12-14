package feature_test

import (
	"bytes"
	"flag"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/console"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/commands"
	"app/legacy"
	"app/models"
	"app/tests"
)

func TestOmniaSetupOnPremiseProvisioningAndIdempotency(t *testing.T) {
	t.Setenv("DEPLOYMENT_MODE", "on_premise")
	client := tests.New(t)
	ctx := client.Context()

	// Ensure clean superadmin and tenant state for first-boot simulation.
	_, _ = db.Exec(ctx, `delete from tenant_activation_tokens`)
	_, _ = db.Exec(ctx, `delete from users where lower(role) in ('superadmin', 'super_admin')`)

	cmd := &commands.Setup{}
	fs := flag.NewFlagSet(cmd.Name(), flag.ContinueOnError)
	cmd.Flags(fs)
	err := fs.Parse([]string{
		"--non-interactive",
		"--skip-smtp",
		"--name=Dra. Sofía Herrera",
		"--email=titular@hospital-onprem.mx",
		"--activation-mode=link",
		"--clinic-name=Hospital On-Premise Norte",
		"--clinic-rfc=HON260101AB1",
		"--plan=hospital-completo",
		"--limit-users=40",
		"--limit-consultorios=15",
		"--limit-camas=25",
		"--limit-camas-urgencias=8",
		"--limit-quirofanos=3",
	})
	if err != nil {
		t.Fatalf("flag parse failed: %v", err)
	}

	var stdout, stderr bytes.Buffer
	con := console.New(nil, &stdout, &stderr)
	if err := cmd.Run(ctx, con); err != nil {
		t.Fatalf("omnia:setup failed: %v\nstdout:\n%s\nstderr:\n%s", err, stdout.String(), stderr.String())
	}

	// 1. Verify Super-Admin user and activation token
	user, err := model.Query[models.User]().Where("email", "=", "titular@hospital-onprem.mx").First(ctx)
	if err != nil {
		t.Fatalf("expected superadmin user to be created: %v", err)
	}
	if user.Role != "superadmin" {
		t.Fatalf("expected role=superadmin, got %q", user.Role)
	}
	if !user.PasswordChangeRequired {
		t.Fatalf("expected password_change_required=true")
	}
	if user.TenantID == nil || *user.TenantID <= 0 {
		t.Fatalf("expected superadmin to be linked to initial tenant")
	}

	tokens, err := db.Select[models.TenantActivationToken](ctx,
		`select id, user_id, email, token_hash, expires_at, used_at, created_at, updated_at
		 from tenant_activation_tokens where user_id = ?`,
		user.ID,
	)
	if err != nil || len(tokens) != 1 {
		t.Fatalf("expected 1 activation token, got len=%d err=%v", len(tokens), err)
	}
	if !strings.Contains(stdout.String(), "/activar-cuenta/") {
		t.Fatalf("expected fallback activation link in stdout, got:\n%s", stdout.String())
	}

	// 2. Verify On-Premise capacities (medicos MUST be unlimited == -1)
	capInfo := legacy.GetTenantCapacity(ctx, *user.TenantID)
	if capInfo.DeploymentMode != "on_premise" {
		t.Fatalf("expected deployment_mode=on_premise, got %q", capInfo.DeploymentMode)
	}
	if capInfo.MedicosLimit != -1 {
		t.Fatalf("expected medicos unlimited (-1), got %d", capInfo.MedicosLimit)
	}
	if capInfo.UsersLimit != 40 || capInfo.ConsultoriosLimit != 15 || capInfo.CamasHospLimit != 25 || capInfo.CamasUrgLimit != 8 || capInfo.QuirofanosLimit != 3 {
		t.Fatalf("unexpected capacities: %+v", capInfo)
	}

	// 3. Verify plan modules were synced to tenant_modules
	mods, err := legacy.ListTenantModulesForTenant(ctx, *user.TenantID)
	if err != nil || len(mods) == 0 {
		t.Fatalf("expected synced tenant_modules, got len=%d err=%v", len(mods), err)
	}

	// 4. Verify idempotency: second run without --force-smtp MUST fail
	cmd2 := &commands.Setup{}
	fs2 := flag.NewFlagSet(cmd2.Name(), flag.ContinueOnError)
	cmd2.Flags(fs2)
	_ = fs2.Parse([]string{"--non-interactive", "--skip-smtp", "--email=otro@hospital.mx", "--clinic-name=Otro"})
	var out2, err2 bytes.Buffer
	if err := cmd2.Run(ctx, console.New(nil, &out2, &err2)); err == nil {
		t.Fatalf("expected second omnia:setup run to fail because superadmin already exists")
	}

	// 5. Verify multi-tenant creation is disabled in /admin/tenants when DEPLOYMENT_MODE=on_premise
	if err := model.Update(ctx, &user, db.Values{"password_change_required": false}); err != nil {
		t.Fatalf("failed updating user: %v", err)
	}
	beforeOv, _ := legacy.GetPlatformOverview(ctx)
	client.ActingAs(&user).Post("/admin/tenants", url.Values{
		"name":  {"Segunda Clínica Bloqueada"},
		"email": {"segunda@bloqueada.mx"},
	})
	afterOv, _ := legacy.GetPlatformOverview(ctx)
	if afterOv.TenantsTotal != beforeOv.TenantsTotal {
		t.Fatalf("expected multi-tenant creation to be blocked in on_premise mode: before=%d after=%d", beforeOv.TenantsTotal, afterOv.TenantsTotal)
	}
}

func TestOmniaSetupPasswordModeWithoutSMTP(t *testing.T) {
	t.Setenv("DEPLOYMENT_MODE", "on_premise")
	client := tests.New(t)
	ctx := client.Context()

	_, _ = db.Exec(ctx, `delete from users where lower(role) in ('superadmin', 'super_admin')`)

	cmd := &commands.Setup{}
	fs := flag.NewFlagSet(cmd.Name(), flag.ContinueOnError)
	cmd.Flags(fs)
	_ = fs.Parse([]string{
		"--non-interactive",
		"--skip-smtp",
		"--skip-tenant",
		"--name=Admin Aislado",
		"--email=aislado@clinica.local",
		"--activation-mode=password",
		"--password=TempPassword2026!",
	})

	var stdout, stderr bytes.Buffer
	if err := cmd.Run(ctx, console.New(nil, &stdout, &stderr)); err != nil {
		t.Fatalf("omnia:setup password mode failed: %v", err)
	}

	user, err := model.Query[models.User]().Where("email", "=", "aislado@clinica.local").First(ctx)
	if err != nil {
		t.Fatalf("expected user to exist: %v", err)
	}
	if !hash.Check("TempPassword2026!", user.Password) {
		t.Fatalf("expected temporary password to match stored hash")
	}
	if !user.PasswordChangeRequired {
		t.Fatalf("expected password_change_required=true")
	}
}
