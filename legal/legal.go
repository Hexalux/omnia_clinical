package legal

import (
	"context"
	"os"
	"strings"
	"time"

	"go.laravel.com/db"

	"app/models"
)

const (
	TermsVersion   = "2026-12-v1"
	PrivacyVersion = "2026-12-v1"
)

type Config struct {
	EntityName     string `json:"entity_name"`
	RFC            string `json:"rfc"`
	Address        string `json:"address"`
	PrivacyEmail   string `json:"privacy_email"`
	DeploymentMode string `json:"deployment_mode"`
	TermsVersion   string `json:"terms_version"`
	PrivacyVersion string `json:"privacy_version"`
	EffectiveDate  string `json:"effective_date"`
}

func LoadConfig() Config {
	entity := strings.TrimSpace(os.Getenv("LEGAL_ENTITY_NAME"))
	if entity == "" {
		entity = "MANUEL ANTONIO TUT SOLORZANO"
	}
	rfc := strings.TrimSpace(os.Getenv("LEGAL_RFC"))
	if rfc == "" {
		rfc = "TUSM8312184H8"
	}
	addr := strings.TrimSpace(os.Getenv("LEGAL_ADDRESS"))
	if addr == "" {
		addr = "C140 #1394"
	}
	email := strings.TrimSpace(os.Getenv("LEGAL_PRIVACY_EMAIL"))
	if email == "" {
		email = "privacidad@hexalux.mx"
	}
	mode := strings.ToLower(strings.TrimSpace(os.Getenv("DEPLOYMENT_MODE")))
	if mode != "on_premise" {
		mode = "saas"
	}

	return Config{
		EntityName:     entity,
		RFC:            rfc,
		Address:        addr,
		PrivacyEmail:   email,
		DeploymentMode: mode,
		TermsVersion:   TermsVersion,
		PrivacyVersion: PrivacyVersion,
		EffectiveDate:  "12 de diciembre de 2026",
	}
}

func IsOnPremise() bool {
	return LoadConfig().DeploymentMode == "on_premise"
}

// NeedsAcceptance determines whether the given user must accept Terms & Privacy:
//   - On-Premise mode: required ONLY ONCE at platform level when the superadmin performs
//     their initial setup / password change.
//   - Multi-Tenant (SaaS) mode: required ONCE per tenant when the tenant admin activates
//     their account or completes their initial password change.
func NeedsAcceptance(ctx context.Context, user *models.User) (bool, string, error) {
	if user == nil {
		return false, "", nil
	}
	type countRow struct {
		C int `db:"c"`
	}

	if IsOnPremise() {
		if !strings.EqualFold(user.Role, "superadmin") {
			return false, "platform", nil
		}
		row, err := db.SelectOne[countRow](ctx,
			`select count(*) as c from legal_acceptances where scope = 'platform' and terms_version = ?`,
			TermsVersion,
		)
		if err != nil {
			return true, "platform", err
		}
		return row.C == 0, "platform", nil
	}

	// Multi-Tenant SaaS mode
	if user.TenantID == nil || *user.TenantID <= 0 {
		return false, "tenant", nil
	}
	row, err := db.SelectOne[countRow](ctx,
		`select count(*) as c from legal_acceptances where scope = 'tenant' and tenant_id = ? and terms_version = ?`,
		*user.TenantID, TermsVersion,
	)
	if err != nil {
		return true, "tenant", err
	}
	return row.C == 0, "tenant", nil
}

func RecordAcceptance(ctx context.Context, user *models.User, ipAddress, userAgent string) error {
	if user == nil {
		return nil
	}
	cfg := LoadConfig()
	scope := "tenant"
	var tenantID any = nil
	if cfg.DeploymentMode == "on_premise" {
		scope = "platform"
	} else if user.TenantID != nil && *user.TenantID > 0 {
		tenantID = *user.TenantID
	}

	if len(userAgent) > 500 {
		userAgent = userAgent[:500]
	}
	now := time.Now().UTC()

	if _, err := db.Exec(ctx,
		`insert into legal_acceptances
		 (scope, tenant_id, user_id, terms_version, privacy_version, deployment_mode, ip_address, user_agent, accepted_at, created_at, updated_at)
		 values (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		scope, tenantID, user.ID, cfg.TermsVersion, cfg.PrivacyVersion, cfg.DeploymentMode,
		strings.TrimSpace(ipAddress), strings.TrimSpace(userAgent), now, now, now,
	); err != nil {
		return err
	}

	if scope == "tenant" && user.TenantID != nil && *user.TenantID > 0 {
		_, _ = db.Exec(ctx,
			`update tenants set terms_accepted_at = ?, terms_version = ?, updated_at = ? where id = ?`,
			now, cfg.TermsVersion, now, *user.TenantID,
		)
	}
	return nil
}
