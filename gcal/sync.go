package gcal

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/db"

	"app/legacy"
	"app/security"
)

type Connection struct {
	ID                int64      `db:"id"`
	TenantID          int64      `db:"tenant_id"`
	UserID            int64      `db:"user_id"`
	GoogleEmail       string     `db:"google_email"`
	CalendarID        string     `db:"calendar_id"`
	AccessTokenEnc    string     `db:"access_token_enc"`
	RefreshTokenEnc   string     `db:"refresh_token_enc"`
	TokenExpiresAt    *time.Time `db:"token_expires_at"`
	SyncToken         *string    `db:"sync_token"`
	WebhookChannelID  *string    `db:"webhook_channel_id"`
	WebhookResourceID *string    `db:"webhook_resource_id"`
	WebhookExpiresAt  *time.Time `db:"webhook_expires_at"`
	PrivacyMode       string     `db:"privacy_mode"`
	SyncEnabled       bool       `db:"sync_enabled"`
	CreateMeetLinks   bool       `db:"create_meet_links"`
	LastSyncedAt      *time.Time `db:"last_synced_at"`
	LastSyncError     *string    `db:"last_sync_error"`
	CreatedAt         time.Time  `db:"created_at"`
	UpdatedAt         time.Time  `db:"updated_at"`
}

const revokedTokenMessage = "La autorización con Google Calendar expiró o fue revocada. Haz clic en Reconectar para volver a autorizar."

func isRevokedErrorMessage(msg string) bool {
	lower := strings.ToLower(strings.TrimSpace(msg))
	return strings.Contains(lower, "invalid_grant") || strings.Contains(lower, "expiró o fue revocada")
}

type ConnectionPublic struct {
	Connected       bool       `json:"connected"`
	Configured      bool       `json:"configured"`
	NeedsReauth     bool       `json:"needs_reauth"`
	GoogleEmail     string     `json:"google_email,omitempty"`
	CalendarID      string     `json:"calendar_id,omitempty"`
	PrivacyMode     string     `json:"privacy_mode"`
	SyncEnabled     bool       `json:"sync_enabled"`
	CreateMeetLinks bool       `json:"create_meet_links"`
	WebhookActive   bool       `json:"webhook_active"`
	LastSyncedAt    *time.Time `json:"last_synced_at,omitempty"`
	LastSyncError   string     `json:"last_sync_error,omitempty"`
}

type BusySlot struct {
	ID            int64     `json:"id" db:"id"`
	TenantID      int64     `json:"tenant_id" db:"tenant_id"`
	UserID        int64     `json:"user_id" db:"user_id"`
	GoogleEventID string    `json:"google_event_id" db:"google_event_id"`
	Summary       *string   `json:"summary" db:"summary"`
	StartsAt      time.Time `json:"starts_at" db:"starts_at"`
	EndsAt        time.Time `json:"ends_at" db:"ends_at"`
	AllDay        bool      `json:"all_day" db:"all_day"`
}

func (c *Connection) Public(configured bool) ConnectionPublic {
	if c == nil || c.ID == 0 {
		return ConnectionPublic{
			Connected:   false,
			Configured:  configured,
			PrivacyMode: "discreet",
		}
	}
	errMsg := ""
	if c.LastSyncError != nil {
		errMsg = *c.LastSyncError
	}
	needsReauth := isRevokedErrorMessage(errMsg)
	if needsReauth {
		errMsg = revokedTokenMessage
	}
	webhookActive := !needsReauth && c.WebhookChannelID != nil && *c.WebhookChannelID != "" &&
		(c.WebhookExpiresAt == nil || c.WebhookExpiresAt.After(time.Now().UTC()))
	return ConnectionPublic{
		Connected:       true,
		Configured:      configured,
		NeedsReauth:     needsReauth,
		GoogleEmail:     c.GoogleEmail,
		CalendarID:      c.CalendarID,
		PrivacyMode:     c.PrivacyMode,
		SyncEnabled:     c.SyncEnabled,
		CreateMeetLinks: c.CreateMeetLinks,
		WebhookActive:   webhookActive,
		LastSyncedAt:    c.LastSyncedAt,
		LastSyncError:   errMsg,
	}
}

