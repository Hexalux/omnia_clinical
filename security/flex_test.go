package security

import (
	"encoding/json"
	"testing"
)

func TestFlexTypesUnmarshalStringsAndNatives(t *testing.T) {
	type sample struct {
		Port     FlexInt  `json:"port"`
		IsActive FlexBool `json:"is_active"`
	}

	var fromStrings sample
	if err := json.Unmarshal([]byte(`{"port":"587","is_active":"true"}`), &fromStrings); err != nil {
		t.Fatalf("unmarshal strings failed: %v", err)
	}
	if int(fromStrings.Port) != 587 || !bool(fromStrings.IsActive) {
		t.Fatalf("unexpected fromStrings: %+v", fromStrings)
	}

	var fromNatives sample
	if err := json.Unmarshal([]byte(`{"port":465,"is_active":true}`), &fromNatives); err != nil {
		t.Fatalf("unmarshal natives failed: %v", err)
	}
	if int(fromNatives.Port) != 465 || !bool(fromNatives.IsActive) {
		t.Fatalf("unexpected fromNatives: %+v", fromNatives)
	}

	var fromEmpty sample
	if err := json.Unmarshal([]byte(`{"port":"","is_active":""}`), &fromEmpty); err != nil {
		t.Fatalf("unmarshal empty failed: %v", err)
	}
	if int(fromEmpty.Port) != 0 || bool(fromEmpty.IsActive) {
		t.Fatalf("unexpected fromEmpty: %+v", fromEmpty)
	}
}
