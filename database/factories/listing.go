package factories

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/model"

	"app/models"
)

var Listing = factory.New(func(_ *factory.Faker) models.Listing {
	return models.Listing{}
}).For(PropertyAsset)

var PublishedListing = Listing.AfterCreating(func(ctx context.Context, listing *models.Listing) error {
	asset, err := model.Query[models.PropertyAsset]().WhereEq("id", listing.PropertyAssetID).First(ctx)
	if err != nil {
		return err
	}

	now := date.Now(ctx)
	revision, err := ListingRevision.For(listing).Create(ctx, func(r *models.ListingRevision) {
		r.Category = asset.Category
		if asset.Category == "land" {
			r.Bedrooms = nil
			r.Bathrooms = nil
		}
		r.ApprovedAt = &now
	})
	if err != nil {
		return err
	}

	return model.Update(ctx, listing, db.Values{"public_revision_id": revision.ID})
})
