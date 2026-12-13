package webhooks

import (
	"crypto/hmac"
	"net/http"
	"strings"

	"go.laravel.com/web"

	"app/gcal"
)

// GoogleCalendarReceive handles Google Calendar push notification webhooks.
// Verifies X-Goog-Channel-Token against GOOGLE_WEBHOOK_TOKEN and triggers incremental sync.
func GoogleCalendarReceive(r *web.Request) *web.Response {
	cfg := gcal.LoadConfig()
	if cfg.WebhookToken == "" {
		return web.JSON(map[string]string{"message": "Google Calendar webhook no configurado."}).WithStatus(http.StatusServiceUnavailable)
	}

	token := strings.TrimSpace(r.Header.Get("X-Goog-Channel-Token"))
	if token == "" || !hmac.Equal([]byte(token), []byte(cfg.WebhookToken)) {
		return web.JSON(map[string]string{"message": "Token de canal inválido."}).WithStatus(http.StatusUnauthorized)
	}

	state := strings.ToLower(strings.TrimSpace(r.Header.Get("X-Goog-Resource-State")))
	if state == "sync" {
		return web.JSON(map[string]string{"status": "ok", "state": "sync"})
	}

	channelID := strings.TrimSpace(r.Header.Get("X-Goog-Channel-ID"))
	if channelID == "" {
		return web.JSON(map[string]string{"status": "ignored"})
	}

	conn, err := gcal.GetConnectionByChannel(r, channelID)
	if err != nil || conn == nil {
		return web.JSON(map[string]string{"status": "unknown_channel"})
	}

	count, err := gcal.PullChanges(r, gcal.NewClient(cfg), conn)
	if err != nil {
		return web.JSON(map[string]any{"status": "error", "message": err.Error()}).WithStatus(http.StatusOK)
	}
	return web.JSON(map[string]any{"status": "synced", "events": count})
}
