package security

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/log"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/tenancy"
)

type apiTokenContextKey struct{}

type AuthenticatedToken struct {
	Token  models.PersonalAccessToken
	Scopes []string
}

var errAPIRollback = errors.New("security: rollback api transaction")

func TokenFromContext(ctx context.Context) (AuthenticatedToken, bool) {
	t, ok := ctx.Value(apiTokenContextKey{}).(AuthenticatedToken)
	return t, ok
}

func GenerateBearerToken() (plain string, hash string, err error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", "", err
	}
	plain = hex.EncodeToString(buf)
	sum := sha256.Sum256([]byte(plain))
	return plain, hex.EncodeToString(sum[:]), nil
}

func HashToken(plain string) string {
	sum := sha256.Sum256([]byte(plain))
	return hex.EncodeToString(sum[:])
}

func BearerFromHeader(r *web.Request) string {
	h := strings.TrimSpace(r.Header.Get("Authorization"))
	if len(h) < 7 || !strings.EqualFold(h[:7], "Bearer ") {
		return ""
	}
	return strings.TrimSpace(h[7:])
}

// RequireBearerToken authenticates API v1 requests using SHA-256 hashed tokens,
// resolves the active tenant, and wraps downstream handlers in an RLS transaction.
type RequireBearerToken struct{}

func (RequireBearerToken) Handle(r *web.Request, next web.Next) *web.Response {
	plain := BearerFromHeader(r)
	if plain == "" {
		return web.JSON(map[string]string{"message": "Token de acceso requerido."}).WithStatus(http.StatusUnauthorized)
	}

	tok, err := model.Query[models.PersonalAccessToken]().
		WhereEq("token_hash", HashToken(plain)).
		First(r)
	if err != nil {
		if db.IsNotFound(err) {
			return web.JSON(map[string]string{"message": "Token inválido o revocado."}).WithStatus(http.StatusUnauthorized)
		}
		return web.Fail(err)
	}

	now := time.Now().UTC()
	if tok.ExpiresAt != nil && tok.ExpiresAt.Before(now) {
		return web.JSON(map[string]string{"message": "Token expirado."}).WithStatus(http.StatusUnauthorized)
	}

	user, err := model.Find[models.User](r, tok.UserID)
	if err != nil || user.TenantID == nil || *user.TenantID != tok.TenantID {
		return web.JSON(map[string]string{"message": "Usuario o clínica no válidos."}).WithStatus(http.StatusUnauthorized)
	}

	tenant, err := model.Find[models.Tenant](r, tok.TenantID)
	if err != nil || tenant.IsDisabled() {
		return web.JSON(map[string]string{"message": "Clínica deshabilitada."}).WithStatus(http.StatusForbidden)
	}

	var scopes []string
	_ = json.Unmarshal([]byte(tok.ScopesJSON), &scopes)

	_ = model.Update(r, &tok, db.Values{"last_used_at": now})

	var res *web.Response
	txErr := tenancy.RunInTenant(r, tenant.ID, &user.ID, func(txCtx context.Context) error {
		scoped := auth.WithUser(txCtx, &user)
		scoped = tenancy.WithTenant(scoped, tenant)
		scoped = context.WithValue(scoped, apiTokenContextKey{}, AuthenticatedToken{Token: tok, Scopes: scopes})
		scoped = log.With(scoped, "tenant_id", tenant.ID)
		res = next(r.WithContext(scoped))
		if res != nil && res.Status >= http.StatusInternalServerError {
			return errAPIRollback
		}
		return nil
	})
	if txErr != nil && !errors.Is(txErr, errAPIRollback) {
		return web.Fail(txErr)
	}

	return res
}

type RequireScope struct {
	Scope string
}

func (m RequireScope) Handle(r *web.Request, next web.Next) *web.Response {
	tok, ok := TokenFromContext(r)
	if !ok || !slices.Contains(tok.Scopes, m.Scope) {
		return web.JSON(map[string]string{"message": "El token no cuenta con el alcance requerido."}).WithStatus(http.StatusForbidden)
	}
	return next(r)
}
