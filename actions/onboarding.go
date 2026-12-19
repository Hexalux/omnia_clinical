package actions

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/db"

	"app/tenancy"
)

const TenantAdminTourKey = "tenant_admin_v1"

type OnboardingState struct {
	TourKey         string     `json:"tour_key"`
	CurrentStep     int        `json:"current_step"`
	CompletedAt     *time.Time `json:"completed_at"`
	DismissedAt     *time.Time `json:"dismissed_at"`
	ShouldAutoStart bool       `json:"should_auto_start"`
}

type onboardingRow struct {
	TourKey     string       `db:"tour_key"`
	CurrentStep int          `db:"current_step"`
	CompletedAt sql.NullTime `db:"completed_at"`
	DismissedAt sql.NullTime `db:"dismissed_at"`
}

func (r onboardingRow) toState() OnboardingState {
	out := OnboardingState{
		TourKey:     r.TourKey,
		CurrentStep: r.CurrentStep,
	}
	if r.CompletedAt.Valid {
		t := r.CompletedAt.Time
		out.CompletedAt = &t
	}
	if r.DismissedAt.Valid {
		t := r.DismissedAt.Time
		out.DismissedAt = &t
	}
	out.ShouldAutoStart = out.CompletedAt == nil && out.DismissedAt == nil
	return out
}

func IsTenantAdminRole(role string) bool {
	switch strings.ToLower(strings.TrimSpace(role)) {
	case "tenant_admin", "admin":
		return true
	default:
		return false
	}
}

func IsValidOnboardingTourKey(tourKey string) bool {
	return strings.TrimSpace(tourKey) == TenantAdminTourKey
}

func GetUserOnboardingState(ctx context.Context, userID, tenantID int64, tourKey string) (OnboardingState, error) {
	tourKey = strings.TrimSpace(tourKey)
	if tourKey == "" {
		tourKey = TenantAdminTourKey
	}
	state := OnboardingState{
		TourKey:         tourKey,
		CurrentStep:     0,
		ShouldAutoStart: true,
	}
	if userID <= 0 || tenantID <= 0 {
		state.ShouldAutoStart = false
		return state, nil
	}

	err := tenancy.RunInTenant(ctx, tenantID, nil, func(txCtx context.Context) error {
		row, selErr := db.SelectOne[onboardingRow](txCtx, `
			select tour_key, current_step, completed_at, dismissed_at
			from public.user_onboarding_states
			where user_id = ? and tour_key = ?
		`, userID, tourKey)
		if errors.Is(selErr, sql.ErrNoRows) {
			return nil
		}
		if selErr != nil {
			return selErr
		}
		state = row.toState()
		return nil
	})
	if err != nil {
		return state, err
	}
	return state, nil
}

func UpsertUserOnboardingState(ctx context.Context, userID, tenantID int64, tourKey, action string, step int) (OnboardingState, error) {
	tourKey = strings.TrimSpace(tourKey)
	if !IsValidOnboardingTourKey(tourKey) {
		return OnboardingState{}, fmt.Errorf("tour de onboarding inválido: %s", tourKey)
	}
	if userID <= 0 || tenantID <= 0 {
		return OnboardingState{}, errors.New("usuario o clínica inválidos")
	}

	action = strings.ToLower(strings.TrimSpace(action))
	if step < 0 {
		step = 0
	}
	if step > 20 {
		step = 20
	}

	var out OnboardingState
	err := tenancy.RunInTenant(ctx, tenantID, nil, func(txCtx context.Context) error {
		var query string
		var args []any
		switch action {
		case "progress":
			query = `
				insert into public.user_onboarding_states (tenant_id, user_id, tour_key, current_step, updated_at)
				values (?, ?, ?, ?, now())
				on conflict (user_id, tour_key) do update
				set current_step = excluded.current_step,
					updated_at = now()
				returning tour_key, current_step, completed_at, dismissed_at
			`
			args = []any{tenantID, userID, tourKey, step}
		case "complete":
			query = `
				insert into public.user_onboarding_states (tenant_id, user_id, tour_key, current_step, completed_at, dismissed_at, updated_at)
				values (?, ?, ?, ?, now(), null, now())
				on conflict (user_id, tour_key) do update
				set current_step = excluded.current_step,
					completed_at = now(),
					dismissed_at = null,
					updated_at = now()
				returning tour_key, current_step, completed_at, dismissed_at
			`
			args = []any{tenantID, userID, tourKey, step}
		case "dismiss":
			query = `
				insert into public.user_onboarding_states (tenant_id, user_id, tour_key, current_step, dismissed_at, updated_at)
				values (?, ?, ?, ?, now(), now())
				on conflict (user_id, tour_key) do update
				set current_step = excluded.current_step,
					dismissed_at = now(),
					updated_at = now()
				returning tour_key, current_step, completed_at, dismissed_at
			`
			args = []any{tenantID, userID, tourKey, step}
		case "restart":
			query = `
				insert into public.user_onboarding_states (tenant_id, user_id, tour_key, current_step, completed_at, dismissed_at, updated_at)
				values (?, ?, ?, 0, null, null, now())
				on conflict (user_id, tour_key) do update
				set current_step = 0,
					completed_at = null,
					dismissed_at = null,
					updated_at = now()
				returning tour_key, current_step, completed_at, dismissed_at
			`
			args = []any{tenantID, userID, tourKey}
		default:
			return fmt.Errorf("acción de onboarding inválida: %s", action)
		}

		row, selErr := db.SelectOne[onboardingRow](txCtx, query, args...)
		if selErr != nil {
			return selErr
		}
		out = row.toState()
		return nil
	})
	return out, err
}
