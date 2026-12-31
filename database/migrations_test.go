package database_test

import (
	"errors"
	"net/http"
	"testing"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/database/factories"
	"app/database/migrations"
	"app/database/seeders"
	"app/models"
)

func newDBClient(t *testing.T) *laraveltest.Client {
	t.Helper()

	return laraveltest.New(t, laravel.Options{
		Drivers:    []db.Driver{postgres.Driver},
		Migrations: migrations.All,
		Seeders:    seeders.All,
	}, laraveltest.Env(map[string]string{
		"APP_ENV":              "testing",
		"APP_DEBUG":            "true",
		"BCRYPT_ROUNDS":        "4",
		"BROADCAST_CONNECTION": "discard",
		"CACHE_STORE":          "memory",
		"FEATURE_STORE":        "memory",
		"MAIL_MAILER":          "log",
		"OTEL_SDK_DISABLED":    "true",
		"QUEUE_CONNECTION":     "sync",
		"SESSION_DRIVER":       "memory",
	}), laraveltest.RefreshDatabase)
}

func TestUserFactoryAndSeederIdempotency(t *testing.T) {
	client := newDBClient(t)
	ctx := client.Context()

	user := client.Create(factories.UserWithTwoFactor)
	if user.CurrentTeamID == nil {
		t.Fatal("expected User factory to assign current_team_id")
	}
	if !auth.HasTwoFactor(&user) {
		t.Fatal("expected UserWithTwoFactor to configure encrypted 2FA credentials")
	}
	personal, err := user.PersonalTeam(ctx)
	if err != nil || personal == nil || !personal.IsPersonal {
		t.Fatalf("expected personal team for user, got %+v err=%v", personal, err)
	}

	client.Seed("database")
	client.Seed("database")

	count, err := model.Query[models.User]().WhereEq("email", "test@example.com").Count(ctx)
	if err != nil || count != 1 {
		t.Fatalf("expected exactly 1 seeded test user, got %d err=%v", count, err)
	}
}

func TestTeamSlugsAndDeleteTeamClosure(t *testing.T) {
	client := newDBClient(t)
	ctx := client.Context()

	owner := client.Create(factories.User)
	member := client.Create(factories.User)
	alpha, err := models.CreateTeam(ctx, &owner, "Alpha Team", false)
	if err != nil {
		t.Fatalf("CreateTeam alpha: %v", err)
	}
	if alpha.Slug != "alpha-team" {
		t.Fatalf("slug = %q, want alpha-team", alpha.Slug)
	}

	shared, err := models.CreateTeam(ctx, &owner, "Shared Space", false)
	if err != nil {
		t.Fatalf("CreateTeam shared: %v", err)
	}
	if err := model.Create(ctx, &models.Membership{
		TeamID: shared.ID,
		UserID: member.ID,
		Role:   models.TeamRoleMember,
	}); err != nil {
		t.Fatalf("create membership: %v", err)
	}
	if _, err := member.SwitchTeam(ctx, shared); err != nil {
		t.Fatalf("member switch: %v", err)
	}

	// Rename via model.Save regenerates slug and checks soft-deleted collisions.
	shared.Name = "Renamed Space"
	if err := model.Save(ctx, &shared); err != nil {
		t.Fatalf("rename via Save: %v", err)
	}
	if shared.Slug != "renamed-space" {
		t.Fatalf("renamed slug = %q, want renamed-space", shared.Slug)
	}

	// Wrong confirmation name rejects deletion.
	if err := models.DeleteTeam(ctx, &owner, shared, "Wrong Name"); err == nil {
		t.Fatal("expected mismatch error")
	}

	if err := models.DeleteTeam(ctx, &owner, shared, shared.Name); err != nil {
		t.Fatalf("DeleteTeam: %v", err)
	}

	activeCount, err := models.ActiveTeamsQuery().WhereEq("id", shared.ID).Count(ctx)
	if err != nil || activeCount != 0 {
		t.Fatalf("expected soft-deleted team to be excluded from ActiveTeamsQuery, count=%d err=%v", activeCount, err)
	}

	// Creating another team with the same name must skip the soft-deleted slug.
	replacement, err := models.CreateTeam(ctx, &owner, "Renamed Space", false)
	if err != nil {
		t.Fatalf("CreateTeam replacement: %v", err)
	}
	if replacement.Slug != "renamed-space-1" {
		t.Fatalf("replacement slug = %q, want renamed-space-1", replacement.Slug)
	}

	// Member switched back to their personal team; owner switched to alphabetical fallback.
	freshMember, err := model.Query[models.User]().WhereEq("id", member.ID).First(ctx)
	if err != nil {
		t.Fatalf("reload member: %v", err)
	}
	memberPersonal, err := freshMember.PersonalTeam(ctx)
	if err != nil || memberPersonal == nil || freshMember.CurrentTeamID == nil || *freshMember.CurrentTeamID != memberPersonal.ID {
		t.Fatalf("expected member to fall back to personal team, got current=%v personal=%+v err=%v", freshMember.CurrentTeamID, memberPersonal, err)
	}
}

