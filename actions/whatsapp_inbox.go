package actions

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"

	"go.laravel.com/db"

	"app/integrations"
	"app/security"
	"app/tenancy"
)

var digitsOnlyPIN = regexp.MustCompile(`^\d{6}$`)

type TenantWhatsAppConnection struct {
	ID                 int64      `json:"id" db:"id"`
	TenantID           int64      `json:"tenant_id" db:"tenant_id"`
	WabaID             *string    `json:"waba_id" db:"waba_id"`
	PhoneNumberID      *string    `json:"phone_number_id" db:"phone_number_id"`
	DisplayPhoneNumber *string    `json:"display_phone_number" db:"display_phone_number"`
	DisplayName        *string    `json:"display_name" db:"display_name"`
	HasAccessToken     bool       `json:"has_access_token" db:"has_access_token"`
	ConnectionMode     string     `json:"connection_mode" db:"connection_mode"` // cloud_api | coexistence | bsp
	AutomationMode     string     `json:"automation_mode" db:"automation_mode"` // automatico | asistido | manual | pausado
	Status             string     `json:"status" db:"status"`                   // not_configured | pending | connected | degraded | disconnected
	LastWebhookAt      *time.Time `json:"last_webhook_at" db:"last_webhook_at"`
	UpdatedAt          time.Time  `json:"updated_at" db:"updated_at"`
}

type SaveWhatsAppConnectionInput struct {
	TenantID           int64
	WabaID             string
	PhoneNumberID      string
	DisplayPhoneNumber string
	DisplayName        string
	AccessToken        string // optional; preserved when blank
	ConnectionMode     string
	AutomationMode     string
}

type WhatsAppConversation struct {
	ID                 int64      `json:"id" db:"id"`
	TenantID           int64      `json:"tenant_id" db:"tenant_id"`
	ContactPhone       string     `json:"contact_phone" db:"contact_phone"`
	ContactName        *string    `json:"contact_name" db:"contact_name"`
	Status             string     `json:"status" db:"status"`
	LastMessagePreview *string    `json:"last_message_preview" db:"last_message_preview"`
	LastMessageAt      *time.Time `json:"last_message_at" db:"last_message_at"`
	LastInboundAt      *time.Time `json:"last_inbound_at" db:"last_inbound_at"`
	UnreadCount        int        `json:"unread_count" db:"unread_count"`
}

type WhatsAppMessage struct {
	ID             int64     `json:"id" db:"id"`
	TenantID       int64     `json:"tenant_id" db:"tenant_id"`
	ConversationID int64     `json:"conversation_id" db:"conversation_id"`
	Direction      string    `json:"direction" db:"direction"`
	Body           string    `json:"body" db:"body"`
	MetaMessageID  *string   `json:"meta_message_id" db:"meta_message_id"`
	DeliveryStatus *string   `json:"delivery_status" db:"delivery_status"`
	SenderType     string    `json:"sender_type" db:"sender_type"`
	CreatedAt      time.Time `json:"created_at" db:"created_at"`
}

