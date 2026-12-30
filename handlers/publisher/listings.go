package publisher

import (
	"context"
	"errors"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

var (
	maxListingSize = numeric.MustParse("9999999999.99")
	zeroDecimal    = numeric.MustParse("0")
)

type storeAssetForm struct {
	Category       string  `json:"category"`
	PrivateAddress *string `json:"private_address"`
	PublisherID    any     `json:"publisher_id"`
}

func (f *storeAssetForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Category, rule.Required, rule.In(models.MarketplaceCategories...)),
		rule.Field(&f.PrivateAddress, rule.Max(1000)),
		rule.Field(&f.PublisherID, rule.Prohibited),
	)
}

type revisionForm struct {
	Title            string           `json:"title"`
	Description      string           `json:"description"`
	Purpose          string           `json:"purpose"`
	City             string           `json:"city"`
	Area             string           `json:"area"`
	Amount           string           `json:"amount"`
	Currency         string           `json:"currency"`
	RentalPeriod     *string          `json:"rental_period"`
	Bedrooms         *int32           `json:"bedrooms"`
	Bathrooms        *int32           `json:"bathrooms"`
	Size             *numeric.Decimal `json:"size"`
	SizeUnit         *string          `json:"size_unit"`
	PublisherID      any              `json:"publisher_id"`
	PropertyAssetID  any              `json:"property_asset_id"`
	ApprovedAt       any              `json:"approved_at"`
	PublicRevisionID any              `json:"public_revision_id"`
	Category         any              `json:"category"`
	Media            any              `json:"media"`
	CoverImageID     any              `json:"cover_image_id"`
	CoverImageAlt    any              `json:"cover_image_alt"`
}

func (f *revisionForm) Rules() validation.Rules {
	hasSizeUnit := f.SizeUnit != nil && *f.SizeUnit != ""

	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(160)),
		rule.Field(&f.Description, rule.Required, rule.Max(5000)),
		rule.Field(&f.Purpose, rule.Required, rule.In(models.MarketplacePurposes...)),
		rule.Field(&f.City, rule.Required, rule.Max(100)),
		rule.Field(&f.Area, rule.Required, rule.Max(100)),
		rule.Field(&f.Amount, rule.Required, rule.Func(func(_ context.Context, field validation.Field) error {
			units, err := models.ParsePriceUnits(field.String())
			if err != nil {
				return field.Fail("The amount field format is invalid.")
			}
			if units == 0 {
				return field.Fail("The amount must be greater than zero.")
			}
			return nil
		})),
		rule.Field(&f.Currency, rule.Required, rule.In(models.MarketplaceCurrencies...)),
		rule.Field(&f.RentalPeriod,
			rule.When(f.Purpose == "rent", rule.Required),
			rule.When(f.Purpose == "sale", rule.Prohibited),
			rule.In(models.MarketplaceRentalPeriods...),
		),
		rule.Field(&f.Bedrooms, rule.Min(0), rule.Max(65535)),
		rule.Field(&f.Bathrooms, rule.Min(0), rule.Max(65535)),
		rule.Field(&f.Size,
			rule.When(hasSizeUnit, rule.Required),
			rule.Func(func(_ context.Context, field validation.Field) error {
				if f.Size == nil {
					return nil
				}
				if f.Size.Cmp(zeroDecimal) <= 0 {
					return field.Fail("The size field must be greater than 0.")
				}
				if f.Size.Scale() > 2 {
					return field.Fail("The size field must have between 0 and 2 decimal places.")
				}
				if f.Size.Cmp(maxListingSize) > 0 {
					return field.Fail("The size field must not be greater than 9999999999.99.")
				}
				return nil
			}),
		),
		rule.Field(&f.SizeUnit,
			rule.When(f.Size != nil, rule.Required),
			rule.Max(32),
		),
		rule.Field(&f.PublisherID, rule.Prohibited),
		rule.Field(&f.PropertyAssetID, rule.Prohibited),
		rule.Field(&f.ApprovedAt, rule.Prohibited),
		rule.Field(&f.PublicRevisionID, rule.Prohibited),
		rule.Field(&f.Category, rule.Prohibited),
		rule.Field(&f.Media, rule.Prohibited),
		rule.Field(&f.CoverImageID, rule.Prohibited),
		rule.Field(&f.CoverImageAlt, rule.Prohibited),
	)
}

func StoreAsset(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.CanCreatePropertyAsset()); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[storeAssetForm]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	asset, err := db.TransactionValue(r, func(ctx context.Context) (models.PropertyAsset, error) {
		if _, err := models.LockUserForWrite(ctx, user.ID); err != nil {
			return models.PropertyAsset{}, err
		}
		pub, err := models.ApprovedPublishersQuery(date.Now(ctx)).
			WhereEq("user_id", user.ID).
			LockForUpdate().
			First(ctx)
		if err != nil {
			return models.PropertyAsset{}, err
		}

		created := models.PropertyAsset{
			PublisherID:    pub.ID,
			Category:       form.Category,
			PrivateAddress: form.PrivateAddress,
		}
		if err := model.Create(ctx, &created); err != nil {
			return models.PropertyAsset{}, err
		}

		return created, nil
	})
	if err != nil {
		return handlePublisherErr(err)
	}

	return web.Created(map[string]any{"id": asset.ID})
}