func GetConnection(ctx context.Context, tenantID, userID int64) (*Connection, error) {
	row, err := db.SelectOne[Connection](ctx,
		`select id, tenant_id, user_id, google_email, calendar_id, access_token_enc, refresh_token_enc,
		        token_expires_at, sync_token, webhook_channel_id, webhook_resource_id, webhook_expires_at,
		        privacy_mode, sync_enabled, create_meet_links, last_synced_at, last_sync_error, created_at, updated_at
		 from google_calendar_connections
		 where tenant_id = ? and user_id = ? limit 1`,
		tenantID, userID,
	)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, nil
		}
		return nil, err
	}
	return &row, nil
}

func GetConnectionByChannel(ctx context.Context, channelID string) (*Connection, error) {
	row, err := db.SelectOne[Connection](ctx,
		`select id, tenant_id, user_id, google_email, calendar_id, access_token_enc, refresh_token_enc,
		        token_expires_at, sync_token, webhook_channel_id, webhook_resource_id, webhook_expires_at,
		        privacy_mode, sync_enabled, create_meet_links, last_synced_at, last_sync_error, created_at, updated_at
		 from google_calendar_connections
		 where webhook_channel_id = ? limit 1`,
		strings.TrimSpace(channelID),
	)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, nil
		}
		return nil, err
	}
	return &row, nil
}

func SaveConnection(ctx context.Context, tenantID, userID int64, email string, tok TokenResponse) (*Connection, error) {
	accessEnc, err := security.EncryptVersioned(tok.AccessToken)
	if err != nil {
		return nil, err
	}
	existing, _ := GetConnection(ctx, tenantID, userID)
	refreshEnc := ""
	if strings.TrimSpace(tok.RefreshToken) != "" {
		refreshEnc, err = security.EncryptVersioned(tok.RefreshToken)
		if err != nil {
			return nil, err
		}
	} else if existing != nil {
		refreshEnc = existing.RefreshTokenEnc
	}
	if refreshEnc == "" {
		return nil, errors.New("Google no devolvió refresh_token; intenta desconectar y volver a autorizar")
	}

	expiresIn := tok.ExpiresIn
	if expiresIn <= 0 {
		expiresIn = 3600
	}
	expiresAt := time.Now().UTC().Add(time.Duration(expiresIn) * time.Second)
	now := time.Now().UTC()

	if existing != nil {
		_, err = db.Exec(ctx,
			`update google_calendar_connections
			 set google_email = ?, access_token_enc = ?, refresh_token_enc = ?, token_expires_at = ?,
			     sync_enabled = true, last_sync_error = null, updated_at = ?
			 where id = ?`,
			email, accessEnc, refreshEnc, expiresAt, now, existing.ID,
		)
		if err != nil {
			return nil, err
		}
		return GetConnection(ctx, tenantID, userID)
	}

	_, err = db.Exec(ctx,
		`insert into google_calendar_connections
		 (tenant_id, user_id, google_email, calendar_id, access_token_enc, refresh_token_enc, token_expires_at,
		  privacy_mode, sync_enabled, create_meet_links, created_at, updated_at)
		 values (?, ?, ?, 'primary', ?, ?, ?, 'discreet', true, false, ?, ?)`,
		tenantID, userID, email, accessEnc, refreshEnc, expiresAt, now, now,
	)
	if err != nil {
		return nil, err
	}
	return GetConnection(ctx, tenantID, userID)
}

func ListUserCalendars(ctx context.Context, client *Client, conn *Connection) ([]CalendarListEntry, error) {
	if client == nil || !client.Config.Enabled || conn == nil {
		return nil, nil
	}
	accessToken, err := EnsureValidAccessToken(ctx, client, conn)
	if err != nil {
		return nil, err
	}
	return client.ListCalendars(ctx, accessToken)
}

