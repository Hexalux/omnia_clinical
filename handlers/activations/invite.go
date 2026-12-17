package activations

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/hash"

	"app/legacy"
	"app/models"
)

// ErrEmailInUse is returned when the clinic administrator's email already belongs to a user.
var ErrEmailInUse = errors.New("ya existe un usuario con ese correo; usa otro correo para el administrador de la clínica")

// EmailInUse reports whether any user (in any clinic) already has this email. Users are under
// row-level security, so the lookup runs with the platform bypass to see every clinic.
func EmailInUse(ctx context.Context, email string) (bool, error) {
	var inUse bool
	err := withPlatformTx(ctx, func(txCtx context.Context) error {
		var qerr error
		inUse, qerr = emailInUseTx(txCtx, email)
		return qerr
	})
	return inUse, err
}

func withPlatformTx(ctx context.Context, fn func(txCtx context.Context) error) error {
	return db.Transaction(legacy.Conn(ctx), func(txCtx context.Context) error {
		if _, err := db.Exec(txCtx, "select set_config('app.tenant_bypass', 'on', true)"); err != nil {
			return err
		}
		return fn(txCtx)
	})
}

func emailInUseTx(txCtx context.Context, email string) (bool, error) {
	type countRow struct {
		C int `db:"c"`
	}
	row, err := db.SelectOne[countRow](txCtx,
		`select count(*)::int as c from public.users where lower(email) = ?`,
		strings.ToLower(strings.TrimSpace(email)),
	)
	if err != nil {
		return false, err
	}
	return row.C > 0, nil
}

func unusablePasswordHash(ctx context.Context) (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hash.Make(ctx, hex.EncodeToString(buf))
}

func isUniqueEmailViolation(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "users_email_unique") || (strings.Contains(msg, "23505") && strings.Contains(msg, "email"))
}

// RegisterClinicWithAdmin creates a clinic and its first administrator in one transaction, so a
// repeated email leaves no clinic behind, then queues the activation email. When only the email
// step fails, the clinic and its administrator exist and the error is returned with them, so the
// panel can offer "Reenviar activación".
func RegisterClinicWithAdmin(ctx context.Context, in legacy.CreateAdminTenantInput, permissions []string) (legacy.AdminTenant, models.User, error) {
	email := strings.ToLower(strings.TrimSpace(in.Email))
	in.Email = email
	in.Name = strings.TrimSpace(in.Name)
	unusable, err := unusablePasswordHash(ctx)
	if err != nil {
		return legacy.AdminTenant{}, models.User{}, err
	}

	var tenant legacy.AdminTenant
	var created legacy.TenantUserItem
	err = withPlatformTx(ctx, func(txCtx context.Context) error {
		// Two registrations with the same email wait for each other here instead of racing.
		if _, err := db.Exec(txCtx, "select pg_advisory_xact_lock(hashtext(?))", "clinic-admin-email:"+email); err != nil {
			return err
		}
		inUse, err := emailInUseTx(txCtx, email)
		if err != nil {
			return err
		}
		if inUse {
			return ErrEmailInUse
		}
		tenant, err = legacy.InsertAdminTenant(txCtx, in)
		if err != nil {
			return err
		}
		created, err = legacy.InsertTenantUser(txCtx, tenant.ID, legacy.CreateTenantUserInput{
			Name:         "Administrador " + tenant.Name,
			Email:        email,
			PasswordHash: unusable,
			Role:         "tenant_admin",
			Permissions:  permissions,
		})
		if err != nil {
			return err
		}
		_, err = db.Exec(txCtx,
			`update public.tenants set owner_user_id = ?, updated_at = now() where id = ? and owner_user_id is null`,
			created.ID, tenant.ID,
		)
		return err
	})
	if err != nil {
		if isUniqueEmailViolation(err) {
			err = ErrEmailInUse
		}
		return legacy.AdminTenant{}, models.User{}, err
	}

	tenantID := created.TenantID
	user := models.User{
		ID:                     created.ID,
		TenantID:               &tenantID,
		Name:                   created.Name,
		Email:                  created.Email,
		Role:                   created.Role,
		PasswordChangeRequired: created.PasswordChangeRequired,
	}
	if _, err := IssueToken(ctx, &user, tenant.Name); err != nil {
		return tenant, user, fmt.Errorf("%w: %v", ErrActivationNotSent, err)
	}
	return tenant, user, nil
}

// ErrActivationNotSent means the clinic and its administrator were created but the activation
// email could not be queued.
var ErrActivationNotSent = errors.New("la clínica se registró, pero no se pudo enviar el correo de activación")

// InviteClinicAdmin creates the first administrator of a newly registered clinic, makes them its owner
// and queues the activation email. The account has no usable password until it is activated.
func InviteClinicAdmin(ctx context.Context, tenantID int64, clinicName, email string, permissions []string) (models.User, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if inUse, err := EmailInUse(ctx, email); err != nil {
		return models.User{}, err
	} else if inUse {
		return models.User{}, ErrEmailInUse
	}

	unusable, err := unusablePasswordHash(ctx)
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
