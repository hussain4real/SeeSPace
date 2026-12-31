package feature_test

import (
	"errors"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestPostgresMarketplaceConstraintsAndImmutabilityHooks(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	now := date.Now(ctx)

	listing := client.Create(factories.Listing)
	rev := client.Create(factories.ListingRevision.For(listing))

	// Immutability hooks reject updates and deletes on listing revisions.
	if err := model.Update(ctx, &rev, db.Values{"title": "mutated"}); !errors.Is(err, models.ErrListingRevisionImmutable) {
		t.Fatalf("expected ErrListingRevisionImmutable, got %v", err)
	}
	if err := model.Delete(ctx, &rev); !errors.Is(err, models.ErrListingRevisionDeleteForbidden) {
		t.Fatalf("expected ErrListingRevisionDeleteForbidden, got %v", err)
	}

	// Approved display name immutability hook rejects direct model edits once approved.
	pub := client.Create(factories.Publisher.State(factories.ApprovedPublisher), func(p *models.Publisher) {
		p.ApprovedDisplayName = new("Approved name")
		p.DisplayNameApprovedAt = &now
	})
	if err := model.Update(ctx, &pub, db.Values{"approved_display_name": "Changed"}); !errors.Is(err, models.ErrApprovedDisplayNameImmutable) {
		t.Fatalf("expected ErrApprovedDisplayNameImmutable on name change, got %v", err)
	}
	if err := model.Update(ctx, &pub, db.Values{"display_name_approved_at": nil}); !errors.Is(err, models.ErrApprovedDisplayNameImmutable) {
		t.Fatalf("expected ErrApprovedDisplayNameImmutable on timestamp clear, got %v", err)
	}

	// PostgreSQL CHECK constraints reject negative prices and invalid purpose values.
	if _, err := db.Table("listing_revisions").InsertGetID(ctx, db.Values{
		"listing_id":  listing.ID,
		"title":       "Bad price",
		"description": "Bad",
		"purpose":     "rent",
		"category":    "house",
		"city":        "City",
		"area":        "Area",
		"price_units": int64(-1),
		"currency":    "NGN",
		"created_at":  now,
	}); err == nil {
		t.Fatal("expected PostgreSQL CHECK constraint violation for negative price_units")
	}

	if _, err := db.Table("listing_revisions").InsertGetID(ctx, db.Values{
		"listing_id":  listing.ID,
		"title":       "Bad purpose",
		"description": "Bad",
		"purpose":     "lease",
		"category":    "house",
		"city":        "City",
		"area":        "Area",
		"price_units": int64(100),
		"currency":    "NGN",
		"created_at":  now,
	}); err == nil {
		t.Fatal("expected PostgreSQL CHECK constraint violation for invalid purpose")
	}

	// Duplicate listing public_id violates UNIQUE constraint.
	if _, err := db.Table("listings").InsertGetID(ctx, db.Values{
		"public_id":         listing.PublicID,
		"property_asset_id": listing.PropertyAssetID,
	}); err == nil {
		t.Fatal("expected PostgreSQL UNIQUE violation for duplicate listings.public_id")
	}
}