func UpdateSettings(ctx context.Context, client *Client, tenantID, userID int64, calendarID, privacyMode string, syncEnabled, createMeetLinks bool) error {
	if privacyMode != "full" && privacyMode != "discreet" {
		privacyMode = "discreet"
	}
	calendarID = strings.TrimSpace(calendarID)
	conn, _ := GetConnection(ctx, tenantID, userID)
	if calendarID == "" {
		if conn != nil && conn.CalendarID != "" {
			calendarID = conn.CalendarID
		} else {
			calendarID = "primary"
		}
	}

	calendarChanged := conn != nil && conn.CalendarID != "" && conn.CalendarID != calendarID
	if calendarChanged && client != nil && conn.WebhookChannelID != nil && *conn.WebhookChannelID != "" && conn.WebhookResourceID != nil && *conn.WebhookResourceID != "" {
		if accessToken, err := EnsureValidAccessToken(ctx, client, conn); err == nil {
			_ = client.StopChannel(ctx, accessToken, *conn.WebhookChannelID, *conn.WebhookResourceID)
		}
	}

	if calendarChanged {
		_, _ = db.Exec(ctx, `delete from google_calendar_busy_slots where tenant_id = ? and user_id = ?`, tenantID, userID)
		_, err := db.Exec(ctx,
			`update google_calendar_connections
			 set calendar_id = ?, sync_token = null, webhook_channel_id = null, webhook_resource_id = null, webhook_expires_at = null,
			     privacy_mode = ?, sync_enabled = ?, create_meet_links = ?, updated_at = ?
			 where tenant_id = ? and user_id = ?`,
			calendarID, privacyMode, syncEnabled, createMeetLinks, time.Now().UTC(), tenantID, userID,
		)
		if err != nil {
			return err
		}
		if refreshed, gerr := GetConnection(ctx, tenantID, userID); gerr == nil && refreshed != nil && client != nil && syncEnabled {
			_ = RegisterWatch(ctx, client, refreshed)
			_, _ = PullChanges(ctx, client, refreshed)
		}
		return nil
	}

	_, err := db.Exec(ctx,
		`update google_calendar_connections
		 set calendar_id = ?, privacy_mode = ?, sync_enabled = ?, create_meet_links = ?, updated_at = ?
		 where tenant_id = ? and user_id = ?`,
		calendarID, privacyMode, syncEnabled, createMeetLinks, time.Now().UTC(), tenantID, userID,
	)
	return err
}

func Disconnect(ctx context.Context, client *Client, tenantID, userID int64) error {
	conn, err := GetConnection(ctx, tenantID, userID)
	if err != nil || conn == nil {
		return err
	}
	if client != nil && conn.WebhookChannelID != nil && *conn.WebhookChannelID != "" && conn.WebhookResourceID != nil && *conn.WebhookResourceID != "" {
		if accessToken, err := EnsureValidAccessToken(ctx, client, conn); err == nil {
			_ = client.StopChannel(ctx, accessToken, *conn.WebhookChannelID, *conn.WebhookResourceID)
		}
	}
	_, _ = db.Exec(ctx, `delete from google_calendar_busy_slots where tenant_id = ? and user_id = ?`, tenantID, userID)
	_, err = db.Exec(ctx, `delete from google_calendar_connections where tenant_id = ? and user_id = ?`, tenantID, userID)
	return err
}

func ListBusySlots(ctx context.Context, tenantID int64, from, to time.Time, userID int64) ([]BusySlot, error) {
	q := `select id, tenant_id, user_id, google_event_id, summary, starts_at, ends_at, all_day
	      from google_calendar_busy_slots
	      where tenant_id = ? and ends_at > ? and starts_at < ?`
	args := []any{tenantID, from.UTC(), to.UTC()}
	if userID > 0 {
		q += ` and user_id = ?`
		args = append(args, userID)
	}
	q += ` order by starts_at asc limit 500`
	return db.Select[BusySlot](ctx, q, args...)
}

