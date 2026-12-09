package webhooks

import (
	"net/http"
	"strings"
	"time"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/security"
	"app/tenancy"
)

type IntegrationEventInput struct {
	EventType      string         `json:"event_type"`
	IdempotencyKey string         `json:"idempotency_key"`
	Source         string         `json:"source"`
	Payload        map[string]any `json:"payload"`
}

func (f *IntegrationEventInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.EventType, rule.Required, rule.Max(80)),
		rule.Field(&f.IdempotencyKey, rule.Required, rule.Max(120)),
	)
}

func StoreIntegrationEvent(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	form, err := r.Validate[IntegrationEventInput]()
	if err != nil {
		return web.Fail(err)
	}

	source := strings.TrimSpace(form.Source)
	if source == "" {
		source = "external"
	}

	_ = security.RecordAudit(r, "integration.event_received", "integration_events", tenant.ID, map[string]any{
		"event_type":      form.EventType,
		"idempotency_key": form.IdempotencyKey,
		"source":          source,
	})

	return web.JSON(map[string]any{
		"status":          "accepted",
		"tenant_id":       tenant.ID,
		"event_type":      form.EventType,
		"idempotency_key": form.IdempotencyKey,
		"received_at":     time.Now().UTC().Format(time.RFC3339),
	}).WithStatus(http.StatusAccepted)
}
