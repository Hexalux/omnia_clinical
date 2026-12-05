package feature_test

import (
	"context"
	"errors"
	"sync"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/bootstrap"
	"app/tenancy"
)

const (
	rlsOwnerURL = "postgres://omnia:omnia_local_change_me@127.0.0.1:15432/omnia_clinical_test?sslmode=disable"
	rlsAppURL   = "postgres://omnia_app:omnia_app_local_change_me@127.0.0.1:15432/omnia_clinical_test?sslmode=disable"
)

func newRawClient(t *testing.T, dbURL string) *laraveltest.Client {
	t.Helper()

	return laraveltest.New(t, bootstrap.Options(), laraveltest.Env(map[string]string{
		"APP_ENV":              "testing",
		"DATABASE_URL":         dbURL,
		"DB_MAX_CONNECTIONS":   "10",
		"CACHE_STORE":          "memory",
		"SESSION_DRIVER":       "memory",
		"QUEUE_CONNECTION":     "sync",
		"BROADCAST_CONNECTION": "discard",
		"OTEL_SDK_DISABLED":    "true",
	}))
}

func TestPostgresRLSIsolationAndPoolSafety(t *testing.T) {
	owner := newRawClient(t, rlsOwnerURL)
	ownerCtx := owner.Context()

	setupSQL := []string{
		`drop table if exists rls_spike_notes`,
		`create table rls_spike_notes (
			id bigserial primary key,
			tenant_id bigint not null,
			note text not null
		)`,
		`alter table rls_spike_notes enable row level security`,
		`alter table rls_spike_notes force row level security`,
		`create policy rls_spike_notes_tenant_isolation on rls_spike_notes
			using (tenant_id = nullif(current_setting('app.current_tenant_id', true), '')::bigint)
			with check (tenant_id = nullif(current_setting('app.current_tenant_id', true), '')::bigint)`,
		`grant select, insert, update, delete on rls_spike_notes to omnia_app`,
		`grant usage, select on sequence rls_spike_notes_id_seq to omnia_app`,
	}
	for _, stmt := range setupSQL {
		if _, err := db.Exec(ownerCtx, stmt); err != nil {
			t.Fatalf("setup failed on %q: %v", stmt, err)
		}
	}
	t.Cleanup(func() {
		_, _ = db.Exec(ownerCtx, `drop table if exists rls_spike_notes`)
	})

	// Seed rows under their respective tenants as owner.
	if err := tenancy.RunInTenant(ownerCtx, 101, nil, func(ctx context.Context) error {
		if _, err := db.Exec(ctx, `insert into rls_spike_notes (tenant_id, note) values (101, 'Nota clínica T101-A'), (101, 'Nota clínica T101-B')`); err != nil {
			return err
		}
		return nil
	}); err != nil {
		t.Fatalf("seed tenant 101 failed: %v", err)
	}

	if err := tenancy.RunInTenant(ownerCtx, 202, nil, func(ctx context.Context) error {
		if _, err := db.Exec(ctx, `insert into rls_spike_notes (tenant_id, note) values (202, 'Nota clínica T202-A')`); err != nil {
			return err
		}
		return nil
	}); err != nil {
		t.Fatalf("seed tenant 202 failed: %v", err)
	}

	// Run all assertions with the non-superuser, NOBYPASSRLS application role.
	appClient := newRawClient(t, rlsAppURL)
	appCtx := appClient.Context()

	type row struct {
		ID       int64  `db:"id"`
		TenantID int64  `db:"tenant_id"`
		Note     string `db:"note"`
	}

	// 1. Fail-closed without tenant context.
	rows, err := db.Select[row](appCtx, `select id, tenant_id, note from rls_spike_notes`)
	if err != nil {
		t.Fatalf("select without tenant failed: %v", err)
	}
	if len(rows) != 0 {
		t.Fatalf("expected 0 rows without tenant context, got %d", len(rows))
	}

	// 2. Reject invalid tenant IDs explicitly (no silent fallback).
	if err := tenancy.RunInTenant(appCtx, 0, nil, func(ctx context.Context) error { return nil }); !errors.Is(err, tenancy.ErrInvalidTenant) {
		t.Fatalf("expected ErrInvalidTenant, got %v", err)
	}

	// 3. Tenant 101 sees only its 2 rows; Tenant 202 sees only its 1 row.
	var userID int64 = 42
	if err := tenancy.RunInTenant(appCtx, 101, &userID, func(ctx context.Context) error {
		got, err := db.Select[row](ctx, `select id, tenant_id, note from rls_spike_notes order by id`)
		if err != nil {
			return err
		}
		if len(got) != 2 {
			t.Fatalf("tenant 101: expected 2 rows, got %d", len(got))
		}
		for _, r := range got {
			if r.TenantID != 101 {
				t.Fatalf("tenant 101 saw leaked row from tenant %d", r.TenantID)
			}
		}
		return nil
	}); err != nil {
		t.Fatalf("tenant 101 transaction failed: %v", err)
	}

	// 4. Concurrency stress over the shared pool (20 goroutines x 5 iterations = 100 transactions).
	var wg sync.WaitGroup
	errCh := make(chan error, 100)
	for g := range 20 {
		tenantID := int64(101)
		expectedCount := 2
		if g%2 == 1 {
			tenantID = 202
			expectedCount = 1
		}
		wg.Go(func() {
			for range 5 {
				err := tenancy.RunInTenant(appCtx, tenantID, nil, func(ctx context.Context) error {
					got, err := db.Select[row](ctx, `select id, tenant_id, note from rls_spike_notes`)
					if err != nil {
						return err
					}
					if len(got) != expectedCount {
						return errors.New("unexpected row count under concurrent RLS")
					}
					for _, r := range got {
						if r.TenantID != tenantID {
							return errors.New("cross-tenant leak detected under concurrency")
						}
					}
					return nil
				})
				if err != nil {
					errCh <- err
					return
				}
			}
		})
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Fatalf("concurrent RLS failure: %v", err)
	}

	// 5. After all transactions finish, pooled connections must have zero residual tenant context.
	afterRows, err := db.Select[row](appCtx, `select id, tenant_id, note from rls_spike_notes`)
	if err != nil {
		t.Fatalf("post-concurrency select failed: %v", err)
	}
	if len(afterRows) != 0 {
		t.Fatalf("expected 0 rows after transactions closed (pool must not leak SET LOCAL), got %d", len(afterRows))
	}
}