func TestListingRevisionImmutabilityAndPublisherNameLock(t *testing.T) {
	client := newDBClient(t)
	ctx := client.Context()

	listing := client.Create(factories.PublishedListing)
	revision, err := model.Query[models.ListingRevision]().WhereEq("id", *listing.PublicRevisionID).First(ctx)
	if err != nil {
		t.Fatalf("load revision: %v", err)
	}

	if err := model.Update(ctx, &revision, db.Values{"title": "Mutated"}); !errors.Is(err, models.ErrListingRevisionImmutable) {
		t.Fatalf("expected ErrListingRevisionImmutable on Update, got %v", err)
	}
	revision.Title = "Mutated via Save"
	if err := model.Save(ctx, &revision); !errors.Is(err, models.ErrListingRevisionImmutable) {
		t.Fatalf("expected ErrListingRevisionImmutable on Save, got %v", err)
	}
	if err := model.Delete(ctx, &revision); !errors.Is(err, models.ErrListingRevisionDeleteForbidden) {
		t.Fatalf("expected ErrListingRevisionDeleteForbidden on Delete, got %v", err)
	}

	publisher := client.Create(factories.Publisher.State(factories.ApprovedPublisher))
	reviewer := client.Create(factories.User)
	owner, err := model.Query[models.User]().WhereEq("id", *publisher.UserID).First(ctx)
	if err != nil {
		t.Fatalf("load publisher owner: %v", err)
	}

	req1, err := models.SubmitPublisherNameRequest(ctx, &owner, "Old Name")
	if err != nil {
		t.Fatalf("submit req1: %v", err)
	}
	req2, err := models.SubmitPublisherNameRequest(ctx, &owner, "Oakwood Homes")
	if err != nil {
		t.Fatalf("submit req2: %v", err)
	}
	status1, err := db.Table("publisher_name_requests").WhereEq("id", req1).Value[string](ctx, "status")
	if err != nil || status1 != "superseded" {
		t.Fatalf("req1 status = %q err=%v, want superseded", status1, err)
	}

	// Self-review and ungranted review fail with 404.
	if _, err := models.ReviewPublisherNameRequest(ctx, &owner, publisher.ID, req2, "approve"); web.StatusOf(err) != http.StatusNotFound {
		t.Fatalf("expected 404 for self-review, got %v (status %d)", err, web.StatusOf(err))
	}
	if _, err := models.ReviewPublisherNameRequest(ctx, &reviewer, publisher.ID, req2, "approve"); web.StatusOf(err) != http.StatusNotFound {
		t.Fatalf("expected 404 for ungranted reviewer, got %v (status %d)", err, web.StatusOf(err))
	}

	if err := db.Table("publisher_name_reviewers").Insert(ctx, db.Values{
		"publisher_id": publisher.ID,
		"user_id":      reviewer.ID,
	}); err != nil {
		t.Fatalf("grant reviewer: %v", err)
	}

	reviewed, err := models.ReviewPublisherNameRequest(ctx, &reviewer, publisher.ID, req2, "approve")
	if err != nil || !reviewed {
		t.Fatalf("approve req2: reviewed=%v err=%v", reviewed, err)
	}
	stale, err := models.ReviewPublisherNameRequest(ctx, &reviewer, publisher.ID, req2, "reject")
	if err != nil || stale {
		t.Fatalf("stale review: reviewed=%v err=%v, want false, nil", stale, err)
	}

	// Lock prevents model.Update and model.Save from mutating approved display name.
	publisher, err = model.Query[models.Publisher]().WhereEq("id", publisher.ID).First(ctx)
	if err != nil {
		t.Fatalf("reload publisher: %v", err)
	}
	if err := model.Update(ctx, &publisher, db.Values{"approved_display_name": "Tampered"}); !errors.Is(err, models.ErrApprovedDisplayNameImmutable) {
		t.Fatalf("expected lock error on Update, got %v", err)
	}
	tampered := "Tampered Save"
	publisher.ApprovedDisplayName = &tampered
	if err := model.Save(ctx, &publisher); !errors.Is(err, models.ErrApprovedDisplayNameImmutable) {
		t.Fatalf("expected lock error on Save, got %v", err)
	}

	// Reload and confirm unrelated updates remain allowed.
	publisher, err = model.Query[models.Publisher]().WhereEq("id", publisher.ID).First(ctx)
	if err != nil {
		t.Fatalf("reload publisher again: %v", err)
	}
	now := time.Now().UTC()
	if err := model.Update(ctx, &publisher, db.Values{"revoked_at": now}); err != nil {
		t.Fatalf("expected unrelated revoked_at update to succeed, got %v", err)
	}
}

