package mercadopago

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/integrations"
	"app/legacy"
	"app/models"
	"app/security"
	"app/support"
	"app/tenancy"
)

const maxMPWebhookBody = 1 << 20

type storeTerminalRequest struct {
	DeviceID      string `json:"device_id"`
	Label         string `json:"label"`
	OperatingMode string `json:"operating_mode"`
}

type toggleTerminalRequest struct {
	IsActive security.FlexBool `json:"is_active"`
}

type checkoutPlanRequest struct {
	PlanID security.FlexInt64 `json:"plan_id"`
	Ciclo  string             `json:"ciclo"`
}

type pointChargeRequest struct {
	DeviceID  string             `json:"device_id"`
	Concept   string             `json:"concept"`
	AmountMXN security.FlexFloat `json:"amount_mxn"`
}

func canManageMercadoPago(r *web.Request) bool {
	u := models.CurrentUser(r)
	if u == nil {
		return false
	}
	if _, inSupport := support.FromContext(r); inSupport {
		allowed, err := security.HasPermission(r, u, "seguridad.manage")
		return err == nil && allowed
	}
	role := strings.ToLower(strings.TrimSpace(u.Role))
	if role == "superadmin" || role == "super_admin" || role == "tenant_admin" || role == "admin" {
		return true
	}
	allowed, err := security.HasPermission(r, u, "seguridad.manage")
	return err == nil && allowed
}

func requestBaseURL(r *web.Request) string {
	scheme := "https"
	if strings.HasPrefix(r.Host, "localhost") || strings.HasPrefix(r.Host, "127.0.0.1") {
		scheme = "http"
	}
	if r.Host == "" {
		return "https://omniaclinical.hexalux.mx"
	}
	return scheme + "://" + r.Host
}

func Index(r *web.Request) *web.Response {
	tenant, ok := tenancy.FromContext(r)
	if !ok {
		return web.Abort(http.StatusForbidden)
	}
	conn, _ := actions.GetTenantMercadoPagoConnection(r, tenant.ID)
	terminals, _ := actions.ListTenantTerminals(r, tenant.ID)
	orders, _ := actions.ListTenantMercadoPagoOrders(r, tenant.ID, 30)
	planes, _ := legacy.ListAdminPlanes(r)

	oauthReady := integrations.GetPlatformSetting(r, "MERCADO_PAGO_CLIENT_ID") != "" &&
		integrations.GetPlatformSetting(r, "MERCADO_PAGO_CLIENT_SECRET") != ""
	checkoutReady := integrations.GetPlatformSetting(r, "MERCADO_PAGO_ACCESS_TOKEN") != ""

	return inertia.Render("Settings/MercadoPago", inertia.Props{
		"connection":     conn,
		"terminals":      terminals,
		"orders":         orders,
		"planes":         planes,
		"oauth_ready":    oauthReady,
		"checkout_ready": checkoutReady,
		"mp_status":      r.URL.Query().Get("mp"),
	})
}

func StartOAuth(r *web.Request) *web.Response {
	tenant, ok := tenancy.FromContext(r)
	if !ok {
		return web.Abort(http.StatusForbidden)
	}
	verifier, challenge, err := actions.GeneratePKCEPair()
	if err != nil {
		return web.Fail(err)
	}
	var nb [16]byte
	_, _ = rand.Read(nb[:])
	state := hex.EncodeToString(nb[:])

	redirectURI := integrations.GetPlatformSetting(r, "MERCADO_PAGO_OAUTH_REDIRECT_URI")
	if redirectURI == "" {
		redirectURI = requestBaseURL(r) + "/api/tenants/integrations/mercadopago/oauth/callback"
	}
	authURL, err := actions.BuildMercadoPagoOAuthURL(r, state, challenge, redirectURI)
	if err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Redirect("/configuracion/mercadopago")
	}

	cookie := &http.Cookie{
		Name:     "omnia_mp_oauth",
		Value:    state + ":" + verifier,
		Path:     "/",
		HttpOnly: true,
		Secure:   strings.HasPrefix(strings.ToLower(requestBaseURL(r)), "https://"),
		SameSite: http.SameSiteLaxMode,
		MaxAge:   600,
	}
	_ = tenant
	return web.Redirect(authURL).WithHeader("Set-Cookie", cookie.String())
}

