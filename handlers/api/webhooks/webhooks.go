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
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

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

	q := r.URL.Query()
	if q.Get("hub_mode") != "subscribe" || subtle.ConstantTimeCompare([]byte(creds.VerifyToken), []byte(q.Get("hub_verify_token"))) != 1 {
		return web.Abort(http.StatusForbidden)
	}

	return web.Text(q.Get("hub_challenge"))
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

	mac := hmac.New(sha256.New, []byte(creds.AppSecret))
	mac.Write(body)
	expected := "sha256=" + hex.EncodeToString(mac.Sum(nil))
	if subtle.ConstantTimeCompare([]byte(expected), []byte(r.Header.Get("X-Hub-Signature-256"))) != 1 {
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
		return model.Create(txCtx, &ev)
	}); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]bool{"received": true})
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