func HasExternalBusyOverlap(ctx context.Context, tenantID, userID int64, startsAt, endsAt time.Time) (bool, error) {
	type countRow struct {
		C int `db:"c"`
	}
	q := `select count(*) as c from google_calendar_busy_slots
	      where tenant_id = ? and starts_at < ? and ends_at > ?`
	args := []any{tenantID, endsAt.UTC(), startsAt.UTC()}
	if userID > 0 {
		q += ` and user_id = ?`
		args = append(args, userID)
	}
	row, err := db.SelectOne[countRow](ctx, q, args...)
	if err != nil {
		return false, err
	}
	return row.C > 0, nil
}

func EnsureValidAccessToken(ctx context.Context, client *Client, conn *Connection) (string, error) {
	if conn == nil {
		return "", errors.New("sin conexión activa con Google Calendar")
	}
	access, err := security.DecryptVersioned(conn.AccessTokenEnc)
	if err == nil && conn.TokenExpiresAt != nil && conn.TokenExpiresAt.After(time.Now().UTC().Add(2*time.Minute)) {
		return access, nil
	}
	refresh, err := security.DecryptVersioned(conn.RefreshTokenEnc)
	if err != nil {
		return "", fmt.Errorf("no se pudo descifrar refresh_token: %w", err)
	}
	tok, err := client.RefreshToken(ctx, refresh)
	if err != nil {
		if errors.Is(err, ErrTokenRevoked) || isRevokedErrorMessage(err.Error()) {
			markTokenRevoked(ctx, conn.ID)
			conn.SyncEnabled = false
			msg := revokedTokenMessage
			conn.LastSyncError = &msg
			return "", ErrTokenRevoked
		}
		recordSyncError(ctx, conn.ID, err.Error())
		return "", err
	}
	accessEnc, err := security.EncryptVersioned(tok.AccessToken)
	if err != nil {
		return "", err
	}
	refreshEnc := conn.RefreshTokenEnc
	if strings.TrimSpace(tok.RefreshToken) != "" {
		if rotated, encErr := security.EncryptVersioned(strings.TrimSpace(tok.RefreshToken)); encErr == nil {
			refreshEnc = rotated
		}
	}
	exp := time.Now().UTC().Add(time.Duration(max(tok.ExpiresIn, 3600)) * time.Second)
	_, _ = db.Exec(ctx,
		`update google_calendar_connections
		 set access_token_enc = ?, refresh_token_enc = ?, token_expires_at = ?, last_sync_error = null, updated_at = ?
		 where id = ?`,
		accessEnc, refreshEnc, exp, time.Now().UTC(), conn.ID,
	)
	conn.AccessTokenEnc = accessEnc
	conn.RefreshTokenEnc = refreshEnc
	conn.TokenExpiresAt = &exp
	conn.LastSyncError = nil
	return tok.AccessToken, nil
}

func markTokenRevoked(ctx context.Context, connID int64) {
	_, _ = db.Exec(ctx,
		`update google_calendar_connections
		 set sync_enabled = false, webhook_channel_id = null, webhook_resource_id = null, webhook_expires_at = null,
		     last_sync_error = ?, updated_at = ?
		 where id = ?`,
		revokedTokenMessage, time.Now().UTC(), connID,
	)
}

