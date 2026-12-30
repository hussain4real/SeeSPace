package feature_test

import (
	"crypto/sha1"
	"encoding/hex"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/eventtest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"
	"go.laravel.com/urls"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestEmailVerificationScreenCanBeRendered(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.Unverified))

	client.ActingAs(&user).
		Get("/email/verify").
		AssertOK().
		AssertInertia("auth/VerifyEmail").
		AssertProp("email", user.Email)
}

func TestUnverifiedUsersAreRedirectedToVerificationNotice(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.Unverified))

	client.ActingAs(&user).
		Get("/settings/appearance").
		AssertRedirect("/email/verify")
}

func TestVerifiedUsersRedirectFromVerificationNoticeToTeamDashboard(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	team, err := user.PersonalTeam(client.Context())
	if err != nil || team == nil {
		t.Fatalf("expected personal team: %v", err)
	}
	dispatched := eventtest.New(client)

	client.ActingAs(&user).
		Get("/email/verify").
		AssertRedirect("/teams/" + team.Slug + "/dashboard")

	dispatched.AssertNotDispatched(func(_ auth.EmailVerified[models.User]) bool { return true })
}

func TestEmailCanBeVerifiedAndRedirectsWithVerifiedQuery(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	dispatched := eventtest.New(client)
	user := client.Create(factories.User.State(factories.Unverified))
	team, err := user.PersonalTeam(client.Context())
	if err != nil || team == nil {
		t.Fatalf("expected personal team: %v", err)
	}

	client.ActingAs(&user).
		From("/email/verify").
		Post("/email/verification-notification", nil).
		AssertRedirect("/email/verify").
		AssertSessionHas("status", "verification-link-sent")

	sent := emails.Queued[auth.VerificationEmail]()
	if len(sent) != 1 {
		t.Fatalf("queued %d verification emails, want 1", len(sent))
	}
	link, err := url.Parse(sent[0].Mailable.URL)
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).
		Get(link.RequestURI()).
		AssertRedirect("/teams/" + team.Slug + "/dashboard?verified=1")

	client.Refresh(&user)
	if !user.HasVerifiedEmail() {
		t.Fatal("expected user email to be verified")
	}
	dispatched.AssertDispatched(func(e auth.EmailVerified[models.User]) bool {
		return e.User.ID == user.ID
	})
}

func TestEmailVerificationSupportsJSONNoContent(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User.State(factories.Unverified))

	client.ActingAs(&user).Post("/email/verification-notification", nil)
	sent := emails.Queued[auth.VerificationEmail]()
	link, err := url.Parse(sent[0].Mailable.URL)
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).GetJSON(link.RequestURI()).AssertNoContent()
}

func TestEmailIsNotVerifiedWithInvalidHashOrWrongUser(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"APP_URL": "http://example.com"}))
	dispatched := eventtest.New(client)
	user := client.Create(factories.User.State(factories.Unverified))

	wrongHash := sha1Hash("wrong-email@example.com")
	badHashURL, err := urls.TemporarySignedRoute(client.Context(), "verification.verify", time.Hour, "id", user.AuthIdentifier(), "hash", wrongHash)
	if err != nil {
		t.Fatal(err)
	}
	parsedBadHash, _ := url.Parse(badHashURL)
	client.ActingAs(&user).Get(parsedBadHash.RequestURI()).AssertForbidden().AssertError(auth.ErrInvalidVerificationLink)

	badUserURL, err := urls.TemporarySignedRoute(client.Context(), "verification.verify", time.Hour, "id", "9999999", "hash", sha1Hash(user.Email))
	if err != nil {
		t.Fatal(err)
	}
	parsedBadUser, _ := url.Parse(badUserURL)
	client.ActingAs(&user).Get(parsedBadUser.RequestURI()).AssertForbidden().AssertError(auth.ErrInvalidVerificationLink)

	client.Refresh(&user)
	if user.HasVerifiedEmail() {
		t.Fatal("expected user to remain unverified")
	}
	dispatched.AssertNotDispatched(func(_ auth.EmailVerified[models.User]) bool { return true })
}

func TestAlreadyVerifiedUserVisitingLinkDoesNotDispatchEventAgain(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"APP_URL": "http://example.com"}))
	dispatched := eventtest.New(client)
	user := client.Create(factories.User)
	team, err := user.PersonalTeam(client.Context())
	if err != nil || team == nil {
		t.Fatalf("expected personal team: %v", err)
	}

	verifyURL, err := urls.TemporarySignedRoute(client.Context(), "verification.verify", time.Hour, "id", user.AuthIdentifier(), "hash", sha1Hash(user.Email))
	if err != nil {
		t.Fatal(err)
	}
	parsed, _ := url.Parse(verifyURL)

	client.ActingAs(&user).
		Get(parsed.RequestURI()).
		AssertRedirect("/teams/" + team.Slug + "/dashboard?verified=1")

	dispatched.AssertNotDispatched(func(_ auth.EmailVerified[models.User]) bool { return true })
}

func TestVerifiedUserResendingNotificationSendsNothing(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)
	team, err := user.PersonalTeam(client.Context())
	if err != nil || team == nil {
		t.Fatalf("expected personal team: %v", err)
	}

	client.ActingAs(&user).
		Post("/email/verification-notification", nil).
		AssertRedirect("/teams/" + team.Slug + "/dashboard")

	emails.AssertNothingSent()
}

func TestExpiredVerificationLinkIsRejected(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User.State(factories.Unverified))

	client.ActingAs(&user).Post("/email/verification-notification", nil)
	sent := emails.Queued[auth.VerificationEmail]()
	if len(sent) != 1 || !sent[0].Email.HasTo(user.Email) {
		t.Fatalf("expected single verification email to %s", user.Email)
	}
	link, _ := url.Parse(sent[0].Mailable.URL)

	client.Travel(61 * time.Minute)
	client.ActingAs(&user).Get(link.RequestURI()).AssertForbidden()
}

func sha1Hash(s string) string {
	sum := sha1.Sum([]byte(s))

	return hex.EncodeToString(sum[:])
}