func GetTenantWhatsAppConnection(ctx context.Context, tenantID int64) (*TenantWhatsAppConnection, error) {
	if tenantID <= 0 {
		return nil, nil
	}
	var out TenantWhatsAppConnection
	err := tenancy.RunInTenant(ctx, tenantID, nil, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.SelectOne[TenantWhatsAppConnection](txCtx,
			`select id, tenant_id, waba_id, phone_number_id, display_phone_number, display_name,
			        (access_token_enc is not null and access_token_enc <> '') as has_access_token,
			        connection_mode, automation_mode, status, last_webhook_at, updated_at
			 from public.tenant_whatsapp_connections
			 where tenant_id = ?
			 limit 1`,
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

func SaveTenantWhatsAppConnection(ctx context.Context, in SaveWhatsAppConnectionInput) (TenantWhatsAppConnection, error) {
	if in.TenantID <= 0 {
		return TenantWhatsAppConnection{}, errors.New("tenant inválido")
	}
	connMode := strings.ToLower(strings.TrimSpace(in.ConnectionMode))
	switch connMode {
	case "cloud_api", "coexistence", "bsp":
	default:
		connMode = "cloud_api"
	}
	autoMode := strings.ToLower(strings.TrimSpace(in.AutomationMode))
	switch autoMode {
	case "automatico", "asistido", "manual", "pausado":
	default:
		autoMode = "manual"
	}

	var encToken *string
	if tok := strings.TrimSpace(in.AccessToken); tok != "" && tok != integrations.PlatformSecretMask {
		enc, err := security.EncryptVersioned(tok)
		if err != nil {
			return TenantWhatsAppConnection{}, err
		}
		encToken = &enc
	}

	waba := strings.TrimSpace(in.WabaID)
	phoneID := strings.TrimSpace(in.PhoneNumberID)
	if phoneID != "" || waba != "" {
		type conflictRow struct {
			TenantID int64 `db:"tenant_id"`
		}
		if phoneID != "" {
			if other, cerr := db.SelectOne[conflictRow](ctx,
				`select tenant_id from public.tenant_whatsapp_connections where phone_number_id = ? and tenant_id <> ? limit 1`,
				phoneID, in.TenantID,
			); cerr == nil && other.TenantID > 0 {
				return TenantWhatsAppConnection{}, errors.New("ese Phone Number ID ya está vinculado a otra clínica")
			}
		}
		if waba != "" {
			if other, cerr := db.SelectOne[conflictRow](ctx,
				`select tenant_id from public.tenant_whatsapp_connections where waba_id = ? and tenant_id <> ? limit 1`,
				waba, in.TenantID,
			); cerr == nil && other.TenantID > 0 {
				return TenantWhatsAppConnection{}, errors.New("ese WABA ID ya está vinculado a otra clínica")
			}
		}
	}
	status := "pending"
	if phoneID != "" && waba != "" {
		status = "connected"
	} else if phoneID == "" && waba == "" {
		status = "not_configured"
	}

	var out TenantWhatsAppConnection
	err := tenancy.RunInTenant(ctx, in.TenantID, nil, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.SelectOne[TenantWhatsAppConnection](txCtx,
			`insert into public.tenant_whatsapp_connections
			 (tenant_id, waba_id, phone_number_id, display_phone_number, display_name,
			  access_token_enc, connection_mode, automation_mode, status, created_at, updated_at)
			 values (?, nullif(?, ''), nullif(?, ''), nullif(?, ''), nullif(?, ''), ?, ?, ?, ?, now(), now())
			 on conflict (tenant_id) do update set
			   waba_id = coalesce(nullif(excluded.waba_id, ''), tenant_whatsapp_connections.waba_id),
			   phone_number_id = coalesce(nullif(excluded.phone_number_id, ''), tenant_whatsapp_connections.phone_number_id),
			   display_phone_number = coalesce(nullif(excluded.display_phone_number, ''), tenant_whatsapp_connections.display_phone_number),
			   display_name = coalesce(nullif(excluded.display_name, ''), tenant_whatsapp_connections.display_name),
			   access_token_enc = coalesce(excluded.access_token_enc, tenant_whatsapp_connections.access_token_enc),
			   connection_mode = excluded.connection_mode,
			   automation_mode = excluded.automation_mode,
			   status = case
			     when coalesce(nullif(excluded.phone_number_id, ''), tenant_whatsapp_connections.phone_number_id) is not null
			      and coalesce(nullif(excluded.waba_id, ''), tenant_whatsapp_connections.waba_id) is not null then 'connected'
			     else excluded.status
			   end,
			   updated_at = now()
			 returning id, tenant_id, waba_id, phone_number_id, display_phone_number, display_name,
			           (access_token_enc is not null and access_token_enc <> '') as has_access_token,
			           connection_mode, automation_mode, status, last_webhook_at, updated_at`,
			in.TenantID, waba, phoneID,
			strings.TrimSpace(in.DisplayPhoneNumber), strings.TrimSpace(in.DisplayName),
			encToken, connMode, autoMode, status,
		)
		return qerr
	})
	return out, err
}

// ResolveTenantByWhatsAppIDs maps a Meta webhook's phone_number_id or waba_id to the owning tenant.
func ResolveTenantByWhatsAppIDs(ctx context.Context, phoneNumberID, wabaID string) int64 {
	type idRow struct {
		TenantID int64 `db:"tenant_id"`
	}
	if pid := strings.TrimSpace(phoneNumberID); pid != "" {
		if r, err := db.SelectOne[idRow](ctx,
			`select tenant_id from public.tenant_whatsapp_connections where phone_number_id = ? limit 1`, pid,
		); err == nil && r.TenantID > 0 {
			return r.TenantID
		}
	}
	if wid := strings.TrimSpace(wabaID); wid != "" {
		if r, err := db.SelectOne[idRow](ctx,
			`select tenant_id from public.tenant_whatsapp_connections where waba_id = ? limit 1`, wid,
		); err == nil && r.TenantID > 0 {
			return r.TenantID
		}
	}
	return 0
}

func TouchTenantWhatsAppWebhook(ctx context.Context, tenantID int64) {
	if tenantID <= 0 {
		return
	}
	_ = tenancy.RunInTenant(ctx, tenantID, nil, func(txCtx context.Context) error {
		_, err := db.Exec(txCtx,
			`update public.tenant_whatsapp_connections set last_webhook_at = now(), updated_at = now() where tenant_id = ?`,
			tenantID,
		)
		return err
	})
}

func RegisterWhatsAppNumberWithPIN(ctx context.Context, tenantID int64, pin string) error {
	cleanPIN := strings.TrimSpace(pin)
	if !digitsOnlyPIN.MatchString(cleanPIN) {
		return errors.New("el PIN de verificación en dos pasos debe tener exactamente 6 dígitos")
	}
	conn, err := GetTenantWhatsAppConnection(ctx, tenantID)
	if err != nil || conn == nil || conn.PhoneNumberID == nil || strings.TrimSpace(*conn.PhoneNumberID) == "" {
		return errors.New("primero vincula tu Phone Number ID mediante Embedded Signup o configuración")
	}

	token := resolveTenantOrPlatformWhatsAppToken(ctx, tenantID)
	if token == "" {
		return errors.New("falta configurar el token de Meta (System User Token en /admin → Integraciones Globales o token del tenant)")
	}
	version := integrations.GetPlatformSetting(ctx, "META_GRAPH_VERSION")
	if version == "" {
		version = "v24.0"
	}

	payload, _ := json.Marshal(map[string]any{
		"messaging_product": "whatsapp",
		"pin":               cleanPIN,
	})
	url := fmt.Sprintf("https://graph.facebook.com/%s/%s/register", version, strings.TrimSpace(*conn.PhoneNumberID))
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("Meta rechazó el registro del número (HTTP %d)", resp.StatusCode)
	}
	return nil
}

func resolveTenantOrPlatformWhatsAppToken(ctx context.Context, tenantID int64) string {
	type tokRow struct {
		Enc *string `db:"access_token_enc"`
	}
	var enc string
	_ = tenancy.RunInTenant(ctx, tenantID, nil, func(txCtx context.Context) error {
		r, err := db.SelectOne[tokRow](txCtx,
			`select access_token_enc from public.tenant_whatsapp_connections where tenant_id = ? limit 1`, tenantID,
		)
		if err == nil && r.Enc != nil {
			enc = strings.TrimSpace(*r.Enc)
		}
		return nil
	})
	if enc != "" {
		if dec, derr := security.DecryptVersioned(enc); derr == nil && strings.TrimSpace(dec) != "" {
			return strings.TrimSpace(dec)
		}
	}
	return integrations.GetPlatformSetting(ctx, "META_SYSTEM_TOKEN")
}

func truncateRunes(s string, maxRunes int) string {
	r := []rune(s)
	if len(r) <= maxRunes {
		return s
	}
	return string(r[:maxRunes]) + "…"
}

func RecordInboundConversationMessage(ctx context.Context, tenantID int64, phone, profileName, metaMsgID, body string) error {
	cleanPhone := strings.TrimSpace(phone)
	cleanBody := strings.TrimSpace(body)
	if tenantID <= 0 || cleanPhone == "" || cleanBody == "" {
		return nil
	}
	preview := truncateRunes(cleanBody, 160)
	return tenancy.RunInTenant(ctx, tenantID, nil, func(txCtx context.Context) error {
		type idRow struct {
			ID int64 `db:"id"`
		}
		conv, err := db.SelectOne[idRow](txCtx,
			`insert into public.whatsapp_conversations
			 (tenant_id, contact_phone, contact_name, status, last_message_preview, last_message_at, last_inbound_at, unread_count, created_at, updated_at)
			 values (?, ?, nullif(?, ''), 'open', ?, now(), now(), 1, now(), now())
			 on conflict (tenant_id, contact_phone) do update set
			   contact_name = coalesce(nullif(excluded.contact_name, ''), whatsapp_conversations.contact_name),
			   status = 'open',
			   last_message_preview = excluded.last_message_preview,
			   last_message_at = now(),
			   last_inbound_at = now(),
			   unread_count = whatsapp_conversations.unread_count + 1,
			   updated_at = now()
			 returning id`,
			tenantID, cleanPhone, strings.TrimSpace(profileName), preview,
		)
		if err != nil {
			return err
		}
		_, err = db.Exec(txCtx,
			`insert into public.whatsapp_messages
			 (tenant_id, conversation_id, direction, body, meta_message_id, delivery_status, sender_type, created_at)
			 values (?, ?, 'inbound', ?, nullif(?, ''), 'received', 'patient', now())`,
			tenantID, conv.ID, cleanBody, strings.TrimSpace(metaMsgID),
		)
		return err
	})
}

func ListWhatsAppConversations(ctx context.Context, tenantID int64, limit int) ([]WhatsAppConversation, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	var out []WhatsAppConversation
	err := tenancy.RunInTenant(ctx, tenantID, nil, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.Select[WhatsAppConversation](txCtx,
			`select id, tenant_id, contact_phone, contact_name, status, last_message_preview,
			        last_message_at, last_inbound_at, unread_count
			 from public.whatsapp_conversations
			 where tenant_id = ?
			 order by coalesce(last_message_at, created_at) desc, id desc
			 limit ?`,
			tenantID, limit,
		)
		return qerr
	})
	return out, err
}

