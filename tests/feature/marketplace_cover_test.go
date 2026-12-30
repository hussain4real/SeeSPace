package feature_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestPublicCoverImageServesOnlyEligibleSniffedCoverAndStopsOnWithdraw(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	client.Freeze()
	now := date.Now(client.Context())
	disk := client.Disk("local")

	pub := client.Create(factories.Publisher.State(factories.ApprovedPublisher))
	pubUser, err := model.Find[models.User](client.Context(), *pub.UserID)
	if err != nil {
		t.Fatal(err)
	}
	asset := client.Create(factories.PropertyAsset.For(pub))
	listing := client.Create(factories.Listing.For(asset))

	coverID := uuid.New()
	privateCoverID := uuid.New()
	pngBytes, err := os.ReadFile(filepath.Join("..", "..", "resources", "js", "assets", "prototype", "family-house.png"))
	if err != nil {
		t.Fatal(err)
	}
	if err := disk.Put(client.Context(), "listing-covers/"+coverID.String(), pngBytes); err != nil {
		t.Fatal(err)
	}
	if err := disk.Put(client.Context(), "listing-covers/"+privateCoverID.String(), pngBytes); err != nil {
		t.Fatal(err)
	}

	approved := client.Create(factories.ListingRevision.For(listing), func(r *models.ListingRevision) {
		r.ApprovedAt = &now
		r.CoverImageID = &coverID
		r.CoverImageAlt = new("A house with a front garden")
	})
	client.Create(factories.ListingRevision.For(listing), func(r *models.ListingRevision) {
		r.ApprovedAt = nil
		r.CoverImageID = &privateCoverID
		r.CoverImageAlt = new("PRIVATE COVER SENTINEL")
	})
	if err := model.Update(client.Context(), &listing, db.Values{"public_revision_id": approved.ID}); err != nil {
		t.Fatal(err)
	}

	coverURL := "/listings/" + listing.PublicID.String() + "/cover/" + coverID.String()
	client.Get("/listings/" + listing.PublicID.String()).
		AssertOK().
		AssertDontSee("PRIVATE COVER SENTINEL").
		AssertSee(coverURL)

	imgRes := client.Get(coverURL).
		AssertOK().
		AssertHeader("Content-Type", "image/png").
		AssertHeader("X-Content-Type-Options", "nosniff").
		AssertHeader("Cache-Control", "no-store, private")
	if len(imgRes.Body) != len(pngBytes) {
		t.Fatalf("expected %d image bytes, got %d", len(pngBytes), len(imgRes.Body))
	}

	client.Get("/listings/" + listing.PublicID.String() + "/cover/" + privateCoverID.String()).AssertNotFound()
	client.Get("/listings/" + uuid.New().String() + "/cover/" + coverID.String()).AssertNotFound()

	client.ActingAs(&pubUser).DeleteJSON("/publisher/listings/" + intToStr(listing.ID) + "/publication").AssertNoContent()
	client.Get(coverURL).AssertNotFound().AssertHeader("Cache-Control", "no-store, private")
	client.Get("/listings/" + listing.PublicID.String()).AssertNotFound()
	disk.AssertExists("listing-covers/" + coverID.String())
}

func TestCoverRejectsObsoleteMissingAndSpoofedNonImageBytes(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	client.Freeze()
	now := date.Now(client.Context())
	disk := client.Disk("local")

	listing := client.Create(factories.Listing)
	oldCover := uuid.New()
	currentCover := uuid.New()
	webpCover := uuid.New()

	// Minimal valid WebP RIFF/WEBP header bytes.
	webpBytes := []byte("RIFF\x18\x00\x00\x00WEBPVP8 \x0c\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00")
	if err := disk.Put(client.Context(), "listing-covers/"+oldCover.String(), webpBytes); err != nil {
		t.Fatal(err)
	}
	client.Create(factories.ListingRevision.For(listing), func(r *models.ListingRevision) {
		r.ApprovedAt = new(now.Add(-24 * time.Hour))
		r.CoverImageID = &oldCover
		r.CoverImageAlt = new("Previous cover")
	})
	rev := client.Create(factories.ListingRevision.For(listing), func(r *models.ListingRevision) {
		r.ApprovedAt = &now
		r.CoverImageID = &currentCover
		r.CoverImageAlt = new("Current cover")
	})
	if err := model.Update(client.Context(), &listing, db.Values{"public_revision_id": rev.ID}); err != nil {
		t.Fatal(err)
	}

	client.Get("/listings/" + listing.PublicID.String() + "/cover/" + oldCover.String()).AssertNotFound()
	client.Get("/listings/" + listing.PublicID.String() + "/cover/" + currentCover.String()).AssertNotFound()

	// Spoofed/non-image content even stored under cover UUID must return 404 without leaking bytes.
	if err := disk.Put(client.Context(), "listing-covers/"+currentCover.String(), []byte("PRIVATE INVALID FILE SENTINEL")); err != nil {
		t.Fatal(err)
	}
	client.Get("/listings/" + listing.PublicID.String() + "/cover/" + currentCover.String()).
		AssertNotFound().
		AssertDontSee("PRIVATE INVALID FILE SENTINEL")

	// Valid WebP magic bytes are served with image/webp + nosniff.
	listingWebP := client.Create(factories.Listing)
	revWebP := client.Create(factories.ListingRevision.For(listingWebP), func(r *models.ListingRevision) {
		r.ApprovedAt = &now
		r.CoverImageID = &webpCover
		r.CoverImageAlt = new("WebP cover")
	})
	if err := model.Update(client.Context(), &listingWebP, db.Values{"public_revision_id": revWebP.ID}); err != nil {
		t.Fatal(err)
	}
	if err := disk.Put(client.Context(), "listing-covers/"+webpCover.String(), webpBytes); err != nil {
		t.Fatal(err)
	}
	client.Get("/listings/"+listingWebP.PublicID.String()+"/cover/"+webpCover.String()).
		AssertOK().
		AssertHeader("Content-Type", "image/webp").
		AssertHeader("X-Content-Type-Options", "nosniff").
		AssertHeader("Cache-Control", "no-store, private")
}
