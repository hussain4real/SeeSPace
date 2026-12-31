package bootstrap

import (
	"net/http"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/inertia"
	"go.laravel.com/middleware"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/jobs"
	"app/listeners"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Replace(middleware.EncryptCookies{
				Except: []string{"appearance", "sidebar_state"},
			})

			m.Web.Append(auth.Session[models.User]{})
			m.Web.Append(noStoreMiddleware{})
			m.Web.Append(inertia.Middleware{
				Share:     share,
				ErrorPage: "Error",
			})
		},
		Errors: web.Errors{
			Render:  renderError,
			Respond: finishError,
		},
		Views: resources.Views,

		Drivers:    []db.Driver{postgres.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),
	}
}

type noStoreMiddleware struct{}

func (noStoreMiddleware) Handle(r *web.Request, next web.Next) *web.Response {
	res := next(r)
	if r.RouteIs("home", "marketplace.*", "publisher.*") {
		res = res.WithHeader("Cache-Control", "no-store, private")
	}

	return res
}

func renderError(r *web.Request, err error) *web.Response {
	status := web.StatusOf(err)
	if status == http.StatusNotFound && r.RouteIs("publisher.*") {
		return web.JSON(map[string]string{"message": "Not found."}).
			WithStatus(http.StatusNotFound).
			WithHeader("Cache-Control", "no-store, private")
	}
	if status >= http.StatusInternalServerError && r.RouteIs("home", "marketplace.*") {
		return web.JSON(map[string]string{"message": "Unable to load listings."}).
			WithStatus(status).
			WithHeader("Cache-Control", "no-store, private")
	}

	return nil
}

func finishError(r *web.Request, res *web.Response, _ error) *web.Response {
	if r.RouteIs("home", "marketplace.*", "publisher.*") {
		return res.WithHeader("Cache-Control", "no-store, private")
	}

	return res
}

func share(r *web.Request) (inertia.Props, error) {
	if r.RouteIs("home", "marketplace.*") {
		return inertia.Props{}, nil
	}

	sidebarOpen := true
	if c, err := r.Cookie("sidebar_state"); err == nil {
		sidebarOpen = c.Value == "true"
	}

	var status any
	if r.HasSession() {
		status = r.Session().Get("status")
	}

	user := models.CurrentUser(r)
	props := inertia.Props{
		"name":        config.From(r).App.Name,
		"sidebarOpen": sidebarOpen,
		"status":      status,
	}
	if user == nil {
		props["auth"] = map[string]any{"user": nil}
		props["currentTeam"] = nil
		props["teams"] = []models.UserTeam{}

		return props, nil
	}

	var currentTeam *models.UserTeam
	team, err := user.CurrentOrPersonalTeam(r)
	if err != nil {
		return nil, err
	}
	if team != nil {
		ut, err := user.ToUserTeam(r, *team)
		if err != nil {
			return nil, err
		}
		currentTeam = &ut
	}

	teams, err := user.ToUserTeams(r, true)
	if err != nil {
		return nil, err
	}

	props["auth"] = map[string]any{"user": user}
	props["currentTeam"] = currentTeam
	props["teams"] = teams

	return props, nil
}
