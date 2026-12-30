package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"

	"app/database/factories"
	"app/tests"
)

func TestForgotPasswordScreenCanBeRendered(t *testing.T) {
	client := tests.New(t)

	client.Get("/forgot-password").
		AssertOK().
		AssertInertia("auth/ForgotPassword")
}

func TestResetPasswordLinkCanBeRequestedAndUsesGenericStatusForUnknownEmail(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)

	client.From("/forgot-password").
		Post("/forgot-password", url.Values{"email": {user.Email}}).
		AssertRedirect("/forgot-password").
		AssertSessionHas("status", "If that email has an account, we've sent it a reset link.")

	emails.AssertQueued(func(_ auth.ResetPasswordEmail, email mail.QueuedEmail) bool {
		return email.HasTo(user.Email)
	})

	client.From("/forgot-password").
		Post("/forgot-password", url.Values{"email": {"missing@example.com"}}).
		AssertRedirect("/forgot-password").
		AssertSessionHas("status", "If that email has an account, we've sent it a reset link.")
}

func TestResetPasswordScreenAndResetFlowWorkWithValidToken(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)

	client.Post("/forgot-password", url.Values{"email": {user.Email}})
	sent := emails.Queued[auth.ResetPasswordEmail]()
	if len(sent) != 1 {
		t.Fatalf("queued %d reset emails, want 1", len(sent))
	}
	link, err := url.Parse(sent[0].Mailable.URL)
	if err != nil {
		t.Fatal(err)
	}
	token := strings.TrimPrefix(link.Path, "/reset-password/")

	client.Get(link.RequestURI()).
		AssertOK().
		AssertInertia("auth/ResetPassword").
		AssertProp("token", token).
		AssertProp("email", user.Email).
		AssertProp("passwordRules", "minlength: 8;")

	client.Post("/reset-password", url.Values{
		"token":                 {token},
		"email":                 {user.Email},
		"password":              {"new-password"},
		"password_confirmation": {"new-password"},
	}).
		AssertValid().
		AssertRedirect("/login").
		AssertSessionHas("status", "Your password has been reset.")

	client.Refresh(&user)
	if !hash.Check("new-password", user.Password) {
		t.Fatal("expected password to be updated")
	}
}

func TestPasswordCannotBeResetWithInvalidToken(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.From("/reset-password/invalid-token").
		Post("/reset-password", url.Values{
			"token":                 {"invalid-token"},
			"email":                 {user.Email},
			"password":              {"newpassword123"},
			"password_confirmation": {"newpassword123"},
		}).
		AssertInvalid("email")
}

func TestConfirmPasswordScreenRequiresAuthenticationAndRendersForUser(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	team, err := user.PersonalTeam(client.Context())
	if err != nil || team == nil {
		t.Fatalf("expected personal team: %v", err)
	}

	client.NewBrowser().Get("/confirm-password").AssertRedirect("/login")

	client.ActingAs(&user).
		Get("/confirm-password").
		AssertOK().
		AssertInertia("auth/ConfirmPassword")

	client.ActingAs(&user).
		From("/confirm-password").
		Post("/confirm-password", url.Values{"password": {"wrong-password"}}).
		AssertInvalid("password")

	client.ActingAs(&user).
		Post("/confirm-password", url.Values{"password": {"password"}}).
		AssertValid().
		AssertRedirect("/teams/" + team.Slug + "/dashboard")
}
