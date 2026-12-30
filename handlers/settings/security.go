package settings

import (
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	authhandlers "app/handlers/auth"
	"app/models"
)

type UpdatePasswordForm struct {
	CurrentPassword string `json:"current_password"`
	Password        string `json:"password"`
}

func (f *UpdatePasswordForm) Rules(r *web.Request) (validation.Rules, error) {
	pwRules := append([]validation.Rule{rule.Required}, authhandlers.PasswordRules(r)...)

	return validation.For(f,
		rule.Field(&f.CurrentPassword, rule.Required, auth.CurrentPassword),
		rule.Field(&f.Password, pwRules...),
	), nil
}

func EditSecurity(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	pending, err := auth.PendingTwoFactorSetup(r)
	if err != nil {
		return web.Fail(err)
	}

	var setup any
	if pending != nil {
		svg, err := pending.QRCodeSVG()
		if err != nil {
			return web.Fail(err)
		}

		setup = map[string]string{
			"qrCode": svg,
			"key":    pending.Secret(),
		}
	}

	var recoveryCodes any
	if creds := user.TwoFactorCredentials(); creds != nil {
		recoveryCodes = creds.RecoveryCodes()
	}

	return inertia.Render("settings/Security", inertia.Props{
		"canManageTwoFactor":   true,
		"twoFactorEnabled":     auth.HasTwoFactor(user),
		"requiresConfirmation": true,
		"setup":                setup,
		"recoveryCodes":        recoveryCodes,
		"passwordRules":        models.PasswordRulesString(config.From(r).App.Env == "production"),
	})
}

func UpdatePassword(r *web.Request) *web.Response {
	form, err := r.Validate[UpdatePasswordForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.UpdatePassword(r, form.Password); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{
		"type":    "success",
		"message": "Password updated.",
	})

	return web.Back()
}
