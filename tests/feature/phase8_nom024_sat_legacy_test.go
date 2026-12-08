package feature_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestPhase8Nom024LegacySchemasGiisValidationDgisExportAndSatCatalogs(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	tenant := models.Tenant{Name: "Clínica NOM-024", IsActive: true, Estado: "activo"}
	if err := model.Create(ctx, &tenant); err != nil {
		t.Fatalf("create tenant: %v", err)
	}

	hashed, _ := hash.Make(ctx, "Secret2026!")
	user := models.User{
		TenantID: &tenant.ID,
		Name:     "Auditor NOM-024",
		Email:    "nom024@omnia.clinical",
		Role:     "admin",
		Password: hashed,
	}
	if err := model.Create(ctx, &user); err != nil {
		t.Fatalf("create user: %v", err)
	}
	grantFullAccess(ctx, tenant.ID, user.ID)

	tokRes := client.PostJSON("/api/v1/auth/tokens", map[string]any{
		"email":       "nom024@omnia.clinical",
		"password":    "Secret2026!",
		"device_name": "cert-cli",
		"scopes":      []string{"certificacion:read", "certificacion:write", "catalogos:read"},
	}).AssertCreated()

	var tok struct {
		AccessToken string `json:"access_token"`
	}
	_ = json.Unmarshal([]byte(tokRes.Body), &tok)
	authed := client.WithToken(tok.AccessToken)

	// 1. Official 8 GIIS guides
	guidesRes := authed.GetJSON("/api/v1/certificacion/guias").AssertOK()
	if !strings.Contains(guidesRes.Body, "GIIS-A004-01-07") || !strings.Contains(guidesRes.Body, "lesiones_nom046") {
		t.Fatalf("expected official GIIS guides, got: %s", guidesRes.Body)
	}

	// 2. Live NOM-024 6-pillar evaluation directly against omnia_medical PostgreSQL schemas
	evalRes := authed.GetJSON("/api/v1/certificacion/nom024/evaluar").AssertOK()
	var evalBody struct {
		Score   int `json:"score"`
		Pillars []struct {
			Key    string `json:"key"`
			Passed bool   `json:"passed"`
		} `json:"pillars"`
	}
	if err := json.Unmarshal([]byte(evalRes.Body), &evalBody); err != nil || len(evalBody.Pillars) != 6 {
		t.Fatalf("expected 6 NOM-024 pillars, got %s (err=%v)", evalRes.Body, err)
	}

	// 3. GIIS validation: valid CEX payload passes; invalid CIE-10 fails with 422
	authed.PostJSON("/api/v1/certificacion/guias/cex/validar", map[string]any{
		"tipo_atencion_clave":         "1",
		"fecha_atencion":              "2026-12-05",
		"diagnostico_principal_cie10": "J06.9",
		"primera_vez":                 true,
	}).AssertOK()

	authed.PostJSON("/api/v1/certificacion/guias/cex/validar", map[string]any{
		"tipo_atencion_clave":         "1",
		"fecha_atencion":              "2026-12-05",
		"diagnostico_principal_cie10": "INVALIDO",
		"primera_vez":                 true,
	}).AssertStatus(http.StatusUnprocessableEntity)

	// 4. DGIS batch export in txt_pipe, json, and xml with SHA-256
	for _, formato := range []string{"txt_pipe", "json", "xml"} {
		expRes := authed.PostJSON("/api/v1/certificacion/dgis/exportar", map[string]any{
			"guia_tipo": "cex",
			"formato":   formato,
			"records": []map[string]any{
				{
					"evaluation_id": 10,
					"patient_id":    55,
					"clues":         "DFSSA000001",
					"cie10":         "J06.9",
					"occurred_at":   "2026-12-05",
				},
			},
		}).AssertOK()
		if !strings.Contains(expRes.Body, `"sha256"`) || !strings.Contains(expRes.Body, "DFSSA000001") {
			t.Fatalf("unexpected DGIS %s export: %s", formato, expRes.Body)
		}
	}

	// 5. Real DGIS catalog query against omnia_medical `catalogos.*` schema
	authed.GetJSON("/api/v1/catalogos/dgis/entidades?limit=5").AssertOK()
	authed.GetJSON("/api/v1/catalogos/dgis/cie10?limit=5").AssertOK()

	// 6. SAT CFDI 4.0 catalog search (sub-microsecond in-memory)
	satRes := authed.GetJSON("/api/v1/catalogos/sat/usos_cfdi?q=médicos").AssertOK()
	if !strings.Contains(satRes.Body, "D01") {
		t.Fatalf("expected SAT D01 in search result, got: %s", satRes.Body)
	}

	// 7. Complete certification endpoints: allowed guides, evaluations list, persisted batches list, and strict CEX catalog check
	authed.GetJSON("/api/v1/certificacion/guias/permitidas").AssertOK()
	authed.GetJSON("/api/v1/certificacion/evaluaciones").AssertOK()
	authed.GetJSON("/api/v1/certificacion/dgis/lotes").AssertOK()

	// Invalid tipo_atencion_clave ("99") is rejected against catalogos.dgis_catalogos_generales
	authed.PostJSON("/api/v1/certificacion/guias/cex/validar", map[string]any{
		"tipo_atencion_clave":         "99",
		"fecha_atencion":              "2026-12-05",
		"diagnostico_principal_cie10": "J06.9",
		"primera_vez":                 true,
	}).AssertStatus(http.StatusUnprocessableEntity)
}
