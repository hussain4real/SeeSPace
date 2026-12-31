package auth

import (
	"context"
	"errors"
	"net/http"
	"unicode"

	laravelauth "go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type RedirectIfAuthenticated struct{}

func (RedirectIfAuthenticated) Handle(r *web.Request, next web.Next) *web.Response {
	if !laravelauth.Check(r) {
		return next(r)
	}

	path, err := teamDashboardPath(r, "")
	if err != nil {
		return web.Fail(err)
	}

	return web.Redirect(path)
}

type TeamInvitationProp struct {
	Code     string `json:"code"`
	TeamName string `json:"teamName"`
}

type LoginForm struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
	Remember bool   `json:"remember"`
}

func (f *LoginForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required),
	)
}

type RegisterForm struct {
	Name     string `json:"name"`
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *RegisterForm) Rules(r *web.Request) (validation.Rules, error) {
	pwRules := append([]validation.Rule{rule.Required}, PasswordRules(r)...)

	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255), model.Unique[models.User]().IgnoreCase()),
		rule.Field(&f.Password, pwRules...),
	), nil
}

type ConfirmPasswordForm struct {
	Password string `json:"password"`
}

func (f *ConfirmPasswordForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Password, rule.Required),
	)
}

func ShowLogin(r *web.Request) *web.Response {
	invitation, err := teamInvitationProp(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("auth/Login", inertia.Props{
		"canResetPassword": true,
		"status":           sessionStatus(r),
		"teamInvitation":   invitation,
	})
}

func Login(r *web.Request) *web.Response {
	form, err := r.Validate[LoginForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := laravelauth.Attempt(r, form.Email, form.Password, form.Remember); err != nil {
		return web.Fail(err)
	}

	if r.ExpectsJSON() {
		return web.JSON(map[string]bool{"two_factor": false})
	}

	return redirectIntendedTeam(r, "")
}

func Logout(r *web.Request) *web.Response {
	if err := laravelauth.Logout(r); err != nil {
		return web.Fail(err)
	}

	inertia.ClearHistory(r)

	return web.Redirect("/")
}

func ShowRegister(r *web.Request) *web.Response {
	invitation, err := teamInvitationProp(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("auth/Register", inertia.Props{
		"teamInvitation": invitation,
		"passwordRules":  models.PasswordRulesString(config.From(r).App.Env == "production"),
	})
}

func Register(r *web.Request) *web.Response {
	form, err := r.Validate[RegisterForm]()
	if err != nil {
		return web.Fail(err)
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	user, err := db.TransactionValue(r, func(ctx context.Context) (models.User, error) {
		created := models.User{
			Name:     form.Name,
			Email:    form.Email,
			Password: hashed,
		}
		if err := model.Create(ctx, &created); err != nil {
			return models.User{}, err
		}
		if _, err := models.CreateTeam(ctx, &created, created.Name+"'s Team", true); err != nil {
			return models.User{}, err
		}

		return created, nil
	})
	if err != nil {
		return web.Fail(err)
	}

	if err := laravelauth.SendVerificationLink(r, &user); err != nil {
		return web.Fail(err)
	}
	if err := event.Dispatch(r, laravelauth.Registered[models.User]{User: user}); err != nil {
		return web.Fail(err)
	}
	if err := laravelauth.Login(r, &user, false); err != nil {
		return web.Fail(err)
	}

	if r.ExpectsJSON() {
		return web.Created(map[string]bool{"two_factor": false})
	}

	return redirectIntendedTeam(r, "")
}

func ShowConfirmPassword(*web.Request) *web.Response {
	return inertia.Render("auth/ConfirmPassword", inertia.Props{})
}

func ConfirmPassword(r *web.Request) *web.Response {
	form, err := r.Validate[ConfirmPasswordForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := laravelauth.ConfirmPassword(r, form.Password); err != nil {
		return web.Fail(err)
	}

	return redirectIntendedTeam(r, "")
}

func PasswordRules(r *web.Request) []validation.Rule {
	if config.From(r).App.Env != "production" {
		return []validation.Rule{rule.Min(8), hash.Password, rule.Confirmed}
	}

	return []validation.Rule{
		rule.Min(12),
		rule.Func(validateProductionPassword),
		hash.Password,
		rule.Confirmed,
	}
}

func validateProductionPassword(_ context.Context, field validation.Field) error {
	value := field.String()
	var hasLower, hasUpper, hasDigit, hasSymbol bool
	for _, ch := range value {
		switch {
		case unicode.IsLower(ch):
			hasLower = true
		case unicode.IsUpper(ch):
			hasUpper = true
		case unicode.IsDigit(ch):
			hasDigit = true
		case unicode.IsPunct(ch) || unicode.IsSymbol(ch):
			hasSymbol = true
		}
	}
	if !hasLower || !hasUpper {
		return field.Fail("The :attribute field must contain at least one uppercase and one lowercase letter.")
	}
	if !hasDigit {
		return field.Fail("The :attribute field must contain at least one number.")
	}
	if !hasSymbol {
		return field.Fail("The :attribute field must contain at least one symbol.")
	}

	return nil
}

func teamInvitationProp(r *web.Request) (*TeamInvitationProp, error) {
	code := r.URL.Query().Get("invitation")
	if code == "" {
		return nil, nil
	}

	type invitationRow struct {
		Code     string `db:"code"`
		TeamName string `db:"team_name"`
	}

	var row invitationRow
	now := date.Now(r)
	err := db.Table("team_invitations").
		Select("team_invitations.code", "teams.name AS team_name").
		Join("teams", "teams.id", "=", "team_invitations.team_id").
		WhereEq("team_invitations.code", code).
		WhereNull("team_invitations.accepted_at").
		WhereNull("teams.deleted_at").
		WhereGroup(func(q *db.Query) *db.Query {
			return q.WhereNull("team_invitations.expires_at").
				OrWhere("team_invitations.expires_at", ">=", now)
		}).
		FirstInto(r, &row)
	if err != nil {
		if _, ok := errors.AsType[*db.NotFoundError](err); ok {
			return nil, nil
		}

		return nil, err
	}

	return &TeamInvitationProp{
		Code:     row.Code,
		TeamName: row.TeamName,
	}, nil
}

func teamDashboardPath(r *web.Request, suffix string) (string, error) {
	user := models.CurrentUser(r)
	if user == nil {
		return "", &web.Error{Status: http.StatusForbidden}
	}

	team, err := user.CurrentOrPersonalTeam(r)
	if err != nil {
		return "", err
	}
	if team == nil {
		return "", &web.Error{Status: http.StatusForbidden}
	}

	return "/teams/" + team.Slug + "/dashboard" + suffix, nil
}

func redirectIntendedTeam(r *web.Request, suffix string) *web.Response {
	path, err := teamDashboardPath(r, suffix)
	if err != nil {
		return web.Fail(err)
	}

	return laravelauth.RedirectIntended(path)
}

func sessionStatus(r *web.Request) any {
	if !r.HasSession() {
		return nil
	}

	return r.Session().Get("status")
}

func flashStatus(r *web.Request, status string) {
	if r.HasSession() {
		r.Session().Flash("status", status)
	}
	inertia.Flash(r, "status", status)
}
