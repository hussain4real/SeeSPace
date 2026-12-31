package auth

import (
	"errors"

	laravelauth "go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type TwoFactorCodeForm struct {
	Code string `json:"code"`
}

func (f *TwoFactorCodeForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Code, rule.Required),
	)
}

type TwoFactorChallengeForm struct {
	Code         string `json:"code"`
	RecoveryCode string `json:"recovery_code"`
}

func (f *TwoFactorChallengeForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Code, rule.When(f.RecoveryCode == "", rule.Required)),
		rule.Field(&f.RecoveryCode, rule.When(f.Code == "", rule.Required)),
	)
}

func ShowTwoFactorChallenge(r *web.Request) *web.Response {
	user, err := laravelauth.ChallengedUser[models.User](r)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		return web.RedirectRoute("login")
	}

	return inertia.Render("auth/TwoFactorChallenge", inertia.Props{})
}

func TwoFactorChallenge(r *web.Request) *web.Response {
	form, err := r.Validate[TwoFactorChallengeForm]()
	if err != nil {
		return web.Fail(err)
	}

	usingRecovery := form.Code == "" && form.RecoveryCode != ""
	submitted := form.Code
	if usingRecovery {
		submitted = form.RecoveryCode
	}

	if err := laravelauth.CompleteTwoFactorChallenge(r, submitted); err != nil {
		if usingRecovery {
			if inputErr, ok := errors.AsType[*web.InputError](err); ok {
				remapped := make(validation.Errors, len(inputErr.Fields))
				for i, field := range inputErr.Fields {
					if field.Field == "code" {
						field.Field = "recovery_code"
					}
					remapped[i] = field
				}
				return web.Fail(&web.InputError{Fields: remapped, Bag: inputErr.Bag})
			}
		}

		return web.Fail(err)
	}

	if r.ExpectsJSON() {
		return web.JSON(map[string]bool{"two_factor": false})
	}

	return redirectIntendedTeam(r, "")
}

func EnableTwoFactor(r *web.Request) *web.Response {
	if err := laravelauth.EnableTwoFactor(r); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func ConfirmTwoFactor(r *web.Request) *web.Response {
	form, err := r.Validate[TwoFactorCodeForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := laravelauth.ConfirmTwoFactor(r, form.Code); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func RegenerateRecoveryCodes(r *web.Request) *web.Response {
	if err := laravelauth.RegenerateRecoveryCodes(r); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func DisableTwoFactor(r *web.Request) *web.Response {
	if err := laravelauth.DisableTwoFactor(r); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
