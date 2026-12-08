package feature_test

import (
	"encoding/json"
	"testing"

	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestBlock3SupplyPharmacyPosComprasAlmacenAgainstLegacyOmniaMedical(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	tenant := models.Tenant{Name: "Clínica Bloque 3", IsActive: true, Estado: "activo"}
	_ = model.Create(ctx, &tenant)
	hashed, _ := hash.Make(ctx, "Secret2026!")
	user := models.User{TenantID: &tenant.ID, Name: "QF. B3", Email: "b3@omnia.clinical", Role: "admin", Password: hashed}
	_ = model.Create(ctx, &user)
	grantFullAccess(ctx, tenant.ID, user.ID)

	tokRes := client.PostJSON("/api/v1/auth/tokens", map[string]any{
		"email": "b3@omnia.clinical", "password": "Secret2026!", "device_name": "b3", "scopes": []string{"abasto:read"},
	}).AssertCreated()
	var tok struct {
		AccessToken string `json:"access_token"`
	}
	_ = json.Unmarshal([]byte(tokRes.Body), &tok)
	authed := client.WithToken(tok.AccessToken)

	authed.GetJSON("/api/v1/abasto/medicamentos").AssertOK()
	authed.GetJSON("/api/v1/abasto/almacenes").AssertOK()
	authed.GetJSON("/api/v1/abasto/movimientos").AssertOK()
	authed.GetJSON("/api/v1/abasto/pos/turnos").AssertOK()
	authed.GetJSON("/api/v1/abasto/pos/ventas").AssertOK()
	authed.GetJSON("/api/v1/abasto/compras/proveedores").AssertOK()
	authed.GetJSON("/api/v1/abasto/compras/ordenes").AssertOK()
	authed.GetJSON("/api/v1/abasto/almacen-general/articulos").AssertOK()
}
