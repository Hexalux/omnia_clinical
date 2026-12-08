package feature_test

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"net/url"
	"testing"

	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/legacy"
	"app/models"
	"app/tests"
)

func TestPhase6Cfdi40XmlSigningAndStamping(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	tenant := models.Tenant{Name: "Clínica Fiscal", IsActive: true, Estado: "activo"}
	_ = model.Create(ctx, &tenant)

	hashed, _ := hash.Make(ctx, "Secret2026!")
	user := models.User{
		TenantID: &tenant.ID,
		Name:     "CP. Jorge Mena",
		Email:    "fiscal@omnia.clinical",
		Role:     "admin",
		Password: hashed,
	}
	_ = model.Create(ctx, &user)

	grantFullAccess(ctx, tenant.ID, user.ID)
	seedLegacyTenantAndUser(t, ctx, tenant, user)

	priv, _ := rsa.GenerateKey(rand.Reader, 2048)
	pkcs8, _ := x509.MarshalPKCS8PrivateKey(priv)
	pemStr := string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: pkcs8}))

	// 1. Save emitter CSD profile in omnia_medical.public.facturacion_csd (encrypted KEY_VERSION)
	client.ActingAs(&user).Post("/facturacion/perfil", url.Values{
		"rfc":         {"OAM261204ABC"},
		"legal_name":  {"Clinica Omnia SA de CV"},
		"tax_regime":  {"601"},
		"postal_code": {"06600"},
		"csd_key_pem": {pemStr},
	}).AssertRedirect("/facturacion")

	// 2. Stamp CFDI 4.0 invoice into omnia_medical.public.facturacion_comprobantes
	client.ActingAs(&user).Post("/facturacion/cfdi", url.Values{
		"receptor_rfc":    {"XAXX010101000"},
		"receptor_name":   {"PUBLICO EN GENERAL"},
		"receptor_zip":    {"06600"},
		"receptor_regime": {"616"},
		"uso_cfdi":        {"S01"},
		"description":     {"Consulta médica de especialidad"},
		"subtotal_cents":  {"100000"},
		"tax_cents":       {"16000"},
	}).AssertRedirect("/facturacion")

	client.ActingAs(&user).Get("/facturacion").
		AssertOK().
		AssertInertia("Billing/Index").
		AssertDontSee("BEGIN PRIVATE KEY")

	comps, err := legacy.ListFacturacionComprobantes(ctx, tenant.ID, 10)
	if err != nil || len(comps) == 0 {
		t.Fatalf("find cfdi comprobante in omnia_medical: err=%v len=%d", err, len(comps))
	}
	if comps[0].UUIDSAT == nil || *comps[0].UUIDSAT == "" {
		t.Fatalf("expected non-empty UUID_SAT in omnia_medical comprobante")
	}
}
