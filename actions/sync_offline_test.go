package actions

import (
	"context"
	"encoding/json"
	"testing"
)

func TestValidateSyncMutation(t *testing.T) {
	valid := SyncMutation{
		ClientMutationID: "550e8400-e29b-41d4-a716-446655440000",
		DeviceID:         "android-tablet-01",
		EntityType:       "nota_clinica",
		Action:           "create",
		Payload:          json.RawMessage(`{"texto":"borrador"}`),
	}
	if err := ValidateSyncMutation(valid); err != nil {
		t.Fatalf("expected valid mutation, got error: %v", err)
	}

	cases := []struct {
		name string
		mut  func(*SyncMutation)
	}{
		{"invalid uuid", func(m *SyncMutation) { m.ClientMutationID = "not-a-uuid" }},
		{"empty device", func(m *SyncMutation) { m.DeviceID = "   " }},
		{"disallowed entity", func(m *SyncMutation) { m.EntityType = "users" }},
		{"disallowed action", func(m *SyncMutation) { m.Action = "delete" }},
		{"invalid json", func(m *SyncMutation) { m.Payload = json.RawMessage(`{bad`) }},
	}
	for _, tc := range cases {
		m := valid
		tc.mut(&m)
		if err := ValidateSyncMutation(m); err == nil {
			t.Errorf("%s: expected error, got nil", tc.name)
		}
	}
}

func TestApplySyncBatchLimit(t *testing.T) {
	batch := make([]SyncMutation, MaxSyncBatchSize+1)
	if _, err := ApplySyncBatch(context.Background(), 1, 1, batch); err == nil {
		t.Fatal("expected batch limit error when exceeding MaxSyncBatchSize")
	}
}
