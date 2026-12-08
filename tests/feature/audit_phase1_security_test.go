package feature_test

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/jobs"
	"app/models"
	"app/security"
	"app/tests"
)

func TestAuditPhase1C2C3C4ScopesPermissionsNoStoreAndVersion(t *testing.T) {
	security.ResetRateLimiters()
	t.Cleanup(security.ResetRateLimiters)

	client := tests.New(t)
	ctx := client.Context()

	// 1. SemVer version exposed on /api/version and /api/healthz
	vRes := client.GetJSON("/api/version").AssertOK()
	if !strings.Contains(vRes.Body, `"app"`) || !strings.Contains(vRes.Body, `"commit"`) {
		t.Fatalf("expected SemVer app & commit in /api/version, got: %s", vRes.Body)
	}
	hRes := client.GetJSON("/api/healthz").AssertOK()
	if !strings.Contains(hRes.Body, `"version"`) {
		t.Fatalf("expected version in /api/healthz, got: %s", hRes.Body)
	}

	// 2. C4: DispatchClinicMessage MUST fail explicitly when DryRun=false (never silently mark sent)
	err := (jobs.DispatchClinicMessage{
		TenantID:  1,
		MessageID: 1,
		Channel:   "whatsapp",
		Recipient: "+523300000000",
		Body:      "Recordatorio",
		DryRun:    false,
	}).Handle(ctx)
	if !errors.Is(err, jobs.ErrMessagingChannelNotImplemented) {
		t.Fatalf("expected ErrMessagingChannelNotImplemented on non-dry-run message, got: %v", err)
	}

	// Setup tenant & users
	tenant := models.Tenant{Name: "Clínica Auditoría F1", IsActive: true, Estado: "activo"}
	_ = model.Create(ctx, &tenant)
	hashed, _ := hash.Make(ctx, "Secret2026!")

	// 3. C2: Attendance clock token (`asistencia:write`) MUST receive 403 on clinical/abasto/finanzas/facturacion/admin
	clockUser := models.User{TenantID: &tenant.ID, Name: "Reloj Checador", Email: "clock_f1@omnia.clinical", Role: "staff", Password: hashed}
	_ = model.Create(ctx, &clockUser)
	pClock := models.UserPermission{UserID: clockUser.ID, Permission: "asistencia.write"}
	_ = model.Create(ctx, &pClock)

	clockTokRes := client.PostJSON("/api/v1/auth/tokens", map[string]any{
		"email": "clock_f1@omnia.clinical", "password": "Secret2026!", "device_name": "reloj-1", "scopes": []string{"asistencia:write"},
	}).AssertCreated()
	var clockTok struct {
		AccessToken string `json:"access_token"`
	}
	_ = json.Unmarshal([]byte(clockTokRes.Body), &clockTok)
	clockClient := client.WithToken(clockTok.AccessToken)

	clockClient.GetJSON("/api/v1/clinico/notas").AssertForbidden()
	clockClient.GetJSON("/api/v1/abasto/medicamentos").AssertForbidden()
	clockClient.GetJSON("/api/v1/finanzas/cotizaciones").AssertForbidden()
	clockClient.GetJSON("/api/v1/facturacion/comprobantes").AssertForbidden()
	clockClient.GetJSON("/api/v1/seguridad/accesos").AssertForbidden()
	clockClient.GetJSON("/api/v1/certificacion/nom024/evaluar").AssertForbidden()
	clockClient.GetJSON("/api/v1/admin/overview").AssertForbidden()

	// 4. C2: User with clinico:read scope but WITHOUT expediente license -> 403; WITH license -> 200 + Cache-Control: no-store; sign -> 403
	docUser := models.User{TenantID: &tenant.ID, Name: "Dra. Lectura", Email: "read_f1@omnia.clinical", Role: "doctor", Password: hashed}
	_ = model.Create(ctx, &docUser)
	pRead := models.UserPermission{UserID: docUser.ID, Permission: "expediente.read"}
	_ = model.Create(ctx, &pRead)

	docTokRes := client.PostJSON("/api/v1/auth/tokens", map[string]any{
		"email": "read_f1@omnia.clinical", "password": "Secret2026!", "device_name": "doc-1", "scopes": []string{"clinico:read"},
	}).AssertCreated()
	var docTok struct {
		AccessToken string `json:"access_token"`
	}
	_ = json.Unmarshal([]byte(docTokRes.Body), &docTok)
	docAPI := client.WithToken(docTok.AccessToken)

	// No license yet -> 403
	docAPI.GetJSON("/api/v1/clinico/pacientes").AssertForbidden()

	// Grant expediente license -> 200 + Cache-Control: no-store
	licExp := models.TenantModule{TenantID: tenant.ID, ModuleKey: "expediente", Enabled: true}
	_ = model.Create(ctx, &licExp)

	patRes := docAPI.GetJSON("/api/v1/clinico/pacientes").AssertOK()
	if !strings.Contains(patRes.Header.Get("Cache-Control"), "no-store") {
		t.Fatalf("expected Cache-Control: no-store on clinical API, got: %q", patRes.Header.Get("Cache-Control"))
	}
	// Still cannot sign notes without clinico:sign scope -> 403
	docAPI.PostJSON("/api/v1/clinico/notas/1/firmar", map[string]any{}).AssertForbidden()

	// 5. C3: Web read-only doctor can GET /hospital & /certificacion (with no-store) but gets 403 on write/sign/discharge actions
	docWeb := client.ActingAs(&docUser)
	hospRes := docWeb.Get("/hospital").AssertOK()
	if !strings.Contains(hospRes.Header.Get("Cache-Control"), "no-store") {
		t.Fatalf("expected Cache-Control: no-store on /hospital, got: %q", hospRes.Header.Get("Cache-Control"))
	}
	docWeb.Post("/expediente/notas/1/firmar", nil).AssertForbidden()
	docWeb.Post("/hospital/admisiones/1/alta", nil).AssertForbidden()
}
