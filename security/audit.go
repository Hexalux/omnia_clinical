package security

import (
	"context"
	"encoding/json"
	"strconv"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/support"
	"app/tenancy"
)

func RecordAudit(ctx context.Context, action, entityType string, entityID int64, metadata map[string]any) error {
	tenant, ok := tenancy.FromContext(ctx)
	if !ok {
		return nil
	}

	var userID *int64
	if u := models.CurrentUser(ctx); u != nil {
		id := u.ID
		userID = &id
	}

	var entityIDPtr *string
	if entityID > 0 {
		s := strconv.FormatInt(entityID, 10)
		entityIDPtr = &s
	}

	var metaPtr *string
	if len(metadata) > 0 {
		if raw, err := json.Marshal(metadata); err == nil {
			s := string(raw)
			metaPtr = &s
		}
	}

	var ipPtr *string
	if r, ok := ctx.(*web.Request); ok {
		ip := r.IP()
		ipPtr = &ip
	}

	var supportSessionID *int64
	if active, ok := support.FromContext(ctx); ok {
		id := active.SessionID
		supportSessionID = &id
	}

	entry := models.AuditLog{
		TenantID:         tenant.ID,
		UserID:           userID,
		SupportSessionID: supportSessionID,
		Action:           action,
		EntityType:       entityType,
		EntityID:         entityIDPtr,
		MetadataJSON:     metaPtr,
		IPAddress:        ipPtr,
	}

	// Run inside a nested transaction (SAVEPOINT in PostgreSQL) so an audit
	// schema/permission error can never abort the caller's outer transaction.
	return db.Transaction(ctx, func(txCtx context.Context) error {
		return model.Create(txCtx, &entry)
	})
}
