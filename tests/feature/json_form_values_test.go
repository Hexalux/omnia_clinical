package feature_test

import (
	"strconv"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/legacy"
	"app/models"
	"app/tests"
)

// The panel's Inertia forms post JSON; handlers that read r.FormValue must still see the fields.
func TestPanelFormJSONBodyReachesFormValue(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	suffix := strconv.FormatInt(time.Now().UnixNano(), 36)
	platformEmail := "plataforma-json-" + suffix + "@omnia.clinical"
	platform := models.Tenant{Name: "Plataforma JSON " + suffix, Email: &platformEmail, IsActive: true, Estado: "activo"}
	if err := model.Create(ctx, &platform); err != nil {
		t.Fatal(err)
	}
	hashed, _ := hash.Make(ctx, "Secret2026!")
	super := models.User{TenantID: &platform.ID, Name: "Super JSON", Email: "super-json-" + suffix + "@omnia.clinical", Role: "superadmin", Password: hashed}
	if err := model.Create(ctx, &super); err != nil {
		t.Fatal(err)
	}

	created, err := legacy.CreateAdminTenant(ctx, legacy.CreateAdminTenantInput{Name: "Clínica JSON " + suffix, Email: "json-" + suffix + "@clinica.mx"})
	if err != nil {
		t.Fatal(err)
	}

	newName := "Clínica JSON Renombrada " + suffix
	client.ActingAs(&super).PostJSON("/admin/tenants/"+strconv.FormatInt(created.ID, 10), map[string]any{
		"name":  newName,
		"email": "json-" + suffix + "@clinica.mx",
		"rfc":   "",
	}).AssertRedirect("/admin")

	type row struct {
		Name string `db:"name"`
	}
	got, err := db.SelectOne[row](legacy.Conn(ctx), `select name from public.tenants where id = ?`, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != newName {
		t.Fatalf("tenant name = %q, want %q (JSON body not read by r.FormValue)", got.Name, newName)
	}
}
