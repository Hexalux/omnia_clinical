package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
)

func TestOutboxStoreAndSyncOnce(t *testing.T) {
	storePath := filepath.Join(t.TempDir(), "outbox.jsonl")
	store, err := NewOutboxStore(storePath)
	if err != nil {
		t.Fatalf("NewOutboxStore: %v", err)
	}
	mut := EdgeMutation{
		ClientMutationID: "550e8400-e29b-41d4-a716-446655440001",
		DeviceID:         "desktop-test",
		EntityType:       "cita_estado",
		Action:           "update",
		Payload:          json.RawMessage(`{"cita_id":10,"estado":"llego"}`),
		CreatedAtClient:  "2027-01-01T15:00:00Z",
	}
	if err := store.Append(mut); err != nil {
		t.Fatalf("Append: %v", err)
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/sync/push" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer test-token" {
			t.Fatalf("missing bearer token")
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"results": []map[string]string{
				{"client_mutation_id": mut.ClientMutationID, "status": "applied"},
			},
		})
	}))
	defer srv.Close()

	synced, remaining, err := syncOnce(srv.Client(), store, srv.URL, "test-token")
	if err != nil {
		t.Fatalf("syncOnce: %v", err)
	}
	if synced != 1 || remaining != 0 {
		t.Fatalf("expected synced=1 remaining=0, got synced=%d remaining=%d", synced, remaining)
	}
}

func TestVersionEndpointAndCloudCheck(t *testing.T) {
	storePath := filepath.Join(t.TempDir(), "outbox.jsonl")
	store, err := NewOutboxStore(storePath)
	if err != nil {
		t.Fatalf("NewOutboxStore: %v", err)
	}
	cloud := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"version": "9.9.9"})
	}))
	defer cloud.Close()

	vs := &versionState{}
	checkCloudVersion(cloud.Client(), cloud.URL, vs)
	latest, avail, _ := vs.snapshot()
	if latest != "9.9.9" || !avail {
		t.Fatalf("expected latest=9.9.9 update_available=true, got latest=%s avail=%v", latest, avail)
	}

	req := httptest.NewRequest(http.MethodGet, "/edge/version", nil)
	rec := httptest.NewRecorder()
	buildHandler(store, cloud.Client(), cloud.URL, "", "test-dev", vs).ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}