func TestDeleteAccountAndPublisherClosure(t *testing.T) {
	client := newDBClient(t)
	ctx := client.Context()

	user := client.Create(factories.User)
	shared, err := models.CreateTeam(ctx, &user, "Solo Shared", false)
	if err != nil {
		t.Fatalf("create shared: %v", err)
	}
	if err := models.DeleteAccount(ctx, &user); err == nil {
		t.Fatal("expected DeleteAccount to reject sole owner of shared team")
	}
	if err := models.DeleteTeam(ctx, &user, shared, shared.Name); err != nil {
		t.Fatalf("delete shared: %v", err)
	}

	publisher := client.Create(factories.Publisher.For(&user).State(factories.ApprovedPublisher))
	asset := client.Create(factories.PropertyAsset.For(&publisher))
	listing := client.Create(factories.PublishedListing.For(&asset))
	if _, err := models.SubmitPublisherNameRequest(ctx, &user, "Closing Name"); err != nil {
		t.Fatalf("submit name request: %v", err)
	}

	if err := models.DeleteAccount(ctx, &user); err != nil {
		t.Fatalf("DeleteAccount failed: %v", err)
	}

	client.AssertDatabaseMissing("users", db.Values{"id": user.ID})

	freshListing, err := model.Query[models.Listing]().WhereEq("id", listing.ID).First(ctx)
	if err != nil || freshListing.WithdrawnAt == nil {
		t.Fatalf("expected listing withdrawn on closure, got %+v err=%v", freshListing, err)
	}
	freshPub, err := model.Query[models.Publisher]().WhereEq("id", publisher.ID).First(ctx)
	if err != nil || freshPub.RevokedAt == nil || freshPub.UserID != nil {
		t.Fatalf("expected publisher revoked with nil user_id, got %+v err=%v", freshPub, err)
	}
	client.AssertDatabaseHas("publisher_audit_events", db.Values{
		"publisher_id": publisher.ID,
		"actor_id":     user.ID,
		"event":        "account_closed",
	})
	client.AssertDatabaseHas("publisher_name_requests", db.Values{
		"publisher_id": publisher.ID,
		"status":       "cancelled",
	})
}

func TestPubliclyVisibleListingsAndPolicies(t *testing.T) {
	client := newDBClient(t)
	ctx := client.Context()

	owner := client.Create(factories.User)
	agent := client.Create(factories.User)
	stranger := client.Create(factories.User)
	ownerPub := client.Create(factories.Publisher.For(&owner).State(factories.ApprovedPublisher))
	agentPub := client.Create(factories.Publisher.For(&agent).State(factories.ApprovedPublisher))
	asset := client.Create(factories.PropertyAsset.For(&ownerPub))
	listing := client.Create(factories.PublishedListing.For(&asset))
	now := time.Now().UTC()

	var rows []models.PublicListingRow
	if err := models.PubliclyVisibleListingsQuery(now).GetInto(ctx, &rows); err != nil {
		t.Fatalf("PubliclyVisibleListingsQuery: %v", err)
	}
	if len(rows) != 1 || rows[0].PublicID != listing.PublicID || rows[0].PublisherDisplayName != nil {
		t.Fatalf("unexpected public rows: %+v", rows)
	}

	// Cross-listing revision swap must never be publicly visible.
	otherAsset := client.Create(factories.PropertyAsset.For(&ownerPub))
	otherListing := client.Create(factories.PublishedListing.For(&otherAsset))
	if _, err := db.Table("listings").WhereEq("id", listing.ID).Update(ctx, db.Values{
		"public_revision_id": *otherListing.PublicRevisionID,
	}); err != nil {
		t.Fatalf("swap revision pointer: %v", err)
	}
	rows = nil
	if err := models.PubliclyVisibleListingsQuery(now).WhereEq("listings.id", listing.ID).GetInto(ctx, &rows); err != nil {
		t.Fatalf("query swapped listing: %v", err)
	}
	if len(rows) != 0 {
		t.Fatalf("expected swapped revision to be hidden, got %+v", rows)
	}

	// Policy checks: owner allowed, stranger 404, agent requires matching mandate capability.
	if err := models.CanCreatePropertyAsset()(ctx, &stranger); web.StatusOf(err) != http.StatusForbidden {
		t.Fatalf("expected 403 for unapproved creator, got %v (%d)", err, web.StatusOf(err))
	}
	if err := models.CanUpdatePropertyAsset(&asset)(ctx, &stranger); web.StatusOf(err) != http.StatusNotFound {
		t.Fatalf("expected 404 for stranger update, got %v (%d)", err, web.StatusOf(err))
	}
	if err := models.CanUpdateListing(&otherListing)(ctx, &owner); err != nil {
		t.Fatalf("expected owner to update listing, got %v", err)
	}

	client.Create(factories.AgentMandate.For(&asset).For(&agentPub))
	if err := models.CanUpdateListing(&otherListing)(ctx, &agent); web.StatusOf(err) != http.StatusNotFound {
		t.Fatalf("expected agent without mandate on otherAsset to get 404, got %v", err)
	}
	if err := models.CanUpdatePropertyAsset(&asset)(ctx, &agent); err != nil {
		t.Fatalf("expected mandated agent to edit asset, got %v", err)
	}
	if err := models.CanWithdrawPropertyAsset(&asset)(ctx, &agent); web.StatusOf(err) != http.StatusNotFound {
		t.Fatalf("expected mandated agent without can_withdraw to get 404, got %v", err)
	}
}
