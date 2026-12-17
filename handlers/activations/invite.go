package activations

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/hash"

	"app/legacy"
	"app/models"
)

// ErrEmailInUse is returned when the clinic administrator's email already belongs to a user.
var ErrEmailInUse = errors.New("ya existe un usuario con ese correo; usa otro correo para el administrador de la clínica")

// EmailInUse reports whether any user (in any clinic) already has this email.
func EmailInUse(ctx context.Context, email string) (bool, error) {
	type countRow struct {
		C int `db:"c"`
	}
	row, err := db.SelectOne[countRow](ctx,
		`select count(*)::int as c from users where lower(email) = ?`,
		strings.ToLower(strings.TrimSpace(email)),
	)
	if err != nil {
		return false, err
	}
	return row.C > 0, nil
}

// InviteClinicAdmin creates the first administrator of a newly registered clinic, makes them its owner
// and queues the activation email. The account has no usable password until it is activated.
func InviteClinicAdmin(ctx context.Context, tenantID int64, clinicName, email string, permissions []string) (models.User, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if inUse, err := EmailInUse(ctx, email); err != nil {
		return models.User{}, err
	} else if inUse {
		return models.User{}, ErrEmailInUse
	}

	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return models.User{}, err
	}
	unusable, err := hash.Make(ctx, hex.EncodeToString(buf))
	if err != nil {
		return models.User{}, err
	}

	name := "Administrador " + strings.TrimSpace(clinicName)
	created, err := legacy.CreateTenantUser(ctx, tenantID, legacy.CreateTenantUserInput{
		Name:         strings.TrimSpace(name),
		Email:        email,
		PasswordHash: unusable,
		Role:         "tenant_admin",
		Permissions:  permissions,
	})
	if err != nil {
		return models.User{}, err
	}

	if _, err := db.Exec(legacy.Conn(ctx),
		`update public.tenants set owner_user_id = ?, updated_at = now() where id = ? and owner_user_id is null`,
		created.ID, tenantID,
	); err != nil {
		return models.User{}, err
	}

	// The user row was written through the legacy connection; build the model from what it returned
	// instead of reading it back through the request connection, which may not see it yet.
	tenant := created.TenantID
	user := models.User{
		ID:                     created.ID,
		TenantID:               &tenant,
		Name:                   created.Name,
		Email:                  created.Email,
		Role:                   created.Role,
		PasswordChangeRequired: created.PasswordChangeRequired,
	}
	if _, err := IssueToken(ctx, &user, clinicName); err != nil {
		return user, err
	}
	return user, nil
}
