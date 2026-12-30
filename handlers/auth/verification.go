package auth

import (
	laravelauth "go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
)

func ShowVerificationNotice(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user.HasVerifiedEmail() {
		return redirectIntendedTeam(r, "")
	}

	return inertia.Render("auth/VerifyEmail", inertia.Props{
		"status": sessionStatus(r),
		"email":  user.Email,
	})
}

func VerifyEmail(r *web.Request) *web.Response {
	if _, err := laravelauth.VerifyEmail[models.User](r); err != nil {
		return web.Fail(err)
	}

	if r.ExpectsJSON() {
		return web.NoContent()
	}

	return redirectIntendedTeam(r, "?verified=1")
}

func ResendVerification(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user.HasVerifiedEmail() {
		return redirectIntendedTeam(r, "")
	}

	if err := laravelauth.SendVerificationLink(r, user); err != nil {
		return web.Fail(err)
	}

	flashStatus(r, "verification-link-sent")

	return web.Back()
}
