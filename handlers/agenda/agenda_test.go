package agenda

import (
	"testing"
	"time"
)

func TestParseFlexibleDateTimeRespectsClinicTimezone(t *testing.T) {
	mex := resolveClinicLocation(strPtr("America/Mexico_City"))
	parsed, err := parseFlexibleDateTime("2026-12-29T19:00", mex)
	if err != nil {
		t.Fatalf("parseFlexibleDateTime failed: %v", err)
	}
	if got := parsed.UTC().Format(time.RFC3339); got != "2026-12-30T01:00:00Z" {
		t.Fatalf("expected 19:00 America/Mexico_City to equal 2026-12-30T01:00:00Z, got %s", got)
	}
	if got := parsed.In(mex).Format("15:04"); got != "19:00" {
		t.Fatalf("expected local time 19:00, got %s", got)
	}

	cancun := resolveClinicLocation(strPtr("America/Cancun"))
	parsedCancun, err := parseFlexibleDateTime("2026-12-29T19:00", cancun)
	if err != nil {
		t.Fatalf("parseFlexibleDateTime Cancun failed: %v", err)
	}
	if got := parsedCancun.UTC().Format(time.RFC3339); got != "2026-12-30T00:00:00Z" {
		t.Fatalf("expected 19:00 America/Cancun to equal 2026-12-30T00:00:00Z, got %s", got)
	}

	explicit, err := parseFlexibleDateTime("2026-12-29T19:00:00-06:00", time.UTC)
	if err != nil {
		t.Fatalf("parseFlexibleDateTime RFC3339 failed: %v", err)
	}
	if got := explicit.UTC().Format(time.RFC3339); got != "2026-12-30T01:00:00Z" {
		t.Fatalf("expected explicit RFC3339 offset to be preserved, got %s", got)
	}
}

func TestResolveClinicLocationDefaultsToMexicoCity(t *testing.T) {
	t.Setenv("APP_TIMEZONE", "")
	t.Setenv("TZ", "")
	loc := resolveClinicLocation(nil)
	_, offset := time.Date(2026, 12, 29, 19, 0, 0, 0, loc).Zone()
	if offset != -6*3600 {
		t.Fatalf("expected default offset -21600 (UTC-6), got %d (%s)", offset, loc.String())
	}
}

func TestFormatPatientFullName(t *testing.T) {
	if got := formatPatientFullName("  María ", strPtr(" López Pérez ")); got != "María López Pérez" {
		t.Fatalf("unexpected full name: %q", got)
	}
	if got := formatPatientFullName("Juan", nil); got != "Juan" {
		t.Fatalf("unexpected single name: %q", got)
	}
}

func TestNormalizeSexo(t *testing.T) {
	if got := normalizeSexo(strPtr("f")); got != "F" {
		t.Fatalf("expected F, got %q", got)
	}
	if got := normalizeSexo(strPtr("M")); got != "M" {
		t.Fatalf("expected M, got %q", got)
	}
	if got := normalizeSexo(strPtr("otro")); got != "I" {
		t.Fatalf("expected fallback I, got %q", got)
	}
	if got := normalizeSexo(nil); got != "I" {
		t.Fatalf("expected nil fallback I, got %q", got)
	}
}

func strPtr(s string) *string { return &s }