func BuildGoogleEventFromCita(cita legacy.AgendaCita, privacyMode string, createMeet bool) Event {
	end := cita.IniciaEn.Add(30 * time.Minute)
	if cita.TerminaEn != nil && cita.TerminaEn.After(cita.IniciaEn) {
		end = *cita.TerminaEn
	}

	summary := fmt.Sprintf("Consulta médica #%d", cita.ID)
	description := fmt.Sprintf("Cita gestionada en Omnia Clinical (ID #%d · Estado: %s).", cita.ID, cita.Estado)
	if privacyMode == "full" {
		name := ""
		if cita.ProspectoNom != nil {
			name = strings.TrimSpace(*cita.ProspectoNom)
		}
		if name == "" && cita.PacienteID != nil {
			name = fmt.Sprintf("Paciente #%d", *cita.PacienteID)
		}
		if name != "" {
			summary = "Consulta: " + name
		}
		if cita.Motivo != nil && strings.TrimSpace(*cita.Motivo) != "" {
			description = fmt.Sprintf("Motivo: %s\nEstado: %s\nOmnia Clinical #%d", strings.TrimSpace(*cita.Motivo), cita.Estado, cita.ID)
		}
	}

	colorID := "9" // blueberry (programada)
	switch cita.Estado {
	case "confirmada", "confirmed":
		colorID = "10" // basil green
	case "completada", "completed":
		colorID = "8" // graphite
	case "cancelada", "cancelled":
		colorID = "11" // tomato
	}

	ev := Event{
		Summary:     summary,
		Description: description,
		ColorID:     colorID,
		Start:       &EventDateTime{DateTime: cita.IniciaEn.UTC().Format(time.RFC3339)},
		End:         &EventDateTime{DateTime: end.UTC().Format(time.RFC3339)},
		ExtendedProperties: &ExtendedProperties{
			Private: map[string]string{
				"omnia_cita_id":   strconv.FormatInt(cita.ID, 10),
				"omnia_tenant_id": strconv.FormatInt(cita.TenantID, 10),
			},
		},
	}

	if createMeet && (cita.GoogleEventID == nil || *cita.GoogleEventID == "") {
		req := &ConferenceCreateRequest{
			RequestID: fmt.Sprintf("omnia-cita-%d-%d", cita.ID, time.Now().Unix()),
		}
		req.ConferenceSolutionKey.Type = "hangoutsMeet"
		ev.ConferenceData = &ConferenceData{CreateRequest: req}
	}
	return ev
}

// PushCita mirrors an Omnia appointment to the doctor's connected Google Calendar (best-effort safe).
func PushCita(ctx context.Context, client *Client, tenantID, userID int64, cita legacy.AgendaCita) error {
	if client == nil || !client.Config.Enabled || userID <= 0 {
		return nil
	}
	conn, err := GetConnection(ctx, tenantID, userID)
	if err != nil || conn == nil || !conn.SyncEnabled {
		return err
	}
	accessToken, err := EnsureValidAccessToken(ctx, client, conn)
	if err != nil {
		return err
	}

	calID := conn.CalendarID
	if calID == "" {
		calID = "primary"
	}

	if cita.Estado == "cancelada" || cita.Estado == "cancelled" {
		if cita.GoogleEventID != nil && *cita.GoogleEventID != "" {
			if err := client.DeleteEvent(ctx, accessToken, calID, *cita.GoogleEventID); err != nil {
				recordSyncError(ctx, conn.ID, err.Error())
				return err
			}
			_ = legacy.UpdateAgendaCitaGoogleMeta(ctx, tenantID, cita.ID, "", calID, "")
		}
		markSynced(ctx, conn.ID, "")
		return nil
	}

	ev := BuildGoogleEventFromCita(cita, conn.PrivacyMode, conn.CreateMeetLinks)
	var saved Event
	if cita.GoogleEventID != nil && *cita.GoogleEventID != "" {
		saved, err = client.UpdateEvent(ctx, accessToken, calID, *cita.GoogleEventID, ev)
	} else {
		saved, err = client.CreateEvent(ctx, accessToken, calID, ev, conn.CreateMeetLinks)
	}
	if err != nil {
		recordSyncError(ctx, conn.ID, err.Error())
		return err
	}

	_ = legacy.UpdateAgendaCitaGoogleMeta(ctx, tenantID, cita.ID, saved.ID, calID, saved.MeetURL())
	markSynced(ctx, conn.ID, "")
	return nil
}

