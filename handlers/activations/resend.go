package activations

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"go.laravel.com/db"

	"app/models"
	"app/tenancy"
)

// ErrNoClinicAdmin means the clinic has no user that can receive the activation email.
var ErrNoClinicAdmin = errors.New("no se encontró un administrador para esta clínica")

// ErrAlreadyActivated means the clinic administrator already set a password, so a new activation
// link would only let someone else take over the account.
var ErrAlreadyActivated = errors.New("el administrador de esta clínica ya activó su cuenta")

type activationTarget struct {
	ID                     int64      `db:"id"`
	TenantID               *int64     `db:"tenant_id"`
	Name                   string     `db:"name"`
	Email                  string     `db:"email"`
	Role                   string     `db:"role"`
	EmailVerifiedAt        *time.Time `db:"email_verified_at"`
	PasswordChangeRequired bool       `db:"password_change_required"`
}

// FindClinicAdminForActivation returns the user that should receive a clinic's activation link: the
// clinic owner, else its oldest tenant_admin, else its oldest user. users is protected by row-level
// security and the Super-Admin request has no clinic scope, so the lookup runs in a transaction
// scoped to that one clinic.
func FindClinicAdminForActivation(ctx context.Context, tenantID int64) (models.User, error) {
	var found *activationTarget
	err := db.Transaction(ctx, func(txCtx context.Context) error {
		if _, err := db.Exec(txCtx, "select set_config(?, ?, true)", tenancy.TenantSessionVar, strconv.FormatInt(tenantID, 10)); err != nil {
			return err
		}
		rows, err := db.Select[activationTarget](txCtx,
			`select u.id, u.tenant_id, u.name, u.email, u.role, u.email_verified_at, u.password_change_required
			 from public.users u
			 left join public.tenants t on t.id = u.tenant_id
			 where u.tenant_id = ?
			 order by (u.id = t.owner_user_id) desc, (u.role = 'tenant_admin') desc, u.id asc
			 limit 1`,
			tenantID,
		)
		if err != nil {
			return err
		}
		if len(rows) > 0 {
			found = &rows[0]
		}
		return nil
	})
	if err != nil {
		return models.User{}, err
	}
	if found == nil {
		return models.User{}, ErrNoClinicAdmin
	}
	return models.User{
		ID:                     found.ID,
		TenantID:               found.TenantID,
		Name:                   found.Name,
		Email:                  found.Email,
		Role:                   found.Role,
		EmailVerifiedAt:        found.EmailVerifiedAt,
		PasswordChangeRequired: found.PasswordChangeRequired,
	}, nil
}

// ResendClinicActivation issues a new activation link for a clinic's administrator and sends it right
// away, so the caller can show the real delivery error instead of a queued job that fails later.
// It returns the address the link went to.
func ResendClinicActivation(ctx context.Context, tenantID int64, clinicName string) (string, error) {
	user, err := FindClinicAdminForActivation(ctx, tenantID)
	if err != nil {
		return "", err
	}
	if !user.PasswordChangeRequired && user.EmailVerifiedAt != nil {
		return user.Email, ErrAlreadyActivated
	}
	if _, _, err := IssueTokenWithLink(ctx, &user, IssueOptions{ClinicName: clinicName, SendMode: "sync"}); err != nil {
		return user.Email, fmt.Errorf("%w: %v", ErrActivationNotSent, err)
	}
	return user.Email, nil
}
