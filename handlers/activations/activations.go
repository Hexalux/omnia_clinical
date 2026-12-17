package activations

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/legal"
	"app/mails"
	"app/models"
	"app/security"
	"app/tenancy"
)

const ActivationTTL = 24 * time.Hour

type ActivateInput struct {
	Token       string            `json:"token"`
	Email       string            `json:"email" transform:"lowercase"`
	Password    string            `json:"password"`
	AcceptTerms security.FlexBool `json:"accept_terms"`
}

func (f *ActivateInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Token, rule.Required),
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password, rule.Confirmed),
	)
}

func hashToken(raw string) string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(raw)))
	return hex.EncodeToString(sum[:])
}

type IssueOptions struct {
	ClinicName string
	SendMode   string // "queue" (default), "sync", "none"
}

// IssueToken creates a 24-hour single-use activation token and queues TenantAdminInvitation.
func IssueToken(ctx context.Context, user *models.User, clinicName string) (string, error) {
	_, rawToken, err := IssueTokenWithLink(ctx, user, IssueOptions{
		ClinicName: clinicName,
		SendMode:   "queue",
	})
	return rawToken, err
}

// IssueTokenWithLink creates a 24-hour single-use activation token, returning the activation URL
// and raw token. When SendMode is "sync", the email is sent immediately (used by omnia:setup).
func IssueTokenWithLink(ctx context.Context, user *models.User, opts IssueOptions) (string, string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", "", err
	}
	rawToken := hex.EncodeToString(buf)
	email := strings.ToLower(strings.TrimSpace(user.Email))

	rec := models.TenantActivationToken{
		UserID:    user.ID,
		Email:     email,
		TokenHash: hashToken(rawToken),
		ExpiresAt: time.Now().UTC().Add(ActivationTTL),
	}
	if err := model.Create(ctx, &rec); err != nil {
		return "", "", err
	}

	baseURL := strings.TrimRight(config.From(ctx).App.URL, "/")
	if baseURL == "" {
		baseURL = "http://localhost"
	}
	link := fmt.Sprintf("%s/activar-cuenta/%s?email=%s", baseURL, url.PathEscape(rawToken), url.QueryEscape(email))
	clinicName := strings.TrimSpace(opts.ClinicName)
	if clinicName == "" {
		clinicName = "tu clínica"
	}

	mailable := mails.TenantAdminInvitation{
		Name:       user.Name,
		ClinicName: clinicName,
		URL:        link,
		Hours:      24,
	}

	switch strings.ToLower(strings.TrimSpace(opts.SendMode)) {
	case "none":
	case "sync":
		if err := mail.To(user).Send(ctx, mailable); err != nil {
			return link, rawToken, err
		}
	default:
		if err := mail.To(user).Queue(ctx, mailable); err != nil {
			return link, rawToken, err
		}
	}

	return link, rawToken, nil
}

// withActivationScope runs fn in a transaction on the request connection that row-level security
// lets see and update the account being activated. Public activation requests carry no session, so
// without these settings the restricted production role sees no row in users.
func withActivationScope(ctx context.Context, userID int64, tenantID *int64, fn func(txCtx context.Context) error) error {
	return db.Transaction(ctx, func(txCtx context.Context) error {
		if _, err := db.Exec(txCtx, "select set_config(?, ?, true)", tenancy.UserSessionVar, strconv.FormatInt(userID, 10)); err != nil {
			return err
		}
		if tenantID != nil && *tenantID > 0 {
			if _, err := db.Exec(txCtx, "select set_config(?, ?, true)", tenancy.TenantSessionVar, strconv.FormatInt(*tenantID, 10)); err != nil {
				return err
			}
		}
		return fn(txCtx)
	})
}

// loadActivationUser reads the account an activation token belongs to, scoped to that one user.
func loadActivationUser(ctx context.Context, userID int64) (models.User, error) {
	var user models.User
	err := withActivationScope(ctx, userID, nil, func(txCtx context.Context) error {
		found, err := model.Find[models.User](txCtx, userID)
		if err != nil {
			return err
		}
		user = found
		return nil
	})
	return user, err
}

