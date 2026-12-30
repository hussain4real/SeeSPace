package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestRegistrationScreenCanBeRendered(t *testing.T) {
	client := tests.New(t)

	client.Get("/register").
		AssertOK().
		AssertInertia("auth/Register").
		AssertProp("teamInvitation", nil).
		AssertProp("passwordRules", "minlength: 8;")
}

func TestRegistrationScreenIncludesTeamInvitationContext(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	team := client.Create(factories.Team, func(tm *models.Team) { tm.Name = "Laravel Team" })
	invitation := client.Create(factories.TeamInvitation.For(team).For(owner, "inviter"))

	client.Get("/register?invitation="+invitation.Code).
		AssertOK().
		AssertInertia("auth/Register").
		AssertProp("teamInvitation.code", invitation.Code).
		AssertProp("teamInvitation.teamName", "Laravel Team")
}

func TestNewUsersCanRegisterWithPersonalTeamAndVerificationMail(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)

	res := client.Post("/register", url.Values{
		"name":                  {"Test User"},
		"email":                 {"Test@Example.com"},
		"password":              {"password"},
		"password_confirmation": {"password"},
	})
	res.AssertAuthenticated()

	user, err := model.Query[models.User]().WhereEq("email", "test@example.com").First(client.Context())
	if err != nil {
		t.Fatalf("expected registered user with lowercased email: %v", err)
	}
	if user.CurrentTeamID == nil {
		t.Fatal("expected current_team_id to be set on registration")
	}

	team, err := user.PersonalTeam(client.Context())
	if err != nil || team == nil {
		t.Fatalf("expected personal team to be created: %v", err)
	}
	if team.Name != "Test User's Team" || !team.IsPersonal {
		t.Fatalf("unexpected personal team: %+v", team)
	}
	if *user.CurrentTeamID != team.ID {
		t.Fatalf("expected current_team_id=%d, got %d", team.ID, *user.CurrentTeamID)
	}
	if role, ok, err := user.TeamRole(client.Context(), *team); err != nil || !ok || role != models.TeamRoleOwner {
		t.Fatalf("expected owner role on personal team, got role=%q ok=%v err=%v", role, ok, err)
	}

	res.AssertRedirect("/teams/" + team.Slug + "/dashboard")

	emails.AssertQueued(func(_ auth.VerificationEmail, email mail.QueuedEmail) bool {
		return email.HasTo("test@example.com")
	})
}

func TestRegistrationReturnsCreatedJSONWhenExpected(t *testing.T) {
	client := tests.New(t)
	_ = mailtest.New(client)

	client.PostJSON("/register", map[string]any{
		"name":                  "JSON User",
		"email":                 "json@example.com",
		"password":              "password",
		"password_confirmation": "password",
	}).
		AssertCreated().
		AssertAuthenticated().
		AssertJSONMatches(func(j *webtest.JSON) {
			j.Equals("two_factor", false)
		})
}

func TestRegistrationRejectsDuplicateEmailCaseInsensitively(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.User, func(u *models.User) {
		u.Email = "taken@example.com"
	})

	client.From("/register").
		Post("/register", url.Values{
			"name":                  {"Another User"},
			"email":                 {"TAKEN@example.com"},
			"password":              {"password"},
			"password_confirmation": {"password"},
		}).
		AssertRedirect("/register").
		AssertInvalid("email").
		AssertGuest()
}

func TestRegistrationEnforcesProductionPasswordRules(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"APP_ENV": "production",
		"APP_URL": "http://example.com",
	}))
	_ = mailtest.New(client)

	client.Get("/register").
		AssertOK().
		AssertInertia("auth/Register").
		AssertProp("passwordRules", "minlength: 12; required: lower; required: upper; required: digit; required: special;")

	client.From("/register").
		Post("/register", url.Values{
			"name":                  {"Prod User"},
			"email":                 {"prod@example.com"},
			"password":              {"password"},
			"password_confirmation": {"password"},
		}).
		AssertInvalid("password").
		AssertGuest()

	strong := "StrongPass!23"
	if len(strong) < 12 || !strings.ContainsRune(strong, '!') {
		t.Fatal("invalid fixture")
	}

	client.Post("/register", url.Values{
		"name":                  {"Prod User"},
		"email":                 {"prod@example.com"},
		"password":              {strong},
		"password_confirmation": {strong},
	}).AssertAuthenticated()
}
