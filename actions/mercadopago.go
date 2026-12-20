package actions

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.laravel.com/db"

	"app/integrations"
	"app/legacy"
	"app/security"
	"app/tenancy"
)

var (
	digitsOnlyRE = regexp.MustCompile(`^\d+$`)
	hex64RE      = regexp.MustCompile(`^[a-fA-F0-9]{64}$`)
)

// VerifyMercadoPagoSignature verifies Mercado Pago's x-signature header using the
// HMAC-SHA256 manifest: id:<lower(dataId)>;request-id:<requestId>;ts:<timestamp>;
func VerifyMercadoPagoSignature(dataID, requestID, signatureHeader, secret string) bool {
	if strings.TrimSpace(dataID) == "" || strings.TrimSpace(requestID) == "" || strings.TrimSpace(signatureHeader) == "" || strings.TrimSpace(secret) == "" {
		return false
	}
	parts := map[string]string{}
	for _, part := range strings.Split(signatureHeader, ",") {
		idx := strings.IndexByte(part, '=')
		if idx <= 0 {
			continue
		}
		k := strings.TrimSpace(part[:idx])
		v := strings.TrimSpace(part[idx+1:])
		if k != "" && v != "" {
			parts[k] = v
		}
	}
	ts := parts["ts"]
	v1 := parts["v1"]
	if !digitsOnlyRE.MatchString(ts) || !hex64RE.MatchString(v1) {
		return false
	}
	manifest := fmt.Sprintf("id:%s;request-id:%s;ts:%s;", strings.ToLower(strings.TrimSpace(dataID)), strings.TrimSpace(requestID), ts)
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(manifest))
	expected := mac.Sum(nil)
	provided, err := hex.DecodeString(v1)
	if err != nil {
		return false
	}
	return hmac.Equal(provided, expected)
}

type TenantMercadoPagoConnection struct {
	ID                int64      `json:"id" db:"id"`
	TenantID          int64      `json:"tenant_id" db:"tenant_id"`
	ExternalAccountID *string    `json:"external_account_id" db:"external_account_id"`
	Environment       string     `json:"environment" db:"environment"`
	Scope             *string    `json:"scope" db:"scope"`
	ExpiresAt         *time.Time `json:"expires_at" db:"expires_at"`
	Status            string     `json:"status" db:"status"`
	UpdatedAt         time.Time  `json:"updated_at" db:"updated_at"`
}

type TenantPaymentTerminal struct {
	ID            int64  `json:"id" db:"id"`
	TenantID      int64  `json:"tenant_id" db:"tenant_id"`
	DeviceID      string `json:"device_id" db:"device_id"`
	Label         string `json:"label" db:"label"`
	OperatingMode string `json:"operating_mode" db:"operating_mode"`
	IsActive      bool   `json:"is_active" db:"is_active"`
}

type MercadoPagoOrder struct {
	ID                int64     `json:"id" db:"id"`
	TenantID          int64     `json:"tenant_id" db:"tenant_id"`
	Kind              string    `json:"kind" db:"kind"`
	ExternalReference string    `json:"external_reference" db:"external_reference"`
	MPResourceID      *string   `json:"mp_resource_id" db:"mp_resource_id"`
	AmountMXN         float64   `json:"amount_mxn" db:"amount_mxn"`
	Status            string    `json:"status" db:"status"`
	InitPoint         *string   `json:"init_point" db:"init_point"`
	TerminalDeviceID  *string   `json:"terminal_device_id" db:"terminal_device_id"`
	SuscripcionID     *int64    `json:"suscripcion_id" db:"suscripcion_id"`
	PlanID            *int64    `json:"plan_id" db:"plan_id"`
	Ciclo             *string   `json:"ciclo" db:"ciclo"`
	Months            int       `json:"months" db:"months"`
	CreatedAt         time.Time `json:"created_at" db:"created_at"`
}