// PullChanges performs incremental sync from Google Calendar into Omnia:
// - Updates matching Omnia appointments if rescheduled or cancelled in Google.
// - Mirrors non-Omnia events into google_calendar_busy_slots to block availability.
func PullChanges(ctx context.Context, client *Client, conn *Connection) (int, error) {
	if client == nil || !client.Config.Enabled || conn == nil || !conn.SyncEnabled {
		return 0, nil
	}
	accessToken, err := EnsureValidAccessToken(ctx, client, conn)
	if err != nil {
		return 0, err
	}
	calID := conn.CalendarID
	if calID == "" {
		calID = "primary"
	}
	syncToken := ""
	if conn.SyncToken != nil {
		syncToken = *conn.SyncToken
	}

	now := time.Now().UTC()
	res, err := client.ListEvents(ctx, accessToken, calID, syncToken, now.AddDate(0, 0, -7), now.AddDate(0, 3, 0))
	if errors.Is(err, ErrSyncTokenExpired) {
		res, err = client.ListEvents(ctx, accessToken, calID, "", now.AddDate(0, 0, -7), now.AddDate(0, 3, 0))
	}
	if err != nil {
		recordSyncError(ctx, conn.ID, err.Error())
		return 0, err
	}

	processed := 0
	for _, ev := range res.Items {
		if strings.TrimSpace(ev.ID) == "" {
			continue
		}
		processed++

		// 1. Check if this event belongs to an Omnia appointment.
		var omniaCitaID int64
		if ev.ExtendedProperties != nil && ev.ExtendedProperties.Private != nil {
			if rawID := ev.ExtendedProperties.Private["omnia_cita_id"]; rawID != "" {
				omniaCitaID, _ = strconv.ParseInt(rawID, 10, 64)
			}
		}
		if omniaCitaID == 0 {
			if existing, ferr := legacy.FindAgendaCitaByGoogleEventID(ctx, conn.TenantID, ev.ID); ferr == nil && existing.ID > 0 {
				omniaCitaID = existing.ID
			}
		}

		if omniaCitaID > 0 {
			if ev.Status == "cancelled" {
				_, _ = legacy.UpdateAgendaCitaStatus(ctx, conn.TenantID, omniaCitaID, "cancelada")
				continue
			}
			start, end, ok := parseEventTimes(ev)
			if ok && end.After(start) {
				_, _ = legacy.RescheduleAgendaCita(ctx, conn.TenantID, omniaCitaID, start, end)
			}
			continue
		}

		// 2. Non-Omnia event -> store or delete as external busy block.
		if ev.Status == "cancelled" {
			_, _ = db.Exec(ctx,
				`delete from google_calendar_busy_slots where tenant_id = ? and user_id = ? and google_event_id = ?`,
				conn.TenantID, conn.UserID, ev.ID,
			)
			continue
		}
		start, end, allDay, ok := parseEventTimesWithAllDay(ev)
		if !ok || !end.After(start) {
			continue
		}
		label := "Ocupado (Google)"
		if conn.PrivacyMode == "full" && strings.TrimSpace(ev.Summary) != "" {
			label = strings.TrimSpace(ev.Summary)
			if len(label) > 120 {
				label = label[:120]
			}
		}
		upsertBusySlot(ctx, conn.TenantID, conn.UserID, ev.ID, label, start, end, allDay)
	}

	markSynced(ctx, conn.ID, res.NextSyncToken)
	return processed, nil
}

func RegisterWatch(ctx context.Context, client *Client, conn *Connection) error {
	if client == nil || !client.Config.Enabled || conn == nil {
		return nil
	}
	if client.Config.WebhookToken == "" || !strings.HasPrefix(client.Config.WebhookURL, "https://") {
		return nil
	}
	accessToken, err := EnsureValidAccessToken(ctx, client, conn)
	if err != nil {
		return err
	}
	calID := conn.CalendarID
	if calID == "" {
		calID = "primary"
	}
	buf := make([]byte, 12)
	_, _ = rand.Read(buf)
	channelID := "omnia-gcal-" + hex.EncodeToString(buf)

	watch, err := client.WatchCalendar(ctx, accessToken, calID, channelID, client.Config.WebhookURL, client.Config.WebhookToken)
	if err != nil {
		return err
	}
	var exp *time.Time
	if ms, perr := strconv.ParseInt(watch.Expiration, 10, 64); perr == nil && ms > 0 {
		t := time.UnixMilli(ms).UTC()
		exp = &t
	}
	_, err = db.Exec(ctx,
		`update google_calendar_connections
		 set webhook_channel_id = ?, webhook_resource_id = ?, webhook_expires_at = ?, updated_at = ?
		 where id = ?`,
		watch.ID, watch.ResourceID, exp, time.Now().UTC(), conn.ID,
	)
	return err
}

