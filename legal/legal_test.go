package legal

import "testing"

func TestLoadConfigDefaultsAndOverrides(t *testing.T) {
	cfg := LoadConfig()
	if cfg.EntityName != "MANUEL ANTONIO TUT SOLORZANO" {
		t.Fatalf("unexpected default entity: %q", cfg.EntityName)
	}
	if cfg.RFC != "TUSM8312184H8" {
		t.Fatalf("unexpected default RFC: %q", cfg.RFC)
	}
	if cfg.Address != "C140 #1394" {
		t.Fatalf("unexpected default address: %q", cfg.Address)
	}
	if cfg.PrivacyEmail != "privacidad@hexalux.mx" {
		t.Fatalf("unexpected default privacy email: %q", cfg.PrivacyEmail)
	}
	if cfg.DeploymentMode != "saas" || IsOnPremise() {
		t.Fatalf("expected default saas mode, got %q", cfg.DeploymentMode)
	}

	t.Setenv("DEPLOYMENT_MODE", "on_premise")
	if !IsOnPremise() {
		t.Fatal("expected IsOnPremise() == true when DEPLOYMENT_MODE=on_premise")
	}
}
