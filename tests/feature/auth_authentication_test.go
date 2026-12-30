package feature_test

import (
	"net/url"
	"testing"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestLoginScreenCanBeRendered(t *testing.T) {
	client := tests.New(t)

	client.Get("/login").
		AssertOK().
		AssertInertia("auth/Login").
		AssertProp("canResetPassword", true).
		AssertProp("teamInvitation", nil)
}

func TestLoginScreenIncludesPendingTeamInvitationContext(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	team := client.Create(factories.Team, func(tm *models.Team) { tm.Name = "Laravel Team" })
	if err := model.Create(client.Context(), &models.Membership{TeamID: team.ID, UserID: owner.ID, Role: models.TeamRoleOwner}); err != nil {
		t.Fatal(err)
	}
	invitation := client.Create(factories.TeamInvitation.For(team).For(owner, "inviter"))

	client.Get("/login?invitation="+invitation.Code).
		AssertOK().
		AssertInertia("auth/Login").
		AssertProp("teamInvitation.code", invitation.Code).
		AssertProp("teamInvitation.teamName", "Laravel Team")
}

func TestLoginScreenIgnoresAcceptedExpiredAndDeletedTeamInvitations(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	activeTeam := client.Create(factories.Team)
	deletedTeam := client.Create(factories.Team.State(factories.Trashed))

	accepted := client.Create(factories.TeamInvitation.For(activeTeam).For(owner, "inviter").State(factories.AcceptedInvitation))
	expired := client.Create(factories.TeamInvitation.For(activeTeam).For(owner, "inviter").State(factories.ExpiredInvitation))
	deleted := client.Create(factories.TeamInvitation.For(deletedTeam).For(owner, "inviter"))

	for _, code := range []string{accepted.Code, expired.Code, deleted.Code, "missing-code"} {
		client.Get("/login?invitation="+code).
			AssertOK().
			AssertInertia("auth/Login").
			AssertProp("teamInvitation", nil)
	}
}

func TestUsersCanAuthenticateUsingTheLoginScreen(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(u *models.User) {
		u.Email = "member@example.com"
	})
	team, err := user.PersonalTeam(client.Context())
	if err != nil || team == nil {
		t.Fatalf("expected personal team for user: %v", err)
	}

	res := client.Post("/login", url.Values{
		"email":    {"Member@Example.com"},
		"password": {"password"},
	})
	res.AssertAuthenticatedAs(&user).
		AssertRedirect("/teams/" + team.Slug + "/dashboard")
}

func TestUsersCanAuthenticateWithJSON(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.PostJSON("/login", map[string]any{
		"email":    user.Email,
		"password": "password",
	}).
		AssertOK().
		AssertAuthenticatedAs(&user).
		AssertJSONMatches(func(j *webtest.JSON) {
			j.Equals("two_factor", false)
		})
}

func TestUsersWithTwoFactorAreRedirectedToChallenge(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.UserWithTwoFactor)

	client.Post("/login", url.Values{
		"email":    {user.Email},
		"password": {"password"},
	}).
		AssertRedirect("/two-factor-challenge").
		AssertGuest()
}

func TestUsersWithTwoFactorReceiveJSONChallengeFlag(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.UserWithTwoFactor)

	client.PostJSON("/login", map[string]any{
		"email":    user.Email,
		"password": "password",
	}).
		AssertOK().
		AssertGuest().
		AssertJSONMatches(func(j *webtest.JSON) {
			j.Equals("two_factor", true)
		})
}

func TestUsersCannotAuthenticateWithInvalidPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.From("/login").
		Post("/login", url.Values{
			"email":    {user.Email},
			"password": {"wrong-password"},
		}).
		AssertRedirect("/login").
		AssertInvalid("email").
		AssertGuest()
}

func TestUsersAreRateLimitedOnLogin(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	for range 5 {
		client.PostJSON("/login", map[string]any{
			"email":    user.Email,
			"password": "wrong-password",
		}).AssertUnprocessable()
	}

	client.PostJSON("/login", map[string]any{
		"email":    user.Email,
		"password": "wrong-password",
	}).AssertTooManyRequests()
}

func TestUsersCanLogout(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).
		Post("/logout", nil).
		AssertGuest().
		AssertRedirect("/")
}

func TestAuthenticatedUsersVisitingGuestPagesRedirectToCurrentTeamDashboard(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	team, err := user.PersonalTeam(client.Context())
	if err != nil || team == nil {
		t.Fatalf("expected personal team for user: %v", err)
	}

	client.ActingAs(&user).
		Get("/login").
		AssertRedirect("/teams/" + team.Slug + "/dashboard")

	client.ActingAs(&user).
		Get("/register").
		AssertRedirect("/teams/" + team.Slug + "/dashboard")
}

func TestLoginWithExpiredTwoFactorChallengeRedirectsToLoginWithStatus(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.UserWithTwoFactor)

	client.Post("/login", url.Values{
		"email":    {user.Email},
		"password": {"password"},
	}).AssertRedirect("/two-factor-challenge")

	client.Travel(11 * time.Minute)

	client.Get("/two-factor-challenge").
		AssertRedirect("/login").
		AssertSessionHas("status", "Your login has expired. Please log in again.")

	// Ensure credentials helper stays linked cleanly...
	reloaded, err := model.Find[models.User](client.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !auth.HasTwoFactor(&reloaded) {
		t.Fatal("expected user to still have two-factor enabled")
	}
	if reloaded.UpdatedAt.After(date.Now(client.Context())) {
		t.Fatal("unexpected future updated_at")
	}
}