func SyncAllConnections(ctx context.Context, client *Client) (int, int) {
	if client == nil || !client.Config.Enabled {
		return 0, 0
	}
	rows, err := db.Select[Connection](ctx,
		`select id, tenant_id, user_id, google_email, calendar_id, access_token_enc, refresh_token_enc,
		        token_expires_at, sync_token, webhook_channel_id, webhook_resource_id, webhook_expires_at,
		        privacy_mode, sync_enabled, create_meet_links, last_synced_at, last_sync_error, created_at, updated_at
		 from google_calendar_connections
		 where sync_enabled = true`,
	)
	if err != nil {
		return 0, 0
	}
	okCount, errCount := 0, 0
	for i := range rows {
		if _, err := PullChanges(ctx, client, &rows[i]); err != nil {
			errCount++
		} else {
			okCount++
		}
	}
	return okCount, errCount
}

func upsertBusySlot(ctx context.Context, tenantID, userID int64, eventID, summary string, start, end time.Time, allDay bool) {
	now := time.Now().UTC()
	res, err := db.Exec(ctx,
		`update google_calendar_busy_slots
		 set summary = ?, starts_at = ?, ends_at = ?, all_day = ?, updated_at = ?
		 where tenant_id = ? and user_id = ? and google_event_id = ?`,
		summary, start.UTC(), end.UTC(), allDay, now, tenantID, userID, eventID,
	)
	if err == nil {
		if n, _ := res.RowsAffected(); n > 0 {
			return
		}
	}
	_, _ = db.Exec(ctx,
		`insert into google_calendar_busy_slots
		 (tenant_id, user_id, google_event_id, summary, starts_at, ends_at, all_day, created_at, updated_at)
		 values (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		tenantID, userID, eventID, summary, start.UTC(), end.UTC(), allDay, now, now,
	)
}

func parseEventTimes(ev Event) (time.Time, time.Time, bool) {
	s, e, _, ok := parseEventTimesWithAllDay(ev)
	return s, e, ok
}

func parseEventTimesWithAllDay(ev Event) (time.Time, time.Time, bool, bool) {
	if ev.Start == nil || ev.End == nil {
		return time.Time{}, time.Time{}, false, false
	}
	if ev.Start.DateTime != "" && ev.End.DateTime != "" {
		s, err1 := time.Parse(time.RFC3339, ev.Start.DateTime)
		e, err2 := time.Parse(time.RFC3339, ev.End.DateTime)
		if err1 == nil && err2 == nil {
			return s.UTC(), e.UTC(), false, true
		}
	}
	if ev.Start.Date != "" && ev.End.Date != "" {
		s, err1 := time.Parse("2006-01-02", ev.Start.Date)
		e, err2 := time.Parse("2006-01-02", ev.End.Date)
		if err1 == nil && err2 == nil {
			return s.UTC(), e.UTC(), true, true
		}
	}
	return time.Time{}, time.Time{}, false, false
}

func markSynced(ctx context.Context, connID int64, nextSyncToken string) {
	now := time.Now().UTC()
	if strings.TrimSpace(nextSyncToken) != "" {
		_, _ = db.Exec(ctx,
			`update google_calendar_connections
			 set sync_token = ?, last_synced_at = ?, last_sync_error = null, updated_at = ?
			 where id = ?`,
			nextSyncToken, now, now, connID,
		)
		return
	}
	_, _ = db.Exec(ctx,
		`update google_calendar_connections
		 set last_synced_at = ?, last_sync_error = null, updated_at = ?
		 where id = ?`,
		now, now, connID,
	)
}

func recordSyncError(ctx context.Context, connID int64, msg string) {
	if len(msg) > 500 {
		msg = msg[:500]
	}
	_, _ = db.Exec(ctx,
		`update google_calendar_connections set last_sync_error = ?, updated_at = ? where id = ?`,
		msg, time.Now().UTC(), connID,
	)
}
