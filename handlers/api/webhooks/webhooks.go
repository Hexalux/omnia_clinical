package webhooks

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/integrations"
	"app/models"
	"app/tenancy"
)

const maxWebhookBody = 1 << 20 // 1 MiB

type whatsappCreds struct {
	VerifyToken string `json:"verify_token"`
	AppSecret   string `json:"app_secret"`
}

type mercadoPagoCreds struct {
	WebhookSecret string `json:"webhook_secret"`
}

func findConnection(r *web.Request, provider, id string) (models.ClinicConnection, bool) {
	conn, err := model.Query[models.ClinicConnection]().
		WhereEq("provider", provider).
		WhereEq("uuid", id).
		WhereEq("is_active", true).
		First(r)
	if err != nil {
		if db.IsNotFound(err) {
			return models.ClinicConnection{}, false
		}
		return models.ClinicConnection{}, false
	}
	return conn, true
}

func queryFirst(r *web.Request, keys ...string) string {
	q := r.URL.Query()
	for _, k := range keys {
		if v := q.Get(k); v != "" {
			return v
		}
	}
	return ""
}

func WhatsAppVerify(r *web.Request) *web.Response {
	conn, ok := findConnection(r, "whatsapp", r.PathValue("id"))
	if !ok {
		return web.Abort(http.StatusNotFound)
	}

	rawCreds, err := crypt.DecryptString(r, conn.CredentialsEncrypted)
	if err != nil {
		return web.Abort(http.StatusForbidden)
	}
	var creds whatsappCreds
	if err := json.Unmarshal([]byte(rawCreds), &creds); err != nil || creds.VerifyToken == "" {
		return web.Abort(http.StatusForbidden)
	}

	mode := queryFirst(r, "hub.mode", "hub_mode")
	token := queryFirst(r, "hub.verify_token", "hub_verify_token")
	challenge := queryFirst(r, "hub.challenge", "hub_challenge")
	if mode != "subscribe" || subtle.ConstantTimeCompare([]byte(creds.VerifyToken), []byte(token)) != 1 {
		return web.Abort(http.StatusForbidden)
	}

	return web.Text(challenge)
}

func GlobalWhatsAppVerify(r *web.Request) *web.Response {
	verifyToken := integrations.GetPlatformSetting(r, "META_VERIFY_TOKEN")
	if verifyToken == "" {
		verifyToken = strings.TrimSpace(os.Getenv("WHATSAPP_VERIFY_TOKEN"))
	}
	if verifyToken == "" {
		return web.Abort(http.StatusForbidden)
	}
	mode := queryFirst(r, "hub.mode", "hub_mode")
	token := queryFirst(r, "hub.verify_token", "hub_verify_token")
	challenge := queryFirst(r, "hub.challenge", "hub_challenge")
	if mode != "subscribe" || subtle.ConstantTimeCompare([]byte(verifyToken), []byte(token)) != 1 {
		return web.Abort(http.StatusForbidden)
	}
	return web.Text(challenge)
}

func WhatsAppReceive(r *web.Request) *web.Response {
	conn, ok := findConnection(r, "whatsapp", r.PathValue("id"))
	if !ok {
		return web.Abort(http.StatusNotFound)
	}

	body, err := io.ReadAll(io.LimitReader(r.Body, maxWebhookBody+1))
	if err != nil || len(body) > maxWebhookBody {
		return web.Abort(http.StatusUnauthorized)
	}

	rawCreds, err := crypt.DecryptString(r, conn.CredentialsEncrypted)
	if err != nil {
		return web.Abort(http.StatusUnauthorized)
	}
	var creds whatsappCreds
	if err := json.Unmarshal([]byte(rawCreds), &creds); err != nil || creds.AppSecret == "" {
		return web.Abort(http.StatusUnauthorized)
	}

	if !integrations.VerifyWebhookSignature(creds.AppSecret, body, r.Header.Get("X-Hub-Signature-256")) {
		return web.Abort(http.StatusUnauthorized)
	}

	if err := tenancy.RunInTenant(r, conn.TenantID, nil, func(txCtx context.Context) error {
		ev := models.WebhookEvent{
			TenantID:       conn.TenantID,
			ConnectionUUID: conn.UUID,
			Provider:       "whatsapp",
			PayloadJSON:    string(body),
			ReceivedAt:     time.Now().UTC(),
		}
		if err := model.Create(txCtx, &ev); err != nil {
			return err
		}
		return processMetaWhatsAppPayload(txCtx, conn.TenantID, body)
	}); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]bool{"received": true})
}

func GlobalWhatsAppReceive(r *web.Request) *web.Response {
	appSecret := integrations.GetPlatformSetting(r, "META_APP_SECRET")
	if appSecret == "" {
		appSecret = strings.TrimSpace(os.Getenv("WHATSAPP_APP_SECRET"))
	}
	if appSecret == "" {
		return web.Abort(http.StatusUnauthorized)
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, maxWebhookBody+1))
	if err != nil || len(body) > maxWebhookBody {
		return web.Abort(http.StatusUnauthorized)
	}
	if !integrations.VerifyWebhookSignature(appSecret, body, r.Header.Get("X-Hub-Signature-256")) {
		return web.Abort(http.StatusUnauthorized)
	}

	phoneID, wabaID := extractMetaWhatsAppIDs(body)
	tenantID := actions.ResolveTenantByWhatsAppIDs(r, phoneID, wabaID)
	if tenantID <= 0 {
		tenantID = resolveGlobalWhatsAppTenantID(r)
	}
	if tenantID <= 0 {
		return web.Abort(http.StatusUnprocessableEntity)
	}
	actions.TouchTenantWhatsAppWebhook(r, tenantID)
	if err := tenancy.RunInTenant(r, tenantID, nil, func(txCtx context.Context) error {
		return processMetaWhatsAppPayload(txCtx, tenantID, body)
	}); err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]bool{"received": true})
}

