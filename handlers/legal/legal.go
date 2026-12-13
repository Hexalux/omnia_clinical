package legal

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	applegal "app/legal"
)

func Terms(*web.Request) *web.Response {
	return inertia.Render("Legal/Terms", inertia.Props{
		"legal": applegal.LoadConfig(),
	})
}

func Privacy(*web.Request) *web.Response {
	return inertia.Render("Legal/Privacy", inertia.Props{
		"legal": applegal.LoadConfig(),
	})
}
