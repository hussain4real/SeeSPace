package auth

import (
	laravelauth "go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type ForgotPasswordForm struct {
	Email string `json:"email" transform:"lowercase"`
}

func (f *ForgotPasswordForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
	)
}

type ResetPasswordForm struct {
	Token    string `json:"token"`
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *ResetPasswordForm) Rules(r *web.Request) (validation.Rules, error) {
	pwRules := append([]validation.Rule{rule.Required}, PasswordRules(r)...)

	return validation.For(f,
		rule.Field(&f.Token, rule.Required),
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, pwRules...),
	), nil
}

func ShowForgotPassword(r *web.Request) *web.Response {
	return inertia.Render("auth/ForgotPassword", inertia.Props{
		"status": sessionStatus(r),
	})
}

func SendResetLink(r *web.Request) *web.Response {
	form, err := r.Validate[ForgotPasswordForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := laravelauth.SendResetLink[models.User](r, form.Email); err != nil {
		return web.Fail(err)
	}

	flashStatus(r, "If that email has an account, we've sent it a reset link.")

	return web.Back()
}

func ShowResetPassword(r *web.Request) *web.Response {
	return inertia.Render("auth/ResetPassword", inertia.Props{
		"token":         r.PathValue("token"),
		"email":         r.URL.Query().Get("email"),
		"passwordRules": models.PasswordRulesString(config.From(r).App.Env == "production"),
	})
}

func ResetPassword(r *web.Request) *web.Response {
	form, err := r.Validate[ResetPasswordForm]()
	if err != nil {
		return web.Fail(err)
	}

	if _, err := laravelauth.ResetPassword[models.User](r, form.Email, form.Token, form.Password); err != nil {
		return web.Fail(err)
	}

	flashStatus(r, "Your password has been reset.")

	return web.RedirectRoute("login")
}
