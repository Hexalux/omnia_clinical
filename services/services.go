package services

import (
	"context"
	"os"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"

	"app/certification"
)

type Services struct{}

func New(env *config.Env, app *laravel.App) Services {
	isServe := len(os.Args) <= 1 || os.Args[1] == "serve"
	if isServe && env.String("APP_ENV", "local") != "testing" && env.Bool("DGIS_AUTO_IMPORT", false) {
		if path := env.String("DGIS_CATALOGS_PATH", ""); path != "" {
			appCtx := app.Context(context.Background())
			if _, ok := config.From(appCtx).Database.Connections["legacy_omnia"]; ok {
				appCtx = db.Connection(appCtx, "legacy_omnia")
			}
			certification.EnsureCatalogsLoadedAsync(appCtx, path)
		}
	}

	return Services{}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
