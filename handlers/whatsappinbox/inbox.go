package whatsappinbox

import (
	"net/http"
	"strconv"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/integrations"
	"app/models"
	"app/security"
	"app/support"
	"app/tenancy"
)

type saveConnectionRequest struct {
	WabaID             string `json:"waba_id"`
	PhoneNumberID      string `json:"phone_number_id"`
	DisplayPhoneNumber string `json:"display_phone_number"`
	DisplayName        string `json:"display_name"`
	AccessToken        string `json:"access_token"`
	ConnectionMode     string `json:"connection_mode"`
	AutomationMode     string `json:"automation_mode"`
}

type registerPINRequest struct {
	PIN string `json:"pin"`
}

type replyRequest struct {
	Body string `json:"body"`
}

func canManageIntegrations(r *web.Request) bool {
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

func SettingsIndex(r *web.Request) *web.Response {
	if !canManageIntegrations(r) {
		return web.Abort(http.StatusForbidden)
	}
	tenant, ok := tenancy.FromContext(r)
	if !ok {
		return web.Abort(http.StatusForbidden)
	}

	conn, _ := actions.GetTenantWhatsAppConnection(r, tenant.ID)
	graphVersion := integrations.GetPlatformSetting(r, "META_GRAPH_VERSION")
	if graphVersion == "" {
		graphVersion = "v24.0"
	}

	// Only expose non-secret Meta public IDs required for the Facebook JS SDK Embedded Signup v4+.
	return inertia.Render("Settings/WhatsAppBusiness", inertia.Props{
		"connection": conn,
		"meta_public": map[string]string{
			"app_id":        integrations.GetPlatformSetting(r, "META_APP_ID"),
			"config_id":     integrations.GetPlatformSetting(r, "META_CONFIG_ID"),
			"graph_version": graphVersion,
		},
		"clinic_name": tenant.Name,
	})
}

func SettingsStore(r *web.Request) *web.Response {
	if !canManageIntegrations(r) {
		return web.Abort(http.StatusForbidden)
	}
	tenant, ok := tenancy.FromContext(r)
	if !ok {
		return web.Abort(http.StatusForbidden)
	}
	form, err := r.Bind[saveConnectionRequest]()
	if err != nil {
		return web.Fail(err)
	}
	conn, err := actions.SaveTenantWhatsAppConnection(r, actions.SaveWhatsAppConnectionInput{
		TenantID:           tenant.ID,
		WabaID:             form.WabaID,
		PhoneNumberID:      form.PhoneNumberID,
		DisplayPhoneNumber: form.DisplayPhoneNumber,
		DisplayName:        form.DisplayName,
		AccessToken:        form.AccessToken,
		ConnectionMode:     form.ConnectionMode,
		AutomationMode:     form.AutomationMode,
	})
	if err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Redirect("/configuracion/whatsapp")
	}
	_ = security.RecordAudit(r, "whatsapp.connection_saved", "public.tenant_whatsapp_connections", conn.ID, map[string]any{
		"tenant_id":       tenant.ID,
		"connection_mode": conn.ConnectionMode,
		"automation_mode": conn.AutomationMode,
		"status":          conn.Status,
	})
	inertia.Flash(r, "toast", "Configuración de WhatsApp Business guardada.")
	return web.Redirect("/configuracion/whatsapp")
}

func RegisterPIN(r *web.Request) *web.Response {
	if !canManageIntegrations(r) {
		return web.Abort(http.StatusForbidden)
	}
	tenant, ok := tenancy.FromContext(r)
	if !ok {
		return web.Abort(http.StatusForbidden)
	}
	form, err := r.Bind[registerPINRequest]()
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.RegisterWhatsAppNumberWithPIN(r, tenant.ID, form.PIN); err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Invalid("pin", err.Error())
	}
	inertia.Flash(r, "toast", "Número de WhatsApp registrado correctamente con Meta.")
	return web.Redirect("/configuracion/whatsapp")
}

func InboxIndex(r *web.Request) *web.Response {
	tenant, ok := tenancy.FromContext(r)
	if !ok {
		return web.Abort(http.StatusForbidden)
	}
	conversations, _ := actions.ListWhatsAppConversations(r, tenant.ID, 50)
	selectedID, _ := strconv.ParseInt(strings.TrimSpace(r.URL.Query().Get("conv_id")), 10, 64)
	if selectedID <= 0 && len(conversations) > 0 {
		selectedID = conversations[0].ID
	}

	var messages []actions.WhatsAppMessage
	if selectedID > 0 {
		messages, _ = actions.ListConversationMessages(r, tenant.ID, selectedID, 120)
		_ = actions.MarkConversationRead(r, tenant.ID, selectedID)
	}

	conn, _ := actions.GetTenantWhatsAppConnection(r, tenant.ID)

	return inertia.Render("Messages/Inbox", inertia.Props{
		"conversations":    conversations,
		"selected_conv_id": selectedID,
		"messages":         messages,
		"connection":       conn,
	})
}

func Reply(r *web.Request) *web.Response {
	tenant, ok := tenancy.FromContext(r)
	if !ok {
		return web.Abort(http.StatusForbidden)
	}
	convID, err := r.PathInt("id")
	if err != nil || convID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Bind[replyRequest]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := actions.SendConversationReply(r, tenant.ID, convID, form.Body, "staff"); err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Invalid("body", err.Error())
	}
	return web.Redirect("/mensajes?conv_id=" + strconv.FormatInt(convID, 10))
}

func MarkRead(r *web.Request) *web.Response {
	tenant, ok := tenancy.FromContext(r)
	if !ok {
		return web.Abort(http.StatusForbidden)
	}
	convID, err := r.PathInt("id")
	if err != nil || convID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	_ = actions.MarkConversationRead(r, tenant.ID, convID)
	return web.Redirect("/mensajes?conv_id=" + strconv.FormatInt(convID, 10))
}
