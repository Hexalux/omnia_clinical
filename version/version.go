package version

// Overridden at build time via -ldflags="-X app/version.Version=... -X app/version.Commit=... -X app/version.BuiltAt=..."
var (
	Version = "v1.0.0-beta.1-dev"
	Commit  = "local"
	BuiltAt = "dev"
)
