package feature_test

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	cfdi "app/billing"
	"app/database/factories"
	"app/legacy"
	"app/models"
	"app/tests"
)

func TestPhase44FacturacionFormasDigitalesProdGuardAndXML(t *testing.T) {
	// 1. Production guard: PAC_MODE=simulation or empty MUST fail closed when APP_ENV=production
	prodClient := &cfdi.PACClient{Mode: "simulation", AppEnv: "production"}
	if _, err := prodClient.Stamp(t.Context(), cfdi.StampRequest{XMLSellado: "<cfdi:Comprobante/>"}); !errors.Is(err, cfdi.ErrSimulationNotAllowedInProd) {
		t.Fatalf("expected ErrSimulationNotAllowedInProd on Stamp, got %v", err)
	}
	if _, err := prodClient.Cancel(t.Context(), cfdi.CancelRequest{UUIDSAT: "11111111-1111-1111-1111-111111111111", Motivo: "02"}); !errors.Is(err, cfdi.ErrSimulationNotAllowedInProd) {
		t.Fatalf("expected ErrSimulationNotAllowedInProd on Cancel, got %v", err)
	}

	// 2. FormasDigitales SOAP adapter verified against mock SOAP server
	const mockUUID = "A1B2C3D4-E5F6-4789-ABCD-0123456789AB"
	soapServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "cancel") {
			w.Header().Set("Content-Type", "text/xml; charset=utf-8")
			_, _ = w.Write([]byte(`<soap:Envelope><soap:Body><Cancelacion40_1Response><return><estatus>201</estatus></return></Cancelacion40_1Response></soap:Body></soap:Envelope>`))
			return
		}
		w.Header().Set("Content-Type", "text/xml; charset=utf-8")
		_, _ = w.Write([]byte(fmt.Sprintf(`<soap:Envelope><soap:Body><TimbrarCFDIV2Response><return><xmlTimbrado><![CDATA[<cfdi:Comprobante><tfd:TimbreFiscalDigital UUID="%s"/></cfdi:Comprobante>]]></xmlTimbrado></return></TimbrarCFDIV2Response></soap:Body></soap:Envelope>`, mockUUID)))
	}))
	defer soapServer.Close()

	fdClient := &cfdi.PACClient{
		Mode:   "formas_digitales",
		AppEnv: "production",
		FormasDigitales: cfdi.FormasDigitalesConfig{
			User:      "demo_user",
			Password:  "demo_pass",
			StampURL:  soapServer.URL + "/stamp",
			CancelURL: soapServer.URL + "/cancel",
		},
		HTTPClient: soapServer.Client(),
	}
	res, err := fdClient.Stamp(t.Context(), cfdi.StampRequest{XMLSellado: "<cfdi:Comprobante/>"})
	if err != nil {
		t.Fatalf("FormasDigitales Stamp failed: %v", err)
	}
	if res.UUIDSAT != mockUUID || res.Provider != "FormasDigitales" {
		t.Fatalf("unexpected FormasDigitales result: %+v", res)
	}
	cancelRes, err := fdClient.Cancel(t.Context(), cfdi.CancelRequest{UUIDSAT: mockUUID, Motivo: "02"})
	if err != nil || cancelRes.Status != "cancelled" {
		t.Fatalf("FormasDigitales Cancel failed: %+v err=%v", cancelRes, err)
	}

	// 3. Web routes: XML download, product search, and CFDI cancellation on omnia_medical
	client := tests.New(t)
	ctx := client.Context()

	tenant := models.Tenant{Name: "Clínica Facturación 4.4", IsActive: true, Estado: "activo"}
	if err := model.Create(ctx, &tenant); err != nil {
		t.Fatal(err)
	}
	user := client.Create(factories.User)
	_ = model.Update(ctx, &user, db.Values{"tenant_id": tenant.ID, "role": "admin"})
	user, _ = model.Find[models.User](ctx, user.ID)
	grantFullAccess(ctx, tenant.ID, user.ID)
	seedLegacyTenantAndUser(t, ctx, tenant, user)

	_, _ = legacy.CreateArticuloGeneral(ctx, tenant.ID, "CONS-44", "Consulta Especialidad 4.4", "consulta", 950.00)
	comp, err := legacy.CreateFacturacionComprobante(ctx, tenant.ID, user.ID, legacy.CreateComprobanteInput{
		ReceiverRFC:          "XAXX010101000",
		ReceiverName:         "PUBLICO EN GENERAL",
		ReceiverPostalCode:   "06600",
		ReceiverFiscalRegime: "616",
		UseCFDI:              "S01",
		Description:          "Consulta Especialidad 4.4",
		Amount:               950.00,
		Serie:                "F",
		Folio:                "4401",
		UUIDSAT:              mockUUID,
		XMLTimbrado:          `<cfdi:Comprobante Version="4.0"><tfd:TimbreFiscalDigital UUID="` + mockUUID + `"/></cfdi:Comprobante>`,
		Provider:             "FormasDigitales",
	})
	if err != nil {
		t.Fatalf("CreateFacturacionComprobante: %v", err)
	}

	// Product search
	client.ActingAs(&user).GetJSON("/facturacion/cfdi/search-productos?q=Especialidad").
		AssertOK().AssertSee("Consulta Especialidad 4.4")

	// XML download
	xmlResp := client.ActingAs(&user).Get(fmt.Sprintf("/facturacion/comprobantes/%d/xml", comp.ID)).AssertOK()
	if !strings.Contains(xmlResp.Header.Get("Content-Type"), "application/xml") {
		t.Errorf("expected application/xml content-type, got %q", xmlResp.Header.Get("Content-Type"))
	}
	if !strings.Contains(xmlResp.Header.Get("Content-Disposition"), "CFDI-F-4401.xml") {
		t.Errorf("expected attachment filename CFDI-F-4401.xml, got %q", xmlResp.Header.Get("Content-Disposition"))
	}
	xmlResp.AssertSee(mockUUID)

	// Cancel CFDI via web route
	client.ActingAs(&user).Post(fmt.Sprintf("/facturacion/comprobantes/%d/cancelar", comp.ID), url.Values{
		"motivo": {"02"},
	}).AssertRedirect("/facturacion")

	after, err := legacy.GetFacturacionComprobanteXML(ctx, tenant.ID, comp.ID)
	if err != nil || after.Status != "cancelled" {
		t.Fatalf("expected comprobante status=cancelled, got %+v err=%v", after, err)
	}
}
