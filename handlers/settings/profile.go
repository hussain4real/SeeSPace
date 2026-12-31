package settings

import (
	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type UpdateProfileForm struct {
	Name  string `json:"name"`
	Email string `json:"email" transform:"lowercase"`
}

func (f *UpdateProfileForm) Rules(r *web.Request) (validation.Rules, error) {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email,
			rule.Required,
			rule.Email,
			rule.Max(255),
			model.Unique[models.User]().Ignore(r.User[models.User]()).IgnoreCase(),
		),
	), nil
}

type DeleteProfileForm struct {
	Password string `json:"password"`
}

func (f *DeleteProfileForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Password, rule.Required, auth.CurrentPassword),
	)
}

func EditProfile(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	canManagePublisherName := false
	if user.HasVerifiedEmail() {
		exists, err := models.ApprovedPublishersQuery(date.Now(r)).
			WhereEq("publishers.user_id", user.ID).
			Exists(r)
		if err != nil {
			return web.Fail(err)
		}
		canManagePublisherName = exists
	}

	var status any
	if r.HasSession() {
		status = r.Session().Get("status")
	}

	return inertia.Render("settings/Profile", inertia.Props{
		"mustVerifyEmail":        true,
		"status":                 status,
		"canManagePublisherName": canManagePublisherName,
	})
}

func UpdateProfile(r *web.Request) *web.Response {
	form, err := r.Validate[UpdateProfileForm]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	values := db.Values{
		"name":  form.Name,
		"email": form.Email,
	}
	if form.Email != user.Email {
		values["email_verified_at"] = nil
	}

	if err := model.Update(r, user, values); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{
		"type":    "success",
		"message": "Profile updated.",
	})

	return web.RedirectRoute("profile.edit")
}

func DestroyProfile(r *web.Request) *web.Response {
	if _, err := r.Validate[DeleteProfileForm](); err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	if err := models.DeleteAccount(r, user); err != nil {
		return web.Fail(err)
	}

	if err := auth.LogoutCurrentDevice(r); err != nil {
		return web.Fail(err)
	}

	inertia.ClearHistory(r)

	return web.Redirect("/")
}