func findValidToken(ctx context.Context, email, rawToken string) (*models.TenantActivationToken, error) {
	rows, err := db.Select[models.TenantActivationToken](ctx,
		`select id, user_id, email, token_hash, expires_at, used_at, created_at, updated_at
		 from tenant_activation_tokens
		 where email = ? and token_hash = ? and used_at is null and expires_at > ?
		 limit 1`,
		strings.ToLower(strings.TrimSpace(email)),
		hashToken(rawToken),
		time.Now().UTC(),
	)
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, nil
	}
	return &rows[0], nil
}

func Show(r *web.Request) *web.Response {
	token := r.PathValue("token")
	email := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("email")))
	tokenExpired := false
	requiresTerms := !legal.IsOnPremise()

	if email != "" {
		rec, err := findValidToken(r, email, token)
		if err != nil {
			return web.Fail(err)
		}
		if rec == nil {
			tokenExpired = true
		} else if u, uerr := loadActivationUser(r, rec.UserID); uerr == nil {
			if needs, _, nerr := legal.NeedsAcceptance(r, &u); nerr == nil {
				requiresTerms = needs
			}
		}
	}

	return inertia.Render("Auth/ActivateTenant", inertia.Props{
		"token":                   token,
		"email":                   email,
		"tokenExpired":            tokenExpired,
		"requiresTermsAcceptance": requiresTerms,
		"termsVersion":            legal.TermsVersion,
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[ActivateInput]()
	if err != nil {
		return web.Fail(err)
	}

	rec, err := findValidToken(r, form.Email, form.Token)
	if err != nil {
		return web.Fail(err)
	}
	if rec == nil {
		return web.Invalid("email", "El enlace de activación no es válido o expiró (vigencia máxima de 24 horas).")
	}

	user, err := loadActivationUser(r, rec.UserID)
	if err != nil {
		return web.Invalid("email", "No se pudo localizar la cuenta asociada al enlace.")
	}

	needsTerms, _, _ := legal.NeedsAcceptance(r, &user)
	if needsTerms && !bool(form.AcceptTerms) {
		return web.Invalid("accept_terms", "Debes aceptar los Términos y Condiciones y el Aviso de Privacidad para activar tu cuenta.")
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	now := time.Now().UTC()
	verifiedAt := user.EmailVerifiedAt
	if verifiedAt == nil {
		verifiedAt = &now
	}

	if err := withActivationScope(r, user.ID, user.TenantID, func(txCtx context.Context) error {
		if err := model.Update(txCtx, &user, db.Values{
			"password":                 hashed,
			"email_verified_at":        verifiedAt,
			"password_change_required": false,
		}); err != nil {
			return err
		}

		if err := model.Update(txCtx, rec, db.Values{
			"used_at": now,
		}); err != nil {
			return err
		}

		if user.TenantID != nil && *user.TenantID > 0 {
			if tenant, err := model.Find[models.Tenant](txCtx, *user.TenantID); err == nil {
				_ = model.Update(txCtx, &tenant, db.Values{
					"is_active": true,
					"estado":    "activo",
				})
			}
		}
		return nil
	}); err != nil {
		return web.Fail(err)
	}

	if needsTerms {
		_ = legal.RecordAcceptance(r, &user, r.IP(), r.Header.Get("User-Agent"))
		_ = security.RecordAudit(r, "legal.terms_accepted", "users", user.ID, map[string]any{
			"terms_version": legal.TermsVersion,
		})
	}

	_ = security.RecordAudit(r, "tenant.admin_activated", "users", user.ID, nil)

	return web.RedirectRoute("login").With("status", "Tu clínica fue activada y tu contraseña ha sido creada correctamente. Ya puedes iniciar sesión.")
}