func GeneratePKCEPair() (verifier, challenge string, err error) {
	b := make([]byte, 48)
	if _, err = rand.Read(b); err != nil {
		return "", "", err
	}
	verifier = base64.RawURLEncoding.EncodeToString(b)
	sum := sha256.Sum256([]byte(verifier))
	challenge = base64.RawURLEncoding.EncodeToString(sum[:])
	return verifier, challenge, nil
}

func BuildMercadoPagoOAuthURL(ctx context.Context, state, codeChallenge, redirectURI string) (string, error) {
	clientID := integrations.GetPlatformSetting(ctx, "MERCADO_PAGO_CLIENT_ID")
	if clientID == "" {
		return "", errors.New("falta configurar MERCADO_PAGO_CLIENT_ID en /admin → Integraciones Globales")
	}
	if strings.TrimSpace(redirectURI) == "" {
		redirectURI = integrations.GetPlatformSetting(ctx, "MERCADO_PAGO_OAUTH_REDIRECT_URI")
	}
	params := url.Values{}
	params.Set("client_id", clientID)
	params.Set("response_type", "code")
	params.Set("platform_id", "mp")
	params.Set("scope", "offline_access read write")
	params.Set("state", state)
	params.Set("redirect_uri", redirectURI)
	params.Set("code_challenge", codeChallenge)
	params.Set("code_challenge_method", "S256")
	return "https://auth.mercadopago.com/authorization?" + params.Encode(), nil
}

