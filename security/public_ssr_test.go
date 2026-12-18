package security

import "testing"

func TestIsPublicSSRPath(t *testing.T) {
	cases := map[string]bool{
		"/":                          true,
		"/especialidades":            true,
		"/planes":                    true,
		"/seguridad-nom024":          true,
		"/directorio":                true,
		"/directorio/DR-ABC123":      true,
		"/terminos":                  true,
		"/privacidad":                true,
		"/directorio/":               false,
		"/directorio/DR-ABC/agendar": false,
		"/login":                     false,
		"/dashboard":                 false,
		"/expediente":                false,
		"/verificar-receta/F-1":      false,
		"/planes/extra":              false,
	}

	for path, want := range cases {
		if got := IsPublicSSRPath(path); got != want {
			t.Errorf("IsPublicSSRPath(%q) = %v, want %v", path, got, want)
		}
	}
}
