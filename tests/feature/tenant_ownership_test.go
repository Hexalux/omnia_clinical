package feature_test

import (
	"bytes"
	"flag"
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/console"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/actions"
	"app/commands"
	"app/models"
	"app/tests"
)

func TestTenantOwnershipTransferBySuperAdminOwnerAndCLI(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	tenant := models.Tenant{Name: "Clínica Titularidad", IsActive: true, Estado: "activo"}
	if err := model.Create(ctx, &tenant); err != nil {
		t.Fatalf("create tenant: %v", err)
	}
	otherTenant := models.Tenant{Name: "Clínica Externa", IsActive: true, Estado: "activo"}
	if err := model.Create(ctx, &otherTenant); err != nil {
		t.Fatalf("create other tenant: %v", err)
	}

	hashed, _ := hash.Make(ctx, "Secret2026!")

	super := models.User{TenantID: &tenant.ID, Name: "Super Admin", Email: "super-own@omnia.clinical", Role: "superadmin", Password: hashed}
	owner1 := models.User{TenantID: &tenant.ID, Name: "Dr. Titular Uno", Email: "owner1@clinica.mx", Role: "tenant_admin", Password: hashed}
	medico2 := models.User{TenantID: &tenant.ID, Name: "Dra. Médico Dos", Email: "medico2@clinica.mx", Role: "medico", Password: hashed}
	medico3 := models.User{TenantID: &tenant.ID, Name: "Dr. Médico Tres", Email: "medico3@clinica.mx", Role: "medico", Password: hashed}
	outsider := models.User{TenantID: &otherTenant.ID, Name: "Externo", Email: "outsider@otra.mx", Role: "medico", Password: hashed}

	for _, u := range []*models.User{&super, &owner1, &medico2, &medico3, &outsider} {
		if err := model.Create(ctx, u); err != nil {
			t.Fatalf("create user %s: %v", u.Email, err)
		}
	}
	if _, err := db.Exec(ctx, `update public.tenants set owner_user_id = ? where id = ?`, owner1.ID, tenant.ID); err != nil {
		t.Fatalf("set initial owner: %v", err)
	}

	// 1. Cross-tenant transfer MUST fail
	if _, err := actions.TransferOwnership(ctx, actions.TransferOwnershipInput{
		TenantID:  tenant.ID,
		ToUserID:  outsider.ID,
		ActorType: "superadmin",
		Reason:    "Intento inválido entre clínicas distintas",
	}); err == nil {
		t.Fatalf("expected cross-tenant ownership transfer to fail")
	}

	// 2. Super-Admin transfers ownership via HTTP POST /admin/tenants/{id}/titularidad
	client.ActingAs(&super).Post("/admin/tenants/"+strconv.FormatInt(tenant.ID, 10)+"/titularidad", url.Values{
		"to_user_id":              {strconv.FormatInt(medico2.ID, 10)},
		"previous_owner_new_role": {"medico"},
		"reason":                  {"Cambio de dirección médica autorizado por acta"},
		"password":                {"Secret2026!"},
	})

	updatedTenant, _ := model.Find[models.Tenant](ctx, tenant.ID)
	if updatedTenant.OwnerUserID == nil || *updatedTenant.OwnerUserID != medico2.ID {
		t.Fatalf("expected owner_user_id=%d, got %v", medico2.ID, updatedTenant.OwnerUserID)
	}
	reloadedMedico2, _ := model.Find[models.User](ctx, medico2.ID)
	if reloadedMedico2.Role != "tenant_admin" {
		t.Fatalf("expected new owner role=tenant_admin, got %q", reloadedMedico2.Role)
	}
	reloadedOwner1, _ := model.Find[models.User](ctx, owner1.ID)
	if reloadedOwner1.Role != "medico" {
		t.Fatalf("expected previous owner role=medico, got %q", reloadedOwner1.Role)
	}

	// 3. Former owner (now medico) MUST receive 403 on /administracion/titularidad
	client.ActingAs(&reloadedOwner1).Post("/administracion/titularidad", url.Values{
		"to_user_id": {strconv.FormatInt(medico3.ID, 10)},
		"reason":     {"Intento no autorizado del titular anterior"},
		"password":   {"Secret2026!"},
	}).AssertForbidden()

	// 4. Current owner (medico2) transfers ownership to medico3 via self-service
	client.ActingAs(&reloadedMedico2).Post("/administracion/titularidad", url.Values{
		"to_user_id":              {strconv.FormatInt(medico3.ID, 10)},
		"previous_owner_new_role": {"medico"},
		"reason":                  {"Delegación formal de titularidad a nuevo director"},
		"password":                {"Secret2026!"},
	})
	updatedTenant, _ = model.Find[models.Tenant](ctx, tenant.ID)
	if updatedTenant.OwnerUserID == nil || *updatedTenant.OwnerUserID != medico3.ID {
		t.Fatalf("expected owner_user_id=%d after self-service transfer, got %v", medico3.ID, updatedTenant.OwnerUserID)
	}

	// 5. On-Premise CLI recovery transfers ownership back to owner1
	cliCmd := &commands.TransferOwnership{}
	fs := flag.NewFlagSet(cliCmd.Name(), flag.ContinueOnError)
	cliCmd.Flags(fs)
	_ = fs.Parse([]string{
		"--tenant=" + strconv.FormatInt(tenant.ID, 10),
		"--to=" + owner1.Email,
		"--prev-role=medico",
		"--reason=Recuperación por consola On-Premise",
	})
	var stdout, stderr bytes.Buffer
	if err := cliCmd.Run(ctx, console.New(nil, &stdout, &stderr)); err != nil {
		t.Fatalf("omnia:transfer-ownership CLI failed: %v", err)
	}

	transfers, err := actions.ListOwnershipTransfers(ctx, tenant.ID, 10)
	if err != nil || len(transfers) != 3 {
		t.Fatalf("expected 3 ownership transfer records, got len=%d err=%v", len(transfers), err)
	}
}
