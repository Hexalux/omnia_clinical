package webops

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/queue"
	"go.laravel.com/web"

	"app/mails"
	"app/security"
)

// stalledAfter is how long a job may wait before the panel warns that no worker is taking jobs.
const stalledAfter = 3 * time.Minute

type mailQueueFailure struct {
	ID       string    `json:"id"`
	Job      string    `json:"job"`
	Error    string    `json:"error"`
	FailedAt time.Time `json:"failed_at"`
}

// mailQueueStatus is what the Super-Admin panel shows about outgoing mail and its queue.
type mailQueueStatus struct {
	EffectiveMailer string             `json:"effective_mailer"`
	Connection      string             `json:"connection"`
	Async           bool               `json:"async"`
	Pending         int64              `json:"pending"`
	Delayed         int64              `json:"delayed"`
	Reserved        int64              `json:"reserved"`
	OldestPending   *time.Time         `json:"oldest_pending,omitempty"`
	WorkerStalled   bool               `json:"worker_stalled"`
	FailedCount     int                `json:"failed_count"`
	Failures        []mailQueueFailure `json:"failures"`
	Error           string             `json:"error,omitempty"`
}

func loadMailQueueStatus(ctx context.Context) (st mailQueueStatus) {
	st = mailQueueStatus{EffectiveMailer: mails.EffectiveMailer(ctx), Failures: []mailQueueFailure{}}
	// The panel must still render if the queue cannot be inspected.
	defer func() {
		if rec := recover(); rec != nil {
			slog.WarnContext(ctx, "admin: no se pudo leer la cola de correos", "panic", rec)
			st.Error = "no se pudo leer el estado de la cola"
		}
	}()
	q := queue.From(ctx)
	if q == nil {
		st.Error = "la cola no está configurada"
		return st
	}
	conn := strings.TrimSpace(config.From(ctx).Mail.QueueConnection)
	if conn == "" {
		conn = q.DefaultConnection()
	}
	st.Connection = conn
	st.Async = q.Delays(conn)
	if st.Async {
		sizes, ok, err := q.Sizes(ctx, conn, strings.TrimSpace(config.From(ctx).Mail.Queue))
		if err != nil {
			st.Error = "no se pudo leer la cola: " + err.Error()
		} else if ok {
			st.Pending, st.Delayed, st.Reserved = sizes.Pending, sizes.Delayed, sizes.Reserved
			if !sizes.OldestPending.IsZero() {
				oldest := sizes.OldestPending.UTC()
				st.OldestPending = &oldest
				st.WorkerStalled = sizes.Pending > 0 && time.Since(oldest) > stalledAfter
			}
		}
	}
	if failed := q.Failed(); failed != nil {
		all, err := failed.All(ctx)
		if err != nil {
			if st.Error == "" {
				st.Error = "no se pudieron leer los trabajos fallidos: " + err.Error()
			}
		} else {
			st.FailedCount = len(all)
			for i, job := range all {
				if i >= 5 {
					break
				}
				st.Failures = append(st.Failures, mailQueueFailure{
					ID:       string(job.ID),
					Job:      failedJobName(job.Payload),
					Error:    firstLine(job.Error, 300),
					FailedAt: job.FailedAt.UTC(),
				})
			}
		}
	}
	return st
}

// failedJobName names a failed job for the panel, using the mailable's name for queued emails.
func failedJobName(payload []byte) string {
	var p struct {
		Job  string          `json:"job"`
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(payload, &p); err != nil {
		return "desconocido"
	}
	var data struct {
		Mailable string `json:"mailable"`
	}
	if len(p.Data) > 0 && json.Unmarshal(p.Data, &data) == nil && data.Mailable != "" {
		return data.Mailable
	}
	if p.Job == "" {
		return "desconocido"
	}
	return p.Job
}

func firstLine(s string, max int) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		s = s[:i]
	}
	if len(s) > max {
		s = s[:max] + "…"
	}
	return s
}

// AdminRetryFailedMail puts every failed job back on its queue so the worker tries it again,
// for example after fixing the SMTP settings.
func AdminRetryFailedMail(r *web.Request) *web.Response {
	if !isSuperAdmin(r) {
		return web.Abort(http.StatusForbidden)
	}
	q := queue.From(r)
	if q == nil || q.Failed() == nil {
		inertia.Flash(r, "toast", "La cola no guarda trabajos fallidos en este servidor.")
		return web.RedirectRoute("admin.index")
	}
	all, err := q.Failed().All(r)
	if err != nil {
		return web.Fail(err)
	}
	retried := 0
	for _, job := range all {
		if err := queue.Retry(r, job); err != nil {
			slog.ErrorContext(r, "no se pudo reintentar un trabajo fallido", "job_id", job.ID, "error", err)
			continue
		}
		retried++
	}
	_ = security.RecordAudit(r, "admin.queue_failed_retried", "failed_jobs", 0, map[string]any{
		"total":   len(all),
		"retried": retried,
	})
	msg := "No había trabajos fallidos para reintentar."
	switch {
	case len(all) > 0 && retried == len(all):
		msg = "Se volvieron a poner en la cola " + strconv.Itoa(retried) + " trabajos fallidos."
	case len(all) > 0:
		msg = "Se reintentaron " + strconv.Itoa(retried) + " de " + strconv.Itoa(len(all)) + " trabajos fallidos; revisa el registro del servidor."
	}
	inertia.Flash(r, "toast", msg)
	return web.RedirectRoute("admin.index")
}