func StoreListing(r *web.Request) *web.Response {
	assetID, ok := parseID(r.PathValue("asset"))
	if !ok {
		return notFoundJSON()
	}

	asset, err := model.Find[models.PropertyAsset](r, assetID)
	if err != nil {
		return handlePublisherErr(err)
	}
	if err := auth.Authorize(r, models.CanUpdatePropertyAsset(&asset)); err != nil {
		return handlePublisherErr(err)
	}

	form, err := r.Validate[revisionForm]()
	if err != nil {
		return web.Fail(err)
	}
	if asset.Category == "land" && (form.Bedrooms != nil || form.Bathrooms != nil) {
		return web.JSON(map[string]string{"message": "Bedroom and bathroom counts apply only to houses."}).
			WithStatus(http.StatusUnprocessableEntity).
			WithHeader("Cache-Control", "no-store, private")
	}

	user := models.CurrentUser(r)
	listing, err := db.TransactionValue(r, func(ctx context.Context) (models.Listing, error) {
		if _, err := models.LockUserForWrite(ctx, user.ID); err != nil {
			return models.Listing{}, err
		}
		lockedAsset, err := model.Query[models.PropertyAsset]().
			WhereEq("id", asset.ID).
			LockForUpdate().
			First(ctx)
		if err != nil {
			return models.Listing{}, err
		}
		if err := auth.Authorize(ctx, models.CanUpdatePropertyAsset(&lockedAsset)); err != nil {
			return models.Listing{}, err
		}
		if lockedAsset.Category == "land" && (form.Bedrooms != nil || form.Bathrooms != nil) {
			return models.Listing{}, web.Errorf(http.StatusUnprocessableEntity, "Bedroom and bathroom counts apply only to houses.")
		}

		created := models.Listing{PropertyAssetID: lockedAsset.ID}
		if err := model.Create(ctx, &created); err != nil {
			return models.Listing{}, err
		}

		rev, err := buildRevision(created.ID, lockedAsset.Category, user.ID, form)
		if err != nil {
			return models.Listing{}, err
		}
		if err := model.Create(ctx, &rev); err != nil {
			return models.Listing{}, err
		}

		return created, nil
	})
	if err != nil {
		return handlePublisherErr(err)
	}

	return web.Created(map[string]any{
		"id":        listing.ID,
		"public_id": listing.PublicID.String(),
	})
}

func ShowListing(r *web.Request) *web.Response {
	listingID, ok := parseID(r.PathValue("listing"))
	if !ok {
		return notFoundJSON()
	}

	listing, err := model.Find[models.Listing](r, listingID)
	if err != nil {
		return handlePublisherErr(err)
	}
	if err := auth.Authorize(r, models.CanViewListing(&listing)); err != nil {
		return handlePublisherErr(err)
	}

	var pendingID *int64
	var pending struct {
		ID int64 `db:"id"`
	}
	err = db.Table("listing_revisions").
		Select("id").
		WhereEq("listing_id", listing.ID).
		WhereNull("approved_at").
		OrderByDesc("id").
		FirstInto(r, &pending)
	if err == nil {
		pendingID = &pending.ID
	} else if _, ok := errors.AsType[*db.NotFoundError](err); !ok {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"id":                  listing.ID,
		"public_id":           listing.PublicID.String(),
		"pending_revision_id": pendingID,
	})
}

