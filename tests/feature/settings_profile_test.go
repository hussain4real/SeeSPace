package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestProfilePageDisplaysAndChecksApprovedPublisherStatus(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	unverified := client.Create(factories.User.State(factories.Unverified))
	publisherUser := client.Create(factories.User)
	client.Create(factories.Publisher.For(publisherUser).State(factories.ApprovedPublisher))
	revokedUser := client.Create(factories.User)
	client.Create(factories.Publisher.For(revokedUser).State(factories.ApprovedPublisher).State(factories.RevokedPublisher))

	client.ActingAs(&user).
		Get("/settings").
		AssertRedirect("/settings/profile")

	client.ActingAs(&user).
		Get("/settings/profile").
		AssertOK().
		AssertInertia("settings/Profile").
		AssertProp("mustVerifyEmail", true).
		AssertProp("canManagePublisherName", false)

	client.ActingAs(&unverified).
		Get("/settings/profile").
		AssertOK().
		AssertProp("canManagePublisherName", false)

	client.ActingAs(&publisherUser).
		Get("/settings/profile").
		AssertOK().
		AssertProp("canManagePublisherName", true)

	client.ActingAs(&revokedUser).
		Get("/settings/profile").
		AssertOK().
		AssertProp("canManagePublisherName", false)
}

func TestProfileInformationCanBeUpdatedAndResetsVerificationOnEmailChange(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).
		Patch("/settings/profile", url.Values{
			"name":  {"Updated Name"},
			"email": {"Updated@Example.com"},
		}).
		AssertValid().
		AssertRedirect("/settings/profile")

	client.Refresh(&user)
	if user.Name != "Updated Name" {
		t.Fatalf("expected updated name, got %q", user.Name)
	}
	if user.Email != "updated@example.com" {
		t.Fatalf("expected lowercased email, got %q", user.Email)
	}
	if user.EmailVerifiedAt != nil {
		t.Fatal("expected email_verified_at to be cleared on email change")
	}

	client.ActingAs(&user).
		Post("/logout", nil).
		AssertRedirect("/")

	client.Post("/login", url.Values{
		"email":    {"Updated@Example.com"},
		"password": {"password"},
	}).AssertAuthenticatedAs(&user)
}

func TestProfileEmailMustBeUniqueCaseInsensitivelyAndUnchangedKeepsVerification(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.User, func(u *models.User) { u.Email = "taken@example.com" })
	user := client.Create(factories.User)

	client.ActingAs(&user).
		From("/settings/profile").
		Patch("/settings/profile", url.Values{
			"name":  {"Test User"},
			"email": {"Taken@Example.com"},
		}).
		AssertRedirect("/settings/profile").
		AssertInvalid("email")

	client.ActingAs(&user).
		Patch("/settings/profile", url.Values{
			"name":  {"Same Email Name"},
			"email": {user.Email},
		}).
		AssertValid().
		AssertRedirect("/settings/profile")

	client.Refresh(&user)
	if user.EmailVerifiedAt == nil {
		t.Fatal("expected email_verified_at to remain set when email unchanged")
	}
}

func TestUserCanDeleteTheirAccountAndIgnoresSpoofedUserID(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	other := client.Create(factories.User)

	client.ActingAs(&user).
		DeleteJSON("/settings/profile", map[string]any{
			"password": "wrong-password",
		}).
		AssertUnprocessable().
		AssertInvalid("password")
	client.AssertModelExists(&user)

	client.ActingAs(&user).
		DeleteJSON("/settings/profile", map[string]any{
			"password": "password",
			"user_id":  other.ID,
		}).
		AssertRedirect("/")

	client.AssertModelMissing(&user)
	client.AssertModelExists(&other)
}

func TestGuestAndUnverifiedAccountDeletionAreRejected(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	unverified := client.Create(factories.User.State(factories.Unverified))

	client.Delete("/settings/profile").AssertRedirect("/login")
	client.AssertModelExists(&user)

	client.ActingAs(&unverified).
		DeleteJSON("/settings/profile", map[string]any{"password": "password"}).
		AssertForbidden()
	client.AssertModelExists(&unverified)
}

