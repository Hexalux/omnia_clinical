package feature_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/legacy"
	"app/models"
	"app/security"
	"app/tests"
)

func TestKeyRotationPIIRedactionSecuritySchemaAndOpenAPI(t *testing.T) {
	// 1. Key-versioned AES-256-GCM envelope encryption + zero-downtime key rotation
	t.Setenv("OMNIA_ENCRYPTION_KEYS", "v1=secret-key-one-2025,v2=secret-key-two-2026")
	t.Setenv("OMNIA_ENCRYPTION_KEY_VERSION", "v1")

	c1, err := security.EncryptVersioned("VASE900514MJC01")
	if err != nil || !strings.HasPrefix(c1, "v1:") {
		t.Fatalf("expected v1 envelope, got %q err=%v", c1, err)
	}
	if security.NeedsRotation(c1) {
		t.Fatalf("v1 should not need rotation while v1 is active")
	}

	// Rotate active key to v2: old v1 ciphertexts MUST still decrypt and flag NeedsRotation=true
	t.Setenv("OMNIA_ENCRYPTION_KEY_VERSION", "v2")
	if !security.NeedsRotation(c1) {
		t.Fatalf("v1 ciphertext should flag NeedsRotation=true after switching to v2")
	}
	plain, err := security.DecryptVersioned(c1)
	if err != nil || plain != "VASE900514MJC01" {
		t.Fatalf("failed decrypting v1 under v2 keyring: %q err=%v", plain, err)
	}
	c2, err := security.EncryptVersioned(plain)
	if err != nil || !strings.HasPrefix(c2, "v2:") {
		t.Fatalf("expected v2 envelope, got %q err=%v", c2, err)
	}

	// 2. PII & secret log redaction
	sample := "Authorization: Bearer abc123.xyz CURP=VASE900514MJCRRN01 RFC=XAXX010101000 NSS=12345678901"
	redacted := security.RedactPII(sample)
	for _, leak := range []string{"abc123.xyz", "VASE900514MJCRRN01", "XAXX010101000", "12345678901"} {
		if strings.Contains(redacted, leak) {
			t.Fatalf("PII/secret %q leaked after RedactPII: %s", leak, redacted)
		}
	}
	safeMap := security.RedactMap(map[string]any{"curp": "VASE900514MJCRRN01", "llave_privada_pem": "secret", "ok": "visible"})
	if safeMap["curp"] != "[REDACTED]" || safeMap["llave_privada_pem"] != "[REDACTED]" || safeMap["ok"] != "visible" {
		t.Fatalf("unexpected RedactMap output: %+v", safeMap)
	}

	// 3. OpenAPI 3.1 live endpoint
	client := tests.New(t)
	ctx := client.Context()

	specRes := client.Get("/api/openapi.yaml").AssertOK()
	if !strings.Contains(specRes.Body, "openapi: 3.1.0") || !strings.Contains(specRes.Body, "/api/v1/seguridad/break-glass") {
		t.Fatalf("unexpected OpenAPI spec output")
	}

	// 4. Real omnia_medical security.* endpoints under omnia_app RLS
	tenant := models.Tenant{Name: "Clínica Security E2E", IsActive: true, Estado: "activo"}
	_ = model.Create(ctx, &tenant)
	hashed, _ := hash.Make(ctx, "Secret2026!")
	user := models.User{TenantID: &tenant.ID, Name: "Oficial Privacidad", Email: "sec_e2e@omnia.clinical", Role: "admin", Password: hashed}
	_ = model.Create(ctx, &user)
	grantFullAccess(ctx, tenant.ID, user.ID)

	leg := legacy.Conn(ctx)
	_, _ = db.Exec(leg, `insert into public.tenants (id, name, email, is_active, estado, created_at, updated_at) values (?, ?, ?, true, 'activo', now(), now()) on conflict (id) do nothing`,
		tenant.ID, tenant.Name, fmt.Sprintf("sec_%d@omnia.clinical", tenant.ID))
	_, _ = db.Exec(leg, `insert into public.users (id, tenant_id, name, email, password, created_at, updated_at) values (?, ?, ?, ?, ?, now(), now()) on conflict (id) do nothing`,
		user.ID, tenant.ID, user.Name, fmt.Sprintf("sec_u_%d@omnia.clinical", user.ID), hashed)
	type idRow struct {
		ID int64 `db:"id"`
	}
	pat, err := db.SelectOne[idRow](leg,
		`insert into salud.pacientes (tenant_id, nombres, apellidos, fecha_nacimiento, sexo, created_at, updated_at)
		 values (?, 'Paciente', 'BreakGlass', '1988-03-10'::date, 'M', now(), now()) returning id`, tenant.ID)
	if err != nil {
		t.Fatalf("seed patient for break-glass: %v", err)
	}
	t.Cleanup(func() {
		_, _ = db.Exec(leg, `delete from security.break_glass_accesses where tenant_id = ?`, tenant.ID)
		_, _ = db.Exec(leg, `delete from security.data_access_log where tenant_id = ?`, tenant.ID)
		_, _ = db.Exec(leg, `delete from salud.pacientes where id = ?`, pat.ID)
		_, _ = db.Exec(leg, `delete from public.users where id = ?`, user.ID)
		_, _ = db.Exec(leg, `delete from public.tenants where id = ?`, tenant.ID)
	})

	tokRes := client.PostJSON("/api/v1/auth/tokens", map[string]any{
		"email": "sec_e2e@omnia.clinical", "password": "Secret2026!", "device_name": "sec-e2e", "scopes": []string{"seguridad:manage"},
	}).AssertCreated()
	var tok struct {
		AccessToken string `json:"access_token"`
	}
	_ = json.Unmarshal([]byte(tokRes.Body), &tok)
	authed := client.WithToken(tok.AccessToken)

	authed.PostJSON("/api/v1/seguridad/accesos", map[string]any{
		"accion":      "ver",
		"recurso":     "expediente_clinico",
		"paciente_id": pat.ID,
		"motivo":      "Consulta programada",
	}).AssertCreated()
	authed.GetJSON("/api/v1/seguridad/accesos").AssertOK()

	authed.PostJSON("/api/v1/seguridad/break-glass", map[string]any{
		"paciente_id":      pat.ID,
		"motivo":           "Urgencia médica: paciente inconsciente requiere revisión inmediata de alergias",
		"duration_minutes": 30,
	}).AssertCreated()
	authed.GetJSON("/api/v1/seguridad/break-glass").AssertOK()
	authed.GetJSON("/api/v1/seguridad/dispositivos").AssertOK()
}