func ListConversationMessages(ctx context.Context, tenantID, conversationID int64, limit int) ([]WhatsAppMessage, error) {
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	var out []WhatsAppMessage
	err := tenancy.RunInTenant(ctx, tenantID, nil, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.Select[WhatsAppMessage](txCtx,
			`select id, tenant_id, conversation_id, direction, body, meta_message_id, delivery_status, sender_type, created_at
			 from public.whatsapp_messages
			 where tenant_id = ? and conversation_id = ?
			 order by created_at desc, id desc
			 limit ?`,
			tenantID, conversationID, limit,
		)
		return qerr
	})
	if err == nil {
		for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
			out[i], out[j] = out[j], out[i]
		}
	}
	return out, err
}

func MarkConversationRead(ctx context.Context, tenantID, conversationID int64) error {
	return tenancy.RunInTenant(ctx, tenantID, nil, func(txCtx context.Context) error {
		_, err := db.Exec(txCtx,
			`update public.whatsapp_conversations set unread_count = 0, updated_at = now() where tenant_id = ? and id = ?`,
			tenantID, conversationID,
		)
		return err
	})
}

func SendConversationReply(ctx context.Context, tenantID, conversationID int64, body, senderType string) (WhatsAppMessage, error) {
	cleanBody := strings.TrimSpace(body)
	if cleanBody == "" {
		return WhatsAppMessage{}, errors.New("escribe un mensaje para enviar")
	}
	if senderType == "" {
		senderType = "staff"
	}

	var conv WhatsAppConversation
	err := tenancy.RunInTenant(ctx, tenantID, nil, func(txCtx context.Context) error {
		var qerr error
		conv, qerr = db.SelectOne[WhatsAppConversation](txCtx,
			`select id, tenant_id, contact_phone, contact_name, status, last_message_preview,
			        last_message_at, last_inbound_at, unread_count
			 from public.whatsapp_conversations
			 where tenant_id = ? and id = ?
			 limit 1`,
			tenantID, conversationID,
		)
		return qerr
	})
	if err != nil {
		return WhatsAppMessage{}, errors.New("conversación no encontrada")
	}

	deliveryStatus := "queued"
	var metaMsgID string
	var sendErr error
	if conn, _ := GetTenantWhatsAppConnection(ctx, tenantID); conn != nil && conn.PhoneNumberID != nil && *conn.PhoneNumberID != "" {
		if token := resolveTenantOrPlatformWhatsAppToken(ctx, tenantID); token != "" {
			version := integrations.GetPlatformSetting(ctx, "META_GRAPH_VERSION")
			if version == "" {
				version = "v24.0"
			}
			payload, _ := json.Marshal(map[string]any{
				"messaging_product": "whatsapp",
				"to":                conv.ContactPhone,
				"type":              "text",
				"text":              map[string]string{"body": cleanBody},
			})
			url := fmt.Sprintf("https://graph.facebook.com/%s/%s/messages", version, strings.TrimSpace(*conn.PhoneNumberID))
			if req, rerr := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payload)); rerr == nil {
				req.Header.Set("Authorization", "Bearer "+token)
				req.Header.Set("Content-Type", "application/json")
				client := &http.Client{Timeout: 12 * time.Second}
				if resp, serr := client.Do(req); serr == nil {
					defer resp.Body.Close()
					if resp.StatusCode < 300 {
						deliveryStatus = "sent"
						var mResp struct {
							Messages []struct {
								ID string `json:"id"`
							} `json:"messages"`
						}
						if json.NewDecoder(resp.Body).Decode(&mResp) == nil && len(mResp.Messages) > 0 {
							metaMsgID = mResp.Messages[0].ID
						}
					} else {
						deliveryStatus = "failed"
						sendErr = fmt.Errorf("Meta rechazó el envío (HTTP %d)", resp.StatusCode)
					}
				} else {
					deliveryStatus = "failed"
					sendErr = errors.New("no fue posible conectar con WhatsApp Cloud API")
				}
			}
		} else {
			deliveryStatus = "failed"
			sendErr = errors.New("no hay token de WhatsApp configurado")
		}
	}

	preview := truncateRunes(cleanBody, 160)

	var out WhatsAppMessage
	err = tenancy.RunInTenant(ctx, tenantID, nil, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.SelectOne[WhatsAppMessage](txCtx,
			`insert into public.whatsapp_messages
			 (tenant_id, conversation_id, direction, body, meta_message_id, delivery_status, sender_type, created_at)
			 values (?, ?, 'outbound', ?, nullif(?, ''), ?, ?, now())
			 returning id, tenant_id, conversation_id, direction, body, meta_message_id, delivery_status, sender_type, created_at`,
			tenantID, conversationID, cleanBody, metaMsgID, deliveryStatus, senderType,
		)
		if qerr != nil {
			return qerr
		}
		_, qerr = db.Exec(txCtx,
			`update public.whatsapp_conversations
			 set last_message_preview = ?, last_message_at = now(), unread_count = 0, updated_at = now()
			 where tenant_id = ? and id = ?`,
			preview, tenantID, conversationID,
		)
		return qerr
	})
	if err != nil {
		return out, err
	}
	return out, sendErr
}
