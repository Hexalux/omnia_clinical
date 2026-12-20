package security

import (
	"strings"
	"testing"
)

func TestCSPAllowsMetaPixelOnlyOnPublicPages(t *testing.T) {
	for _, pub := range []string{"/", "/terminos", "/privacidad"} {
		csp := contentSecurityPolicyFor(pub)
		if !strings.Contains(csp, "https://connect.facebook.net") || !strings.Contains(csp, "https://www.facebook.com") {
			t.Fatalf("expected Meta Pixel allowed in CSP for public path %s, got: %s", pub, csp)
		}
	}

	for _, priv := range []string{"/login", "/dashboard", "/expediente", "/expediente/pacientes/1", "/agenda", "/admin"} {
		csp := contentSecurityPolicyFor(priv)
		if strings.Contains(csp, "facebook.net") || strings.Contains(csp, "facebook.com") {
			t.Fatalf("Meta Pixel MUST NOT be allowed in CSP on protected path %s, got: %s", priv, csp)
		}
	}

	waCSP := contentSecurityPolicyFor("/configuracion/whatsapp")
	for _, origin := range []string{"https://connect.facebook.net", "https://www.facebook.com", "https://graph.facebook.com"} {
		if !strings.Contains(waCSP, origin) {
			t.Fatalf("expected %s allowed in CSP on /configuracion/whatsapp, got: %s", origin, waCSP)
		}
	}
}
