package feature_test

import (
	"testing"

	"app/tests"
)

func TestPublicMultiPageWebsiteRoutesReturnOK(t *testing.T) {
	client := tests.New(t)

	for _, path := range []string{
		"/",
		"/especialidades",
		"/planes",
		"/seguridad-nom024",
		"/directorio",
		"/terminos",
		"/privacidad",
	} {
		client.Get(path).AssertOK()
	}
}
