package version

// Overridden at build time via -ldflags="-X app/version.Version=... -X app/version.Commit=... -X app/version.BuiltAt=..."
var (
	Version = "v1.5.0"
	Commit  = "local"
	BuiltAt = "dev"
)