func TestSoleSharedTeamOwnerCannotDeleteAccountAndSessionRemainsIntact(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	queued := queuetest.New(client)
	user := client.Create(factories.User)
	team := client.Create(factories.Team, func(tm *models.Team) { tm.Name = "Shared team" })
	if err := model.Create(client.Context(), &models.Membership{TeamID: team.ID, UserID: user.ID, Role: models.TeamRoleOwner}); err != nil {
		t.Fatal(err)
	}
	if _, err := user.SwitchTeam(client.Context(), team); err != nil {
		t.Fatal(err)
	}

	client.WithSession(map[string]any{"deletion-marker": "preserved"}).
		Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertAuthenticatedAs(&user)

	res := client.From("/settings/profile").
		DeleteJSON("/settings/profile", map[string]any{"password": "password"})

	res.AssertUnprocessable().
		AssertInvalidMessage("account", `You are the only owner of "Shared team". Transfer ownership or explicitly close this team in Team settings before deleting your account. Ownership transfer is not yet available here.`).
		AssertAuthenticatedAs(&user).
		AssertSessionHas("deletion-marker", "preserved")

	client.AssertModelExists(&user)
	client.AssertDatabaseHas("teams", db.Values{"id": team.ID, "deleted_at": nil})
	emails.AssertNothingSent()
	queued.AssertNothingPushed()
}

func TestPersonalTeamWithOtherMembersBlocksDeletionAndCoOwnerAllowsDeletion(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	member := client.Create(factories.User)
	personal, err := user.PersonalTeam(client.Context())
	if err != nil || personal == nil {
		t.Fatalf("expected personal team: %v", err)
	}
	memberRow := models.Membership{TeamID: personal.ID, UserID: member.ID, Role: models.TeamRoleMember}
	if err := model.Create(client.Context(), &memberRow); err != nil {
		t.Fatal(err)
	}

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).AssertAuthenticatedAs(&user)

	client.DeleteJSON("/settings/profile", map[string]any{"password": "password"}).
		AssertUnprocessable().
		AssertInvalid("account").
		AssertAuthenticatedAs(&user)

	client.AssertModelExists(&user)

	if err := model.Update(client.Context(), &memberRow, db.Values{"role": string(models.TeamRoleOwner)}); err != nil {
		t.Fatal(err)
	}

	client.DeleteJSON("/settings/profile", map[string]any{"password": "password"}).
		AssertRedirect("/").
		AssertGuest()

	client.AssertModelMissing(&user)
	client.AssertDatabaseHas("team_members", db.Values{"team_id": personal.ID, "user_id": member.ID, "role": "owner"})
	client.AssertDatabaseHas("teams", db.Values{"id": personal.ID, "deleted_at": nil})
}

func TestAccountDeletionClosesPublisherAccountAndPreservesAuditTrail(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	publisher := client.Create(factories.Publisher.For(user).State(factories.ApprovedPublisher))
	asset := client.Create(factories.PropertyAsset.For(publisher))
	listing := client.Create(factories.PublishedListing.For(asset))
	requestID, err := models.SubmitPublisherNameRequest(client.Context(), &user, "Pending Public Name")
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).
		DeleteJSON("/settings/profile", map[string]any{"password": "password"}).
		AssertRedirect("/").
		AssertGuest()

	client.AssertModelMissing(&user)
	client.Refresh(&publisher)
	if publisher.RevokedAt == nil {
		t.Fatal("expected publisher to be revoked on account deletion")
	}
	client.Refresh(&listing)
	if listing.WithdrawnAt == nil {
		t.Fatal("expected active listing to be withdrawn on account deletion")
	}
	request, err := model.Find[models.PublisherNameRequest](client.Context(), requestID)
	if err != nil {
		t.Fatal(err)
	}
	if request.Status != "cancelled" {
		t.Fatalf("expected pending name request cancelled, got %q", request.Status)
	}
	client.AssertDatabaseHas("publisher_audit_events", db.Values{
		"publisher_id": publisher.ID,
		"actor_id":     user.ID,
		"event":        "account_closed",
	})
}

func TestDeletingOneOwnerPreventsRemainingOwnerFromDeleting(t *testing.T) {
	client := tests.New(t)
	first := client.Create(factories.User)
	last := client.Create(factories.User)
	team := client.Create(factories.Team)
	if err := model.Create(client.Context(), &models.Membership{TeamID: team.ID, UserID: first.ID, Role: models.TeamRoleOwner}); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &models.Membership{TeamID: team.ID, UserID: last.ID, Role: models.TeamRoleOwner}); err != nil {
		t.Fatal(err)
	}

	firstBrowser := client.NewBrowser()
	firstBrowser.Post("/login", url.Values{"email": {first.Email}, "password": {"password"}}).AssertAuthenticatedAs(&first)
	firstBrowser.DeleteJSON("/settings/profile", map[string]any{"password": "password"}).
		AssertRedirect("/")

	lastBrowser := client.NewBrowser()
	lastBrowser.Post("/login", url.Values{"email": {last.Email}, "password": {"password"}}).AssertAuthenticatedAs(&last)
	lastBrowser.DeleteJSON("/settings/profile", map[string]any{"password": "password"}).
		AssertUnprocessable().
		AssertInvalid("account").
		AssertAuthenticatedAs(&last)
}