func extractMetaWhatsAppIDs(rawBody []byte) (phoneNumberID, wabaID string) {
	var env struct {
		Entry []struct {
			ID      string `json:"id"`
			Changes []struct {
				Value struct {
					Metadata struct {
						PhoneNumberID string `json:"phone_number_id"`
					} `json:"metadata"`
				} `json:"value"`
			} `json:"changes"`
		} `json:"entry"`
	}
	if json.Unmarshal(rawBody, &env) != nil {
		return "", ""
	}
	for _, entry := range env.Entry {
		if wabaID == "" && strings.TrimSpace(entry.ID) != "" {
			wabaID = strings.TrimSpace(entry.ID)
		}
		for _, ch := range entry.Changes {
			if phoneNumberID == "" && strings.TrimSpace(ch.Value.Metadata.PhoneNumberID) != "" {
				phoneNumberID = strings.TrimSpace(ch.Value.Metadata.PhoneNumberID)
			}
		}
	}
	return phoneNumberID, wabaID
}

func resolveGlobalWhatsAppTenantID(ctx context.Context) int64 {
	if raw := strings.TrimSpace(os.Getenv("WHATSAPP_DEFAULT_TENANT_ID")); raw != "" {
		if id, err := strconv.ParseInt(raw, 10, 64); err == nil && id > 0 {
			return id
		}
	}
	type row struct {
		ID int64 `db:"id"`
	}
	rows, err := db.Select[row](ctx, `select id from public.tenants where is_active = true order by id asc limit 2`)
	if err == nil && len(rows) == 1 {
		return rows[0].ID
	}
	return 0
}

func processMetaWhatsAppPayload(ctx context.Context, tenantID int64, rawBody []byte) error {
	var envelope struct {
		Entry []struct {
			Changes []struct {
				Value struct {
					Contacts []struct {
						WaID    string `json:"wa_id"`
						Profile struct {
							Name string `json:"name"`
						} `json:"profile"`
					} `json:"contacts"`
					Messages []struct {
						ID   string `json:"id"`
						From string `json:"from"`
						Type string `json:"type"`
						Text struct {
							Body string `json:"body"`
						} `json:"text"`
						Button struct {
							Text string `json:"text"`
						} `json:"button"`
					} `json:"messages"`
					Statuses []struct {
						ID     string `json:"id"`
						Status string `json:"status"`
						Errors []struct {
							Title   string `json:"title"`
							Message string `json:"message"`
						} `json:"errors"`
					} `json:"statuses"`
				} `json:"value"`
			} `json:"changes"`
		} `json:"entry"`
	}
	if err := json.Unmarshal(rawBody, &envelope); err != nil {
		return nil
	}

	for _, entry := range envelope.Entry {
		for _, ch := range entry.Changes {
			val := ch.Value
			contactNames := map[string]string{}
			for _, ct := range val.Contacts {
				contactNames[ct.WaID] = ct.Profile.Name
			}
			for _, msg := range val.Messages {
				text := strings.TrimSpace(msg.Text.Body)
				if text == "" {
					text = strings.TrimSpace(msg.Button.Text)
				}
				if err := actions.RecordInboundConversationMessage(ctx, tenantID, msg.From, contactNames[msg.From], msg.ID, text); err != nil {
					return err
				}
				if _, err := actions.HandleInboundWhatsAppMessage(ctx, actions.InboundWhatsAppEvent{
					TenantID:    tenantID,
					FromPhone:   msg.From,
					ProfileName: contactNames[msg.From],
					MessageID:   msg.ID,
					TextBody:    text,
				}); err != nil {
					return err
				}
			}
			for _, st := range val.Statuses {
				errText := ""
				if len(st.Errors) > 0 {
					errText = strings.TrimSpace(st.Errors[0].Title + " " + st.Errors[0].Message)
				}
				actions.UpdateWhatsAppDeliveryStatus(ctx, st.ID, st.Status, errText)
			}
		}
	}
	return nil
}

func MercadoPagoReceive(r *web.Request) *web.Response {
	conn, ok := findConnection(r, "mercadopago", r.PathValue("id"))
	if !ok {
		return web.Abort(http.StatusNotFound)
	}

	body, err := io.ReadAll(io.LimitReader(r.Body, maxWebhookBody+1))
	if err != nil || len(body) > maxWebhookBody {
		return web.Abort(http.StatusUnauthorized)
	}

	rawCreds, err := crypt.DecryptString(r, conn.CredentialsEncrypted)
	if err != nil {
		return web.Abort(http.StatusUnauthorized)
	}
	var creds mercadoPagoCreds
	if err := json.Unmarshal([]byte(rawCreds), &creds); err != nil || creds.WebhookSecret == "" {
		return web.Abort(http.StatusUnauthorized)
	}

	mac := hmac.New(sha256.New, []byte(creds.WebhookSecret))
	mac.Write(body)
	expected := hex.EncodeToString(mac.Sum(nil))
	if subtle.ConstantTimeCompare([]byte(expected), []byte(r.Header.Get("X-Signature"))) != 1 {
		return web.Abort(http.StatusUnauthorized)
	}

	if err := tenancy.RunInTenant(r, conn.TenantID, nil, func(txCtx context.Context) error {
		ev := models.WebhookEvent{
			TenantID:       conn.TenantID,
			ConnectionUUID: conn.UUID,
			Provider:       "mercadopago",
			PayloadJSON:    string(body),
			ReceivedAt:     time.Now().UTC(),
		}
		return model.Create(txCtx, &ev)
	}); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]bool{"received": true})
}
