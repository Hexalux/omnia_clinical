package legal

import (
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	applegal "app/legal"
)

func Terms(r *web.Request) *web.Response {
	head.Merge(r, head.Head{Title: "Términos y Condiciones — Omnia Clinical", TitleTemplate: "%s"})
	return inertia.Render("Legal/Terms", inertia.Props{
		"legal": applegal.LoadConfig(),
	})
}

func Privacy(r *web.Request) *web.Response {
	head.Merge(r, head.Head{Title: "Aviso de Privacidad Integral — Omnia Clinical", TitleTemplate: "%s"})
	return inertia.Render("Legal/Privacy", inertia.Props{
		"legal": applegal.LoadConfig(),
	})
}
