package agenda

import (
	"fmt"
	"strings"
	"time"

	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/gcal"
	"app/legacy"
	"app/models"
	"app/security"
	"app/tenancy"
)

type GoogleSettingsForm struct {
	CalendarID      string            `json:"calendar_id"`
	PrivacyMode     string            `json:"privacy_mode"`
	SyncEnabled     security.FlexBool `json:"sync_enabled"`
	CreateMeetLinks security.FlexBool `json:"create_meet_links"`
}

func (f *GoogleSettingsForm) Rules() validation.Rules {
	return validation.For(f)
}

func GoogleConnect(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)

	cfg := gcal.LoadConfigFromContext(r)
	if !cfg.Enabled {
		return web.RedirectRoute("agenda.index").With("error", "Google Calendar no está configurado todavía en /admin → Integraciones Globales.")
	}

	state, err := gcal.BuildState(tenant.ID, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	authURL, err := gcal.NewClient(cfg).AuthURL(state)
	if err != nil {
		return web.RedirectRoute("agenda.index").With("error", err.Error())
	}
	return web.Redirect(authURL)
}

func GoogleCallback(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	q := r.URL.Query()

	if errMsg := strings.TrimSpace(q.Get("error")); errMsg != "" {
		return web.RedirectRoute("agenda.index").With("error", "Autorización de Google cancelada: "+errMsg)
	}

	code := strings.TrimSpace(q.Get("code"))
	rawState := strings.TrimSpace(q.Get("state"))
	if code == "" || rawState == "" {
		return web.RedirectRoute("agenda.index").With("error", "Respuesta OAuth de Google incompleta.")
	}

	st, err := gcal.ParseState(rawState)
	if err != nil || st.TenantID != tenant.ID || st.UserID != user.ID {
		return web.RedirectRoute("agenda.index").With("error", "Estado OAuth inválido o no coincide con tu sesión actual.")
	}

	cfg := gcal.LoadConfigFromContext(r)
	client := gcal.NewClient(cfg)

	tok, err := client.ExchangeCode(r, code)
	if err != nil {
		return web.RedirectRoute("agenda.index").With("error", "No se pudo completar la conexión con Google: "+err.Error())
	}

	email, err := client.FetchUserEmail(r, tok.AccessToken)
	if err != nil || email == "" {
		email = user.Email
	}

	conn, err := gcal.SaveConnection(r, tenant.ID, user.ID, email, tok)
	if err != nil {
		return web.RedirectRoute("agenda.index").With("error", err.Error())
	}

	// Best-effort webhook watch + initial pull.
	_ = gcal.RegisterWatch(r, client, conn)
	count, _ := gcal.PullChanges(r, client, conn)

	_ = security.RecordAudit(r, "google_calendar.connected", "google_calendar_connections", conn.ID, map[string]any{
		"google_email":  email,
		"initial_count": count,
	})

	return web.RedirectRoute("agenda.index").With("status", fmt.Sprintf("Google Calendar conectado (%s). Se sincronizaron %d eventos.", email, count))
}

func GoogleSyncNow(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)

	cfg := gcal.LoadConfigFromContext(r)
	if !cfg.Enabled {
		return web.RedirectRoute("agenda.index").With("error", "Google Calendar no está configurado en el servidor.")
	}
	conn, err := gcal.GetConnection(r, tenant.ID, user.ID)
	if err != nil || conn == nil {
		return web.RedirectRoute("agenda.index").With("error", "Primero conecta tu cuenta de Google Calendar.")
	}

	client := gcal.NewClient(cfg)
	pulled, err := gcal.PullChanges(r, client, conn)
	if err != nil {
		return web.RedirectRoute("agenda.index").With("error", "Error al sincronizar con Google: "+err.Error())
	}

	// Also push upcoming Omnia appointments for this doctor that don't have a Google Event ID yet.
	pushed := 0
	now := time.Now().UTC()
	upcoming, uerr := legacy.ListAgendaRange(r, tenant.ID, now.Add(-24*time.Hour), now.AddDate(0, 2, 0), user.ID, 0)
	if uerr == nil {
		for _, c := range upcoming {
			if c.Estado == "cancelada" || c.Estado == "cancelled" {
				continue
			}
			if c.GoogleEventID == nil || *c.GoogleEventID == "" {
				if perr := gcal.PushCita(r, client, tenant.ID, user.ID, c); perr == nil {
					pushed++
				}
			}
		}
	}

	return web.RedirectRoute("agenda.index").With("status", fmt.Sprintf("Sincronización completa: %d eventos recibidos de Google, %d citas enviadas.", pulled, pushed))
}

func GoogleSettings(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)

	form, err := r.Validate[GoogleSettingsForm]()
	if err != nil {
		return web.Fail(err)
	}
	client := gcal.NewClient(gcal.LoadConfigFromContext(r))
	if err := gcal.UpdateSettings(r, client, tenant.ID, user.ID, form.CalendarID, form.PrivacyMode, bool(form.SyncEnabled), bool(form.CreateMeetLinks)); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("agenda.index").With("status", "Preferencias de Google Calendar actualizadas.")
}

func GoogleDisconnect(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)

	client := gcal.NewClient(gcal.LoadConfigFromContext(r))
	if err := gcal.Disconnect(r, client, tenant.ID, user.ID); err != nil {
		return web.Fail(err)
	}
	_ = security.RecordAudit(r, "google_calendar.disconnected", "google_calendar_connections", user.ID, nil)
	return web.RedirectRoute("agenda.index").With("status", "Google Calendar desconectado.")
}
