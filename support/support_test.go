package support

import "testing"

func TestValidateDurationNeverIndefinite(t *testing.T) {
	for _, h := range []int{4, 24, 72, 168} {
		if !ValidateDuration(h) {
			t.Fatalf("expected duration %dh to be valid", h)
		}
	}
	for _, bad := range []int{0, -1, 12, 9999} {
		if ValidateDuration(bad) {
			t.Fatalf("expected duration %dh to be rejected", bad)
		}
	}
}

func TestHardDenyListAndReadOnlyEnforcement(t *testing.T) {
	alwaysBlocked := []string{
		"/facturacion",
		"/facturacion/timbrar",
		"/finanzas",
		"/administracion/usuarios",
		"/administracion/soporte",
		"/seguridad/totp/enable",
		"/profile",
		"/password",
		"/expediente/firma-avanzada",
		"/agenda/google/connect",
		"/admin",
		"/expediente/pacientes/10/imprimir",
	}
	for _, path := range alwaysBlocked {
		if blocked, _ := IsBlockedRoute("GET", path, ModeWrite); !blocked {
			t.Fatalf("expected %s to be blocked even in support_write", path)
		}
	}

	// Support exit and NOM-004/024 chart access reason are always allowed
	if blocked, _ := IsBlockedRoute("POST", "/soporte/salir", ModeRead); blocked {
		t.Fatal("/soporte/salir must always be allowed")
	}
	if blocked, _ := IsBlockedRoute("POST", "/soporte/expediente-acceso", ModeRead); blocked {
		t.Fatal("/soporte/expediente-acceso must always be allowed")
	}

	// Read mode blocks mutations on clinical/agenda routes; write mode allows them
	if blocked, _ := IsBlockedRoute("POST", "/agenda", ModeRead); !blocked {
		t.Fatal("POST /agenda must be blocked in support_read")
	}
	if blocked, _ := IsBlockedRoute("POST", "/agenda", ModeWrite); blocked {
		t.Fatal("POST /agenda should be allowed in support_write")
	}
}

func TestMaskingHelpers(t *testing.T) {
	if got := MaskName("Juan Carlos Pérez"); got != "J*** C*** P***" {
		t.Fatalf("unexpected masked name: %q", got)
	}
	phone := "5512345678"
	if got := MaskPhone(&phone); got == nil || *got != "******5678" {
		t.Fatalf("unexpected masked phone: %v", got)
	}
}
