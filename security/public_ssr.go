package security

import (
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

// publicSSRPaths are the public marketing and legal pages that are rendered on
// the server (Inertia SSR) so that search engines and AI assistants can read
// them without running JavaScript.
var publicSSRPaths = map[string]bool{
	"/":                 true,
	"/especialidades":   true,
	"/planes":           true,
	"/seguridad-nom024": true,
	"/directorio":       true,
	"/terminos":         true,
	"/privacidad":       true,
}

const publicDirectoryPrefix = "/directorio/"

// IsPublicSSRPath reports whether path is a public page rendered on the server.
// It includes each doctor's directory profile (/directorio/{code}).
func IsPublicSSRPath(path string) bool {
	if publicSSRPaths[path] {
		return true
	}
	code, found := strings.CutPrefix(path, publicDirectoryPrefix)

	return found && code != "" && !strings.Contains(code, "/")
}

// PublicSSROnly keeps Inertia server-side rendering to the public pages.
// Authenticated and clinical pages render in the browser only, so their data
// never goes through the Node SSR process. It must run after
// inertia.Middleware.
type PublicSSROnly struct{}

func (PublicSSROnly) Handle(r *web.Request, next web.Next) *web.Response {
	if !IsPublicSSRPath(r.URL.Path) {
		inertia.WithoutSSR(r)
	}

	return next(r)
}
