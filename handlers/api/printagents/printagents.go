package printagents

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"net/http"
	"slices"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/security"
	"app/tenancy"
)

var allowedOperations = []string{"heartbeat", "claim", "transition"}
var allowedActions = []string{"start", "status", "unreachable", "spooled", "completed", "uncertain", "cancelled"}

type HeartbeatInput struct {
	Printers []string `json:"printers"`
}

func (f *HeartbeatInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Printers, rule.Max(50)),
	)
}

type TransitionInput struct {
	JobID        string  `json:"job_id"`
	Lease        string  `json:"lease"`
	Action       string  `json:"action"`
	RemoteID     *int    `json:"remote_id"`
	Confirmation *string `json:"confirmation"`
}

func (f *TransitionInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.JobID, rule.Required),
		rule.Field(&f.Lease, rule.Required),
		rule.Field(&f.Action, rule.Required),
	)
}

func Handle(r *web.Request) *web.Response {
	id := r.PathValue("id")
	operation := r.PathValue("operation")
	if id == "" || !slices.Contains(allowedOperations, operation) {
		return web.Abort(http.StatusNotFound)
	}

	agent, err := model.Query[models.PrintAgent]().WhereEq("uuid", id).First(r)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}

	token := security.BearerFromHeader(r)
	if len(token) != 64 || agent.RevokedAt != nil || subtle.ConstantTimeCompare([]byte(agent.TokenHash), []byte(security.HashToken(token))) != 1 {
		return web.Abort(http.StatusUnauthorized)
	}

	var res *web.Response
	if err := tenancy.RunInTenant(r, agent.TenantID, nil, func(txCtx context.Context) error {
		allowed, err := security.HasLicense(txCtx, agent.TenantID, "integracion")
		if err != nil {
			return err
		}
		if !allowed {
			res = web.Abort(http.StatusForbidden)
			return nil
		}

		req := r.WithContext(txCtx)
		switch operation {
		case "heartbeat":
			form, err := req.Validate[HeartbeatInput]()
			if err != nil {
				res = web.Fail(err)
				return nil
			}
			caps, _ := json.Marshal(form.Printers)
			now := time.Now().UTC()
			if err := model.Update(txCtx, &agent, db.Values{
				"capabilities_json": string(caps),
				"last_seen_at":      now,
			}); err != nil {
				return err
			}
			res = web.JSON(map[string]bool{"accepted": true})

		case "claim":
			job, err := model.Query[models.PrintJob]().
				WhereEq("tenant_id", agent.TenantID).
				WhereEq("state", "pending").
				OrderBy("id").
				First(txCtx)
			if err != nil {
				if db.IsNotFound(err) {
					res = web.JSON(map[string]any{"job": nil}).WithHeader("Cache-Control", "no-store, private")
					return nil
				}
				return err
			}
			lease, _, err := security.GenerateBearerToken()
			if err != nil {
				return err
			}
			if err := model.Update(txCtx, &job, db.Values{
				"agent_uuid":  agent.UUID,
				"state":       "claimed",
				"lease_token": lease,
			}); err != nil {
				return err
			}
			res = web.JSON(map[string]any{
				"job": map[string]any{
					"uuid":    job.UUID,
					"lease":   lease,
					"payload": json.RawMessage(job.PayloadJSON),
				},
			}).WithHeader("Cache-Control", "no-store, private")

		case "transition":
			form, err := req.Validate[TransitionInput]()
			if err != nil {
				res = web.Fail(err)
				return nil
			}
			if !slices.Contains(allowedActions, form.Action) {
				res = web.JSON(map[string]string{"error": "Acción inválida."}).WithStatus(http.StatusUnprocessableEntity)
				return nil
			}
			job, err := model.Query[models.PrintJob]().
				WhereEq("tenant_id", agent.TenantID).
				WhereEq("uuid", form.JobID).
				First(txCtx)
			if err != nil {
				if db.IsNotFound(err) {
					res = web.Abort(http.StatusNotFound)
					return nil
				}
				return err
			}
			if job.LeaseToken == nil || subtle.ConstantTimeCompare([]byte(*job.LeaseToken), []byte(form.Lease)) != 1 {
				res = web.Abort(http.StatusForbidden)
				return nil
			}
			nextState := form.Action
			if nextState == "start" || nextState == "status" {
				nextState = "claimed"
			}
			if err := model.Update(txCtx, &job, db.Values{
				"state":        nextState,
				"remote_id":    form.RemoteID,
				"confirmation": form.Confirmation,
			}); err != nil {
				return err
			}
			res = web.JSON(map[string]string{"state": nextState})
		}

		return nil
	}); err != nil {
		return web.Fail(err)
	}

	return res
}