func StoreRevision(r *web.Request) *web.Response {
	listingID, ok := parseID(r.PathValue("listing"))
	if !ok {
		return notFoundJSON()
	}

	listing, err := model.Find[models.Listing](r, listingID)
	if err != nil {
		return handlePublisherErr(err)
	}
	if err := auth.Authorize(r, models.CanUpdateListing(&listing)); err != nil {
		return handlePublisherErr(err)
	}

	asset, err := model.Find[models.PropertyAsset](r, listing.PropertyAssetID)
	if err != nil {
		return handlePublisherErr(err)
	}

	form, err := r.Validate[revisionForm]()
	if err != nil {
		return web.Fail(err)
	}
	if asset.Category == "land" && (form.Bedrooms != nil || form.Bathrooms != nil) {
		return web.JSON(map[string]string{"message": "Bedroom and bathroom counts apply only to houses."}).
			WithStatus(http.StatusUnprocessableEntity).
			WithHeader("Cache-Control", "no-store, private")
	}

	user := models.CurrentUser(r)
	revision, err := db.TransactionValue(r, func(ctx context.Context) (models.ListingRevision, error) {
		if _, err := models.LockUserForWrite(ctx, user.ID); err != nil {
			return models.ListingRevision{}, err
		}
		lockedAsset, err := model.Query[models.PropertyAsset]().
			WhereEq("id", listing.PropertyAssetID).
			LockForUpdate().
			First(ctx)
		if err != nil {
			return models.ListingRevision{}, err
		}
		lockedListing, err := model.Query[models.Listing]().
			WhereEq("id", listing.ID).
			LockForUpdate().
			First(ctx)
		if err != nil {
			return models.ListingRevision{}, err
		}
		if err := auth.Authorize(ctx, models.CanUpdateListing(&lockedListing)); err != nil {
			return models.ListingRevision{}, err
		}
		if lockedAsset.Category == "land" && (form.Bedrooms != nil || form.Bathrooms != nil) {
			return models.ListingRevision{}, web.Errorf(http.StatusUnprocessableEntity, "Bedroom and bathroom counts apply only to houses.")
		}

		rev, err := buildRevision(lockedListing.ID, lockedAsset.Category, user.ID, form)
		if err != nil {
			return models.ListingRevision{}, err
		}
		if err := model.Create(ctx, &rev); err != nil {
			return models.ListingRevision{}, err
		}

		return rev, nil
	})
	if err != nil {
		return handlePublisherErr(err)
	}

	return web.Created(map[string]any{"revision_id": revision.ID})
}

func WithdrawListing(r *web.Request) *web.Response {
	listingID, ok := parseID(r.PathValue("listing"))
	if !ok {
		return notFoundJSON()
	}

	err := db.Transaction(r, func(ctx context.Context) error {
		listing, err := model.Query[models.Listing]().WhereEq("id", listingID).First(ctx)
		if err != nil {
			return err
		}
		if _, err := model.Query[models.PropertyAsset]().
			WhereEq("id", listing.PropertyAssetID).
			LockForUpdate().
			First(ctx); err != nil {
			return err
		}
		lockedListing, err := model.Query[models.Listing]().
			WhereEq("id", listingID).
			LockForUpdate().
			First(ctx)
		if err != nil {
			return err
		}
		if err := auth.Authorize(ctx, models.CanWithdrawListing(&lockedListing)); err != nil {
			return err
		}

		_, err = db.Table("listings").
			WhereEq("id", lockedListing.ID).
			Update(ctx, db.Values{"withdrawn_at": date.Now(ctx)})
		return err
	})
	if err != nil {
		return handlePublisherErr(err)
	}

	return web.NoContent()
}

func RevokeMandate(r *web.Request) *web.Response {
	assetID, ok := parseID(r.PathValue("asset"))
	if !ok {
		return notFoundJSON()
	}
	mandateID, ok := parseID(r.PathValue("mandate"))
	if !ok {
		return notFoundJSON()
	}

	err := db.Transaction(r, func(ctx context.Context) error {
		asset, err := model.Query[models.PropertyAsset]().
			WhereEq("id", assetID).
			LockForUpdate().
			First(ctx)
		if err != nil {
			return err
		}
		if err := auth.Authorize(ctx, models.CanRevokeAssetMandate(&asset)); err != nil {
			return err
		}

		mandate, err := model.Query[models.AgentMandate]().
			WhereEq("id", mandateID).
			WhereEq("property_asset_id", asset.ID).
			LockForUpdate().
			First(ctx)
		if err != nil {
			return err
		}

		_, err = db.Table("agent_mandates").
			WhereEq("id", mandate.ID).
			Update(ctx, db.Values{"revoked_at": date.Now(ctx)})
		return err
	})
	if err != nil {
		return handlePublisherErr(err)
	}

	return web.NoContent()
}

func buildRevision(listingID int64, category string, submittedBy int64, form revisionForm) (models.ListingRevision, error) {
	units, err := models.ParsePriceUnits(form.Amount)
	if err != nil || units == 0 {
		return models.ListingRevision{}, web.Errorf(http.StatusUnprocessableEntity, "Invalid fixed-precision amount.")
	}

	var bedrooms, bathrooms *int16
	if form.Bedrooms != nil {
		v := int16(*form.Bedrooms)
		bedrooms = &v
	}
	if form.Bathrooms != nil {
		v := int16(*form.Bathrooms)
		bathrooms = &v
	}

	var rentalPeriod *string
	if form.Purpose == "rent" {
		rentalPeriod = form.RentalPeriod
	}

	return models.ListingRevision{
		ListingID:    listingID,
		SubmittedBy:  &submittedBy,
		Title:        form.Title,
		Description:  form.Description,
		Purpose:      form.Purpose,
		Category:     category,
		City:         form.City,
		Area:         form.Area,
		PriceUnits:   units,
		Currency:     form.Currency,
		RentalPeriod: rentalPeriod,
		Bedrooms:     bedrooms,
		Bathrooms:    bathrooms,
		Size:         form.Size,
		SizeUnit:     form.SizeUnit,
	}, nil
}
