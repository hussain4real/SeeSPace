package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/crypt"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTwoFactorChallengeRedirectsToLoginWithoutPendingChallenge(t *testing.T) {
	client := tests.New(t)

	client.Get("/two-factor-challenge").AssertRedirect("/login")
}

func TestTwoFactorChallengeCanBeRenderedAndCompletedWithTOTP(t *testing.T) {
	client := tests.New(t)
	creds, err := auth.GenerateTwoFactorCredentials(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	user := client.Create(factories.User, func(u *models.User) {
		enc := crypt.NewEncrypted(creds)
		u.TwoFactor = &enc
	})
	team, err := user.PersonalTeam(client.Context())
	if err != nil || team == nil {
		t.Fatalf("expected personal team: %v", err)
	}

	client.Post("/login", url.Values{
		"email":    {user.Email},
		"password": {"password"},
	}).AssertRedirect("/two-factor-challenge").AssertGuest()

	client.Get("/two-factor-challenge").
		AssertOK().
		AssertInertia("auth/TwoFactorChallenge")

	client.Post("/two-factor-challenge", url.Values{
		"code": {creds.CurrentCode(client.Context())},
	}).
		AssertAuthenticatedAs(&user).
		AssertRedirect("/teams/" + team.Slug + "/dashboard")
}

func TestTwoFactorChallengeAcceptsRecoveryCodeOnceAndSupportsJSON(t *testing.T) {
	client := tests.New(t)
	creds, err := auth.GenerateTwoFactorCredentials(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	recovery := creds.RecoveryCodes()[0]
	user := client.Create(factories.User, func(u *models.User) {
		enc := crypt.NewEncrypted(creds)
		u.TwoFactor = &enc
	})

	client.PostJSON("/login", map[string]any{
		"email":    user.Email,
		"password": "password",
	}).AssertOK().AssertGuest()

	client.PostJSON("/two-factor-challenge", map[string]any{
		"code": "000000",
	}).AssertUnprocessable().AssertInvalid("code").AssertGuest()

	client.PostJSON("/two-factor-challenge", map[string]any{
		"recovery_code": "invalid-recovery-code",
	}).AssertUnprocessable().AssertInvalid("recovery_code").AssertGuest()

	client.PostJSON("/two-factor-challenge", map[string]any{
		"recovery_code": recovery,
	}).
		AssertOK().
		AssertAuthenticatedAs(&user).
		AssertJSONMatches(func(j *webtest.JSON) {
			j.Equals("two_factor", false)
		})

	client.Refresh(&user)
	for _, remaining := range user.TwoFactorCredentials().RecoveryCodes() {
		if remaining == recovery {
			t.Fatal("expected used recovery code to be removed")
		}
	}
}
