package routes

import (
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	authhandlers "app/handlers/auth"
	"app/handlers/dashboard"
	"app/handlers/settings"
)

func registerSettingsRoutes(route *routing.Router, _ *config.Config) {
	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/settings", func(*web.Request) *web.Response {
			return web.Redirect("/settings/profile")
		})
		route.Get("/settings/profile", settings.EditProfile).Name("profile.edit")
		route.Patch("/settings/profile", settings.UpdateProfile).Name("profile.update")
	})

	route.Middleware(auth.Authenticate{}, auth.RequireVerifiedEmail{}).Group(func(route *routing.Router) {
		route.Delete("/settings/profile", settings.DestroyProfile).Name("profile.destroy")

		route.Put("/settings/password", settings.UpdatePassword).
			Name("user-password.update").
			Middleware(middleware.ThrottlePerMinute(6))

		route.Inertia("/settings/appearance", "settings/Appearance").Name("appearance.edit")

		route.Get("/teams/{current_team}/dashboard", dashboard.Show).Name("dashboard")

		route.Middleware(auth.RequirePassword{}).Group(func(route *routing.Router) {
			route.Get("/settings/security", settings.EditSecurity).Name("security.edit")

			route.Post("/settings/two-factor", authhandlers.EnableTwoFactor).Name("two-factor.enable")
			route.Post("/settings/two-factor/confirm", authhandlers.ConfirmTwoFactor).Name("two-factor.confirm")
			route.Post("/settings/two-factor/recovery-codes", authhandlers.RegenerateRecoveryCodes).Name("two-factor.recovery-codes")
			route.Delete("/settings/two-factor", authhandlers.DisableTwoFactor).Name("two-factor.disable")
		})
	})
}
