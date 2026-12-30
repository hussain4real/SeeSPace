package routes

import (
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"

	authhandlers "app/handlers/auth"
)

func registerAuthRoutes(route *routing.Router, _ *config.Config) {
	route.Middleware(authhandlers.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", authhandlers.ShowLogin).Name("login")
		route.Post("/login", authhandlers.Login).Name("login.store")

		route.Get("/register", authhandlers.ShowRegister).Name("register")
		route.Post("/register", authhandlers.Register).Name("register.store")

		route.Get("/forgot-password", authhandlers.ShowForgotPassword).Name("password.request")
		route.Post("/forgot-password", authhandlers.SendResetLink).Name("password.email")

		route.Get("/reset-password/{token}", authhandlers.ShowResetPassword).Name("password.reset")
		route.Post("/reset-password", authhandlers.ResetPassword).Name("password.update")

		route.Get("/two-factor-challenge", authhandlers.ShowTwoFactorChallenge).Name("two-factor.challenge")
		route.Post("/two-factor-challenge", authhandlers.TwoFactorChallenge).Name("two-factor.challenge.store")
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/logout", authhandlers.Logout).Name("logout")

		route.Get("/email/verify", authhandlers.ShowVerificationNotice).Name("verification.notice")
		route.Get("/email/verify/{id}/{hash}", authhandlers.VerifyEmail).
			Name("verification.verify").
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("verification-verify"))
		route.Post("/email/verification-notification", authhandlers.ResendVerification).
			Name("verification.send").
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("verification-resend"))

		route.Get("/confirm-password", authhandlers.ShowConfirmPassword).Name("password.confirm")
		route.Post("/confirm-password", authhandlers.ConfirmPassword).
			Name("password.confirm.store").
			Middleware(middleware.ThrottlePerMinute(5))
	})
}