func OAuthCallback(r *web.Request) *web.Response {
	code := strings.TrimSpace(r.URL.Query().Get("code"))
	state := strings.TrimSpace(r.URL.Query().Get("state"))
	c, err := r.Cookie("omnia_mp_oauth")
	if code == "" || state == "" || err != nil {
		inertia.Flash(r, "toast", "Callback OAuth de Mercado Pago incompleto.")
		return web.Redirect("/configuracion/mercadopago?mp=error")
	}
	parts := strings.SplitN(c.Value, ":", 3)
	if len(parts) < 2 || parts[0] != state {
		return web.Abort(http.StatusUnauthorized)
	}
	user := models.CurrentUser(r)
	if user == nil || user.TenantID == nil || *user.TenantID <= 0 {
		return web.Redirect("/login")
	}
	if !canManageMercadoPago(r) {
		return web.Abort(http.StatusForbidden)
	}
	redirectURI := integrations.GetPlatformSetting(r, "MERCADO_PAGO_OAUTH_REDIRECT_URI")
	if redirectURI == "" {
		redirectURI = requestBaseURL(r) + "/api/tenants/integrations/mercadopago/oauth/callback"
	}
	if _, err := actions.ExchangeMercadoPagoOAuthCode(r, *user.TenantID, code, parts[1], redirectURI); err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Redirect("/configuracion/mercadopago?mp=error")
	}
	inertia.Flash(r, "toast", "Cuenta de Mercado Pago conectada vía OAuth PKCE.")
	return web.Redirect("/configuracion/mercadopago?mp=connected")
}

func StoreTerminal(r *web.Request) *web.Response {
	if !canManageMercadoPago(r) {
		return web.Abort(http.StatusForbidden)
	}
	tenant, ok := tenancy.FromContext(r)
	if !ok {
		return web.Abort(http.StatusForbidden)
	}
	form, err := r.Bind[storeTerminalRequest]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := actions.UpsertTenantTerminal(r, tenant.ID, form.DeviceID, form.Label, form.OperatingMode); err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Invalid("device_id", err.Error())
	}
	inertia.Flash(r, "toast", "Terminal Point guardada.")
	return web.Redirect("/configuracion/mercadopago")
}

func ToggleTerminal(r *web.Request) *web.Response {
	if !canManageMercadoPago(r) {
		return web.Abort(http.StatusForbidden)
	}
	tenant, ok := tenancy.FromContext(r)
	if !ok {
		return web.Abort(http.StatusForbidden)
	}
	id, err := r.PathInt("id")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Bind[toggleTerminalRequest]()
	if err != nil {
		return web.Fail(err)
	}
	_ = actions.ToggleTenantTerminal(r, tenant.ID, id, bool(form.IsActive))
	return web.Redirect("/configuracion/mercadopago")
}

func CreatePlanCheckout(r *web.Request) *web.Response {
	if !canManageMercadoPago(r) {
		return web.Abort(http.StatusForbidden)
	}
	tenant, ok := tenancy.FromContext(r)
	if !ok {
		return web.Abort(http.StatusForbidden)
	}
	form, err := r.Bind[checkoutPlanRequest]()
	if err != nil {
		return web.Fail(err)
	}
	order, err := actions.CreateSubscriptionCheckoutPro(r, tenant.ID, int64(form.PlanID), form.Ciclo, requestBaseURL(r))
	if err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Redirect("/configuracion/mercadopago")
	}
	if order.InitPoint != nil && *order.InitPoint != "" {
		return inertia.Location(*order.InitPoint)
	}
	inertia.Flash(r, "toast", "Preferencia Checkout Pro creada: "+order.ExternalReference)
	return web.Redirect("/configuracion/mercadopago")
}

func CreatePointCharge(r *web.Request) *web.Response {
	if !canManageMercadoPago(r) {
		return web.Abort(http.StatusForbidden)
	}
	tenant, ok := tenancy.FromContext(r)
	if !ok {
		return web.Abort(http.StatusForbidden)
	}
	form, err := r.Bind[pointChargeRequest]()
	if err != nil {
		return web.Fail(err)
	}
	order, err := actions.CreateTenantPointCharge(r, tenant.ID, form.DeviceID, form.Concept, float64(form.AmountMXN))
	if err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Invalid("amount_mxn", err.Error())
	}
	inertia.Flash(r, "toast", "Cobro enviado a terminal Point ("+order.ExternalReference+").")
	return web.Redirect("/configuracion/mercadopago")
}

func GlobalWebhook(r *web.Request) *web.Response {
	secret := integrations.GetPlatformSetting(r, "MERCADO_PAGO_WEBHOOK_SIGNING_SECRET")
	if secret == "" {
		return web.Abort(http.StatusUnauthorized)
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, maxMPWebhookBody+1))
	if err != nil || len(body) > maxMPWebhookBody {
		return web.Abort(http.StatusUnauthorized)
	}
	var payload struct {
		Type string `json:"type"`
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	_ = json.Unmarshal(body, &payload)
	dataID := strings.TrimSpace(r.URL.Query().Get("data.id"))
	if dataID == "" {
		dataID = strings.TrimSpace(payload.Data.ID)
	}
	reqID := strings.TrimSpace(r.Header.Get("X-Request-Id"))
	sig := strings.TrimSpace(r.Header.Get("X-Signature"))
	if !actions.VerifyMercadoPagoSignature(dataID, reqID, sig, secret) {
		return web.Abort(http.StatusUnauthorized)
	}
	if err := actions.ReconcileMercadoPagoWebhook(r, payload.Type, dataID); err != nil {
		return web.JSON(map[string]any{"received": false, "error": err.Error()}).WithStatus(http.StatusBadGateway)
	}
	return web.JSON(map[string]bool{"received": true})
}