func ExchangeMercadoPagoOAuthCode(ctx context.Context, tenantID int64, code, codeVerifier, redirectURI string) (TenantMercadoPagoConnection, error) {
	clientID := integrations.GetPlatformSetting(ctx, "MERCADO_PAGO_CLIENT_ID")
	clientSecret := integrations.GetPlatformSetting(ctx, "MERCADO_PAGO_CLIENT_SECRET")
	if clientID == "" || clientSecret == "" {
		return TenantMercadoPagoConnection{}, errors.New("credenciales OAuth de Mercado Pago incompletas en /admin → Integraciones Globales")
	}
	payload, _ := json.Marshal(map[string]string{
		"client_id":     clientID,
		"client_secret": clientSecret,
		"grant_type":    "authorization_code",
		"code":          code,
		"redirect_uri":  redirectURI,
		"code_verifier": codeVerifier,
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.mercadopago.com/oauth/token", bytes.NewReader(payload))
	if err != nil {
		return TenantMercadoPagoConnection{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	resp, err := (&http.Client{Timeout: 15 * time.Second}).Do(req)
	if err != nil {
		return TenantMercadoPagoConnection{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return TenantMercadoPagoConnection{}, fmt.Errorf("Mercado Pago rechazó el intercambio OAuth (HTTP %d)", resp.StatusCode)
	}
	var tok struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
		ExpiresIn    int    `json:"expires_in"`
		Scope        string `json:"scope"`
		UserID       int64  `json:"user_id"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&tok); err != nil {
		return TenantMercadoPagoConnection{}, err
	}
	encAccess, err := security.EncryptVersioned(tok.AccessToken)
	if err != nil {
		return TenantMercadoPagoConnection{}, err
	}
	var encRefresh *string
	if tok.RefreshToken != "" {
		if r, rerr := security.EncryptVersioned(tok.RefreshToken); rerr == nil {
			encRefresh = &r
		}
	}
	var expAt *time.Time
	if tok.ExpiresIn > 0 {
		t := time.Now().UTC().Add(time.Duration(tok.ExpiresIn) * time.Second)
		expAt = &t
	}
	env := integrations.GetPlatformSetting(ctx, "MERCADO_PAGO_ENVIRONMENT")
	if env != "production" {
		env = "sandbox"
	}
	acctID := ""
	if tok.UserID > 0 {
		acctID = fmt.Sprintf("%d", tok.UserID)
	}
	var out TenantMercadoPagoConnection
	err = tenancy.RunInTenant(ctx, tenantID, nil, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.SelectOne[TenantMercadoPagoConnection](txCtx,
			`insert into public.tenant_mercadopago_connections
			 (tenant_id, external_account_id, environment, access_token_enc, refresh_token_enc, scope, expires_at, status, created_at, updated_at)
			 values (?, nullif(?, ''), ?, ?, ?, nullif(?, ''), ?, 'connected', now(), now())
			 on conflict (tenant_id) do update set
			   external_account_id = excluded.external_account_id,
			   environment = excluded.environment,
			   access_token_enc = excluded.access_token_enc,
			   refresh_token_enc = coalesce(excluded.refresh_token_enc, tenant_mercadopago_connections.refresh_token_enc),
			   scope = excluded.scope,
			   expires_at = excluded.expires_at,
			   status = 'connected',
			   updated_at = now()
			 returning id, tenant_id, external_account_id, environment, scope, expires_at, status, updated_at`,
			tenantID, acctID, env, encAccess, encRefresh, tok.Scope, expAt,
		)
		return qerr
	})
	return out, err
}

func GetTenantMercadoPagoConnection(ctx context.Context, tenantID int64) (*TenantMercadoPagoConnection, error) {
	var out TenantMercadoPagoConnection
	err := tenancy.RunInTenant(ctx, tenantID, nil, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.SelectOne[TenantMercadoPagoConnection](txCtx,
			`select id, tenant_id, external_account_id, environment, scope, expires_at, status, updated_at
			 from public.tenant_mercadopago_connections
			 where tenant_id = ? limit 1`,
			tenantID,
		)
		return qerr
	})
	if err != nil {
		if db.IsNotFound(err) {
			return nil, nil
		}
		return nil, err
	}
	return &out, nil
}

func ListTenantTerminals(ctx context.Context, tenantID int64) ([]TenantPaymentTerminal, error) {
	var out []TenantPaymentTerminal
	err := tenancy.RunInTenant(ctx, tenantID, nil, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.Select[TenantPaymentTerminal](txCtx,
			`select id, tenant_id, device_id, label, operating_mode, is_active
			 from public.tenant_payment_terminals
			 where tenant_id = ? order by id asc`,
			tenantID,
		)
		return qerr
	})
	return out, err
}

func UpsertTenantTerminal(ctx context.Context, tenantID int64, deviceID, label, mode string) (TenantPaymentTerminal, error) {
	dev := strings.TrimSpace(deviceID)
	lbl := strings.TrimSpace(label)
	if dev == "" || lbl == "" {
		return TenantPaymentTerminal{}, errors.New("device_id y etiqueta de terminal son obligatorios")
	}
	m := strings.ToUpper(strings.TrimSpace(mode))
	if m != "STANDALONE" {
		m = "PDV"
	}
	var out TenantPaymentTerminal
	err := tenancy.RunInTenant(ctx, tenantID, nil, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.SelectOne[TenantPaymentTerminal](txCtx,
			`insert into public.tenant_payment_terminals (tenant_id, device_id, label, operating_mode, is_active, created_at, updated_at)
			 values (?, ?, ?, ?, true, now(), now())
			 on conflict (tenant_id, device_id) do update set
			   label = excluded.label,
			   operating_mode = excluded.operating_mode,
			   is_active = true,
			   updated_at = now()
			 returning id, tenant_id, device_id, label, operating_mode, is_active`,
			tenantID, dev, lbl, m,
		)
		return qerr
	})
	return out, err
}

func ToggleTenantTerminal(ctx context.Context, tenantID, terminalID int64, active bool) error {
	return tenancy.RunInTenant(ctx, tenantID, nil, func(txCtx context.Context) error {
		_, err := db.Exec(txCtx,
			`update public.tenant_payment_terminals set is_active = ?, updated_at = now() where tenant_id = ? and id = ?`,
			active, tenantID, terminalID,
		)
		return err
	})
}

func ListTenantMercadoPagoOrders(ctx context.Context, tenantID int64, limit int) ([]MercadoPagoOrder, error) {
	if limit <= 0 || limit > 100 {
		limit = 30
	}
	var out []MercadoPagoOrder
	err := tenancy.RunInTenant(ctx, tenantID, nil, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.Select[MercadoPagoOrder](txCtx,
			`select id, tenant_id, kind, external_reference, mp_resource_id,
			        coalesce(amount_mxn,0)::float8 as amount_mxn, status, init_point,
			        terminal_device_id, suscripcion_id, plan_id, ciclo, months, created_at
			 from public.mercadopago_payment_orders
			 where tenant_id = ? order by created_at desc, id desc limit ?`,
			tenantID, limit,
		)
		return qerr
	})
	return out, err
}

func CreateSubscriptionCheckoutPro(ctx context.Context, tenantID, planID int64, ciclo, returnBaseURL string) (MercadoPagoOrder, error) {
	platformToken := integrations.GetPlatformSetting(ctx, "MERCADO_PAGO_ACCESS_TOKEN")
	if platformToken == "" {
		return MercadoPagoOrder{}, errors.New("falta configurar MERCADO_PAGO_ACCESS_TOKEN en /admin → Integraciones Globales")
	}
	c := strings.ToLower(strings.TrimSpace(ciclo))
	months := 1
	if c == "anual" {
		months = 12
	} else {
		c = "mensual"
	}
	price, err := legacy.ComputePlanPrice(ctx, planID, c)
	if err != nil || price <= 0 {
		return MercadoPagoOrder{}, errors.New("no se encontró precio válido para el plan seleccionado")
	}

	type subRow struct {
		ID            int64   `db:"id"`
		PlanID        int64   `db:"plan_id"`
		PrecioPactado float64 `db:"precio_pactado"`
	}
	s, serr := db.SelectOne[subRow](legacy.Conn(ctx),
		`select id, plan_id, coalesce(precio_pactado,0)::float8 as precio_pactado from public.suscripciones where tenant_id = ? order by id desc limit 1`, tenantID,
	)
	if serr != nil {
		return MercadoPagoOrder{}, errors.New("no existe una suscripción activa para renovar")
	}
	if s.PlanID != planID {
		return MercadoPagoOrder{}, errors.New("el plan seleccionado no coincide con la suscripción actual; solicita un cambio de plan a soporte")
	}
	id := s.ID
	subID := &id
	// Allow negotiated price for Corporativo On-Premise when configured on subscription.
	if s.PrecioPactado > 0 {
		type slugRow struct {
			Slug string `db:"slug"`
		}
		if pr, perr := db.SelectOne[slugRow](legacy.Conn(ctx), `select slug from public.planes where id = ?`, planID); perr == nil && pr.Slug == "corporativo-on-premise" {
			price = s.PrecioPactado
		}
	}

	extRef := fmt.Sprintf("OMNIA-SUB-%d-%d-%s", tenantID, planID, uuid.NewString()[:8])
	base := strings.TrimRight(strings.TrimSpace(returnBaseURL), "/")
	prefBody, _ := json.Marshal(map[string]any{
		"items": []map[string]any{
			{
				"title":       fmt.Sprintf("Omnia Clinical — Plan #%d (%s)", planID, c),
				"quantity":    1,
				"currency_id": "MXN",
				"unit_price":  price,
			},
		},
		"external_reference": extRef,
		"back_urls": map[string]string{
			"success": base + "/configuracion/mercadopago?mp=success",
			"failure": base + "/configuracion/mercadopago?mp=failure",
			"pending": base + "/configuracion/mercadopago?mp=pending",
		},
		"auto_return": "approved",
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.mercadopago.com/checkout/preferences", bytes.NewReader(prefBody))
	if err != nil {
		return MercadoPagoOrder{}, err
	}
	req.Header.Set("Authorization", "Bearer "+platformToken)
	req.Header.Set("Content-Type", "application/json")
	resp, err := (&http.Client{Timeout: 15 * time.Second}).Do(req)
	if err != nil {
		return MercadoPagoOrder{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return MercadoPagoOrder{}, fmt.Errorf("Mercado Pago Checkout Pro devolvió HTTP %d", resp.StatusCode)
	}
	var mpResp struct {
		ID               string `json:"id"`
		InitPoint        string `json:"init_point"`
		SandboxInitPoint string `json:"sandbox_init_point"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&mpResp); err != nil {
		return MercadoPagoOrder{}, err
	}
	initPoint := mpResp.InitPoint
	if integrations.GetPlatformSetting(ctx, "MERCADO_PAGO_ENVIRONMENT") != "production" && mpResp.SandboxInitPoint != "" {
		initPoint = mpResp.SandboxInitPoint
	}

	var out MercadoPagoOrder
	err = tenancy.RunInTenant(ctx, tenantID, nil, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.SelectOne[MercadoPagoOrder](txCtx,
			`insert into public.mercadopago_payment_orders
			 (tenant_id, kind, external_reference, mp_resource_id, amount_mxn, status, init_point,
			  suscripcion_id, plan_id, ciclo, months, created_at, updated_at)
			 values (?, 'subscription_checkout', ?, nullif(?, ''), ?, 'pending', nullif(?, ''), ?, ?, ?, ?, now(), now())
			 returning id, tenant_id, kind, external_reference, mp_resource_id,
			           coalesce(amount_mxn,0)::float8 as amount_mxn, status, init_point,
			           terminal_device_id, suscripcion_id, plan_id, ciclo, months, created_at`,
			tenantID, extRef, mpResp.ID, price, initPoint, subID, planID, c, months,
		)
		return qerr
	})
	return out, err
}

func CreateTenantPointCharge(ctx context.Context, tenantID int64, deviceID, concept string, amountMXN float64) (MercadoPagoOrder, error) {
	if amountMXN <= 0 || strings.TrimSpace(deviceID) == "" {
		return MercadoPagoOrder{}, errors.New("terminal y monto positivo son obligatorios")
	}
	type tokRow struct {
		Enc *string `db:"access_token_enc"`
	}
	var enc string
	_ = tenancy.RunInTenant(ctx, tenantID, nil, func(txCtx context.Context) error {
		if r, err := db.SelectOne[tokRow](txCtx, `select access_token_enc from public.tenant_mercadopago_connections where tenant_id = ? limit 1`, tenantID); err == nil && r.Enc != nil {
			enc = strings.TrimSpace(*r.Enc)
		}
		return nil
	})
	if enc == "" {
		return MercadoPagoOrder{}, errors.New("primero conecta tu cuenta de Mercado Pago vía OAuth")
	}
	accessToken, err := security.DecryptVersioned(enc)
	if err != nil {
		return MercadoPagoOrder{}, errors.New("no se pudo descifrar el token de Mercado Pago de la clínica")
	}

	extRef := fmt.Sprintf("OMNIA-POS-%d-%s", tenantID, uuid.NewString()[:8])
	desc := strings.TrimSpace(concept)
	if desc == "" {
		desc = "Cobro Omnia Clinical"
	}
	body, _ := json.Marshal(map[string]any{
		"amount":             int64(amountMXN*100 + 0.5),
		"description":        desc,
		"external_reference": extRef,
	})
	urlStr := fmt.Sprintf("https://api.mercadopago.com/point/integration-api/devices/%s/payment-intents", url.PathEscape(strings.TrimSpace(deviceID)))
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, urlStr, bytes.NewReader(body))
	if err != nil {
		return MercadoPagoOrder{}, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Content-Type", "application/json")
	resp, err := (&http.Client{Timeout: 15 * time.Second}).Do(req)
	if err != nil {
		return MercadoPagoOrder{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return MercadoPagoOrder{}, fmt.Errorf("Mercado Pago Point devolvió HTTP %d", resp.StatusCode)
	}
	var mpResp struct {
		ID string `json:"id"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&mpResp)

	var out MercadoPagoOrder
	err = tenancy.RunInTenant(ctx, tenantID, nil, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.SelectOne[MercadoPagoOrder](txCtx,
			`insert into public.mercadopago_payment_orders
			 (tenant_id, kind, external_reference, mp_resource_id, amount_mxn, status, terminal_device_id, months, created_at, updated_at)
			 values (?, 'point_order', ?, nullif(?, ''), ?, 'pending', ?, 1, now(), now())
			 returning id, tenant_id, kind, external_reference, mp_resource_id,
			           coalesce(amount_mxn,0)::float8 as amount_mxn, status, init_point,
			           terminal_device_id, suscripcion_id, plan_id, ciclo, months, created_at`,
			tenantID, extRef, mpResp.ID, amountMXN, strings.TrimSpace(deviceID),
		)
		return qerr
	})
	return out, err
}

// ReconcileMercadoPagoWebhook fetches the authoritative payment status from Mercado Pago API
// before updating local orders or extending subscriptions (never trusts webhook payload blindly).
func ReconcileMercadoPagoWebhook(ctx context.Context, topic, resourceID string) error {
	if strings.TrimSpace(resourceID) == "" {
		return nil
	}
	platformToken := integrations.GetPlatformSetting(ctx, "MERCADO_PAGO_ACCESS_TOKEN")
	if platformToken == "" {
		return nil
	}
	if strings.ToLower(topic) != "payment" {
		return nil
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.mercadopago.com/v1/payments/"+url.PathEscape(resourceID), nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+platformToken)
	resp, err := (&http.Client{Timeout: 12 * time.Second}).Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 500 || resp.StatusCode == http.StatusTooManyRequests {
		return fmt.Errorf("Mercado Pago devolvió HTTP %d", resp.StatusCode)
	}
	if resp.StatusCode >= 300 {
		return nil
	}
	var pay struct {
		ID                int64   `json:"id"`
		Status            string  `json:"status"`
		ExternalReference string  `json:"external_reference"`
		TransactionAmount float64 `json:"transaction_amount"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&pay); err != nil || pay.ExternalReference == "" {
		return nil
	}

	payStatus := strings.ToLower(pay.Status)
	existing, err := db.SelectOne[MercadoPagoOrder](ctx,
		`select id, tenant_id, kind, external_reference, mp_resource_id,
		        coalesce(amount_mxn,0)::float8 as amount_mxn, status, init_point,
		        terminal_device_id, suscripcion_id, plan_id, ciclo, months, created_at
		 from public.mercadopago_payment_orders
		 where external_reference = ? and status <> 'approved'
		 limit 1`,
		pay.ExternalReference,
	)
	if err != nil {
		return nil
	}
	if existing.Kind == "subscription_checkout" && payStatus == "approved" && existing.SuscripcionID != nil {
		amt := pay.TransactionAmount
		if _, perr := legacy.RecordSubscriptionPayment(ctx, legacy.RecordSubscriptionPaymentInput{
			SuscripcionID: *existing.SuscripcionID,
			Months:        existing.Months,
			AmountMXN:     &amt,
			Method:        "mercadopago",
			Reference:     fmt.Sprintf("MP-%d", pay.ID),
			Notes:         "Pago acreditado vía Checkout Pro webhook",
		}); perr != nil {
			return fmt.Errorf("record subscription payment: %w", perr)
		}
	}
	_, err = db.Exec(ctx,
		`update public.mercadopago_payment_orders
		 set status = ?, mp_resource_id = ?, updated_at = now()
		 where id = ? and status <> 'approved'`,
		payStatus, fmt.Sprintf("%d", pay.ID), existing.ID,
	)
	return err
}
