package prototype

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

func Show(r *web.Request) *web.Response {
	env := config.From(r).App.Env
	if env != config.Local && env != config.Testing {
		return web.Abort(http.StatusNotFound)
	}

	return inertia.Render("prototype/Studio", inertia.Props{})
}
