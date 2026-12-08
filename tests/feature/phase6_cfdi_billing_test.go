package feature_test

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestPhase6Cfdi40XmlSigningAndStamping(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	tenant := models.Tenant{Name: "Clínica Fiscal", IsActive: true, Estado: "activo"}
	if err := model.Create(ctx, &tenant); err != nil {
		t.Fatalf("create tenant: %v", err)
	}

	hashed, _ := hash.Make(ctx, "Secret2026!")
	user := models.User{
		TenantID: &tenant.ID,
		Name:     "CP. Jorge Mena",
		Email:    "fiscal@omnia.clinical",
		Role:     "admin",
		Password: hashed,
	}
	if err := model.Create(ctx, &user); err != nil {
		t.Fatalf("create user: %v", err)
	}

	_ = model.Create(ctx, &models.TenantModule{TenantID: tenant.ID, ModuleKey: "facturacion", Enabled: true})
	_ = model.Create(ctx, &models.UserPermission{UserID: user.ID, Permission: "facturacion.read"})
	_ = model.Create(ctx, &models.UserPermission{UserID: user.ID, Permission: "facturacion.create"})

	// Generate ephemeral RSA-2048 CSD private key for signing test.
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("rsa key: %v", err)
	}
	pkcs8, err := x509.MarshalPKCS8PrivateKey(priv)
	if err != nil {
		t.Fatalf("marshal pkcs8: %v", err)
	}
	pemStr := string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: pkcs8}))

	// 1. Save emitter fiscal profile with encrypted CSD key
	client.ActingAs(&user).Post("/facturacion/perfil", url.Values{
		"rfc":         {"OCL261204ABC"},
		"legal_name":  {"OMNIA CLINICAL SA DE CV"},
		"tax_regime":  {"601"},
		"postal_code": {"06600"},
		"csd_key_pem": {pemStr},
	}).AssertRedirect("/facturacion")

	// 2. Issue CFDI 4.0 invoice
	client.ActingAs(&user).Post("/facturacion/cfdi", url.Values{
		"receptor_rfc":    {"XAXX010101000"},
		"receptor_name":   {"PUBLICO EN GENERAL"},
		"receptor_zip":    {"06600"},
		"receptor_regime": {"616"},
		"uso_cfdi":        {"S01"},
		"description":     {"Consulta de especialidad"},
		"subtotal_cents":  {"120000"},
		"tax_cents":       {"0"},
	}).AssertRedirect("/facturacion")

	client.ActingAs(&user).Get("/facturacion").
		AssertOK().
		AssertInertia("Billing/Index").
		AssertDontSee("BEGIN PRIVATE KEY")

	inv, err := model.Query[models.CfdiInvoice]().WhereEq("tenant_id", tenant.ID).First(ctx)
	if err != nil {
		t.Fatalf("find cfdi invoice: %v", err)
	}
	if inv.UUIDSAT == nil || *inv.UUIDSAT == "" {
		t.Fatalf("expected stamped UUID SAT")
	}
	if inv.CadenaOriginal == nil || !strings.HasPrefix(*inv.CadenaOriginal, "||4.0|") {
		t.Fatalf("expected valid CFDI 4.0 cadena original, got %v", inv.CadenaOriginal)
	}
	if inv.XMLContent == nil || !strings.Contains(*inv.XMLContent, `Version="4.0"`) || !strings.Contains(*inv.XMLContent, `Sello="`) {
		t.Fatalf("expected signed CFDI 4.0 XML with Sello attribute")
	}
}
