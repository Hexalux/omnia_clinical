package feature_test

import (
	"encoding/json"
	"testing"

	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestBlock2ClinicalAgendaHospitalLabAgainstLegacyOmniaMedical(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	tenant := models.Tenant{Name: "Clínica Bloque 2", IsActive: true, Estado: "activo"}
	_ = model.Create(ctx, &tenant)
	hashed, _ := hash.Make(ctx, "Secret2026!")
	user := models.User{TenantID: &tenant.ID, Name: "Dr. B2", Email: "b2@omnia.clinical", Role: "admin", Password: hashed}
	_ = model.Create(ctx, &user)
	grantFullAccess(ctx, tenant.ID, user.ID)

	tokRes := client.PostJSON("/api/v1/auth/tokens", map[string]any{
		"email": "b2@omnia.clinical", "password": "Secret2026!", "device_name": "b2", "scopes": []string{"clinico:read", "clinico:write", "clinico:sign"},
	}).AssertCreated()
	var tok struct {
		AccessToken string `json:"access_token"`
	}
	_ = json.Unmarshal([]byte(tokRes.Body), &tok)
	authed := client.WithToken(tok.AccessToken)

	// All Block 2 endpoints query real omnia_medical PostgreSQL schemas without error
	authed.GetJSON("/api/v1/clinico/pacientes").AssertOK()
	authed.GetJSON("/api/v1/clinico/notas").AssertOK()
	authed.GetJSON("/api/v1/clinico/agenda/citas").AssertOK()
	authed.GetJSON("/api/v1/clinico/agenda/consultorios").AssertOK()
	authed.GetJSON("/api/v1/clinico/hospital/camas").AssertOK()
	authed.GetJSON("/api/v1/clinico/hospital/admisiones").AssertOK()
	authed.GetJSON("/api/v1/clinico/urgencias").AssertOK()
	authed.GetJSON("/api/v1/clinico/laboratorio/ordenes").AssertOK()
	authed.GetJSON("/api/v1/clinico/laboratorio/ordenes/1/resultados").AssertOK()
}
