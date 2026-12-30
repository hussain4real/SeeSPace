package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/hash"

	"app/database/factories"
	"app/tests"
)

func TestSecurityPageRequiresPasswordConfirmationAndOmitsPasskeys(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).
		Get("/settings/security").
		AssertRedirect("/confirm-password")

	client.ActingAs(&user).
		PasswordConfirmed().
		Get("/settings/security").
		AssertOK().
		AssertInertia("settings/Security").
		AssertProp("canManageTwoFactor", true).
		AssertProp("twoFactorEnabled", false).
		AssertProp("requiresConfirmation", true).
		AssertProp("setup", nil).
		AssertProp("recoveryCodes", nil).
		AssertProp("passwordRules", "minlength: 8;").
		AssertPropMissing("canManagePasskeys").
		AssertPropMissing("passkeys")
}

func TestTwoFactorLifecycleEnableConfirmRegenerateAndDisable(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	setup := client.ActingAs(&user).
		PasswordConfirmed().
		From("/settings/security").
		Post("/settings/two-factor", nil).
		AssertRedirect("/settings/security")

	client.ActingAs(&user).
		PasswordConfirmed().
		Get("/settings/security").
		AssertOK().
		AssertInertia("settings/Security").
		AssertProp("twoFactorEnabled", false)

	client.ActingAs(&user).
		PasswordConfirmed().
		From("/settings/security").
		Post("/settings/two-factor/confirm", url.Values{
			"code": {setup.TwoFactorCode()},
		}).
		AssertRedirect("/settings/security").
		AssertValid()

	client.Refresh(&user)
	if !auth.HasTwoFactor(&user) {
		t.Fatal("expected two-factor to be enabled after confirmation")
	}
	originalCodes := user.TwoFactorCredentials().RecoveryCodes()
	if len(originalCodes) != 8 {
		t.Fatalf("expected 8 recovery codes, got %d", len(originalCodes))
	}

	client.ActingAs(&user).
		PasswordConfirmed().
		From("/settings/security").
		Post("/settings/two-factor/recovery-codes", nil).
		AssertRedirect("/settings/security")

	client.Refresh(&user)
	newCodes := user.TwoFactorCredentials().RecoveryCodes()
	if len(newCodes) != 8 || newCodes[0] == originalCodes[0] {
		t.Fatal("expected recovery codes to be regenerated")
	}

	client.ActingAs(&user).
		PasswordConfirmed().
		From("/settings/security").
		Delete("/settings/two-factor").
		AssertRedirect("/settings/security")

	client.Refresh(&user)
	if auth.HasTwoFactor(&user) {
		t.Fatal("expected two-factor to be disabled")
	}
}

func TestPasswordCanBeUpdatedAndRejectsWrongCurrentPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).
		From("/settings/security").
		Put("/settings/password", url.Values{
			"current_password":      {"wrong-password"},
			"password":              {"new-password"},
			"password_confirmation": {"new-password"},
		}).
		AssertRedirect("/settings/security").
		AssertInvalid("current_password")

	client.ActingAs(&user).
		From("/settings/security").
		Put("/settings/password", url.Values{
			"current_password":      {"password"},
			"password":              {"new-password"},
			"password_confirmation": {"new-password"},
		}).
		AssertRedirect("/settings/security").
		AssertValid()

	client.Refresh(&user)
	if !hash.Check("new-password", user.Password) {
		t.Fatal("expected password hash to match new password")
	}
}

func TestAppearancePageRendersForVerifiedUsers(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).
		Get("/settings/appearance").
		AssertOK().
		AssertInertia("settings/Appearance")
}
