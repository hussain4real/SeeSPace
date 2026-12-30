package models

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
	"uuid"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
)

const PriceScale int64 = 10000

var (
	MarketplaceCurrencies    = []string{"NGN"}
	MarketplaceRentalPeriods = []string{"month", "year"}
	MarketplaceCategories    = []string{"house", "land"}
	MarketplacePurposes      = []string{"rent", "sale"}

	ErrInvalidListingPrice            = errors.New("Invalid fixed-precision amount.")
	ErrApprovedDisplayNameImmutable   = errors.New("Approved display-name changes require a separately defined approval workflow.")
	ErrListingRevisionImmutable       = errors.New("Listing revisions are immutable. Submit a new revision.")
	ErrListingRevisionDeleteForbidden = errors.New("Listing revisions cannot be deleted through the application.")

	listingPriceRe = regexp.MustCompile(`^(0|[1-9][0-9]{0,12})(\.[0-9]{1,4})?$`)
)

func ParsePriceUnits(amount string) (int64, error) {
	if !listingPriceRe.MatchString(amount) {
		return 0, ErrInvalidListingPrice
	}

	wholePart, fracPart, _ := strings.Cut(amount, ".")
	whole, err := strconv.ParseInt(wholePart, 10, 64)
	if err != nil {
		return 0, ErrInvalidListingPrice
	}
	if len(fracPart) < 4 {
		fracPart += strings.Repeat("0", 4-len(fracPart))
	}
	frac, err := strconv.ParseInt(fracPart, 10, 64)
	if err != nil {
		return 0, ErrInvalidListingPrice
	}

	return whole*PriceScale + frac, nil
}

func FormatPriceAmount(units int64) string {
	return fmt.Sprintf("%d.%04d", units/PriceScale, units%PriceScale)
}

type Publisher struct {
	model.Model

	ID                    int64      `json:"id"`
	UserID                *int64     `json:"user_id"`
	ApprovedAt            *time.Time `json:"approved_at"`
	RevokedAt             *time.Time `json:"revoked_at"`
	ApprovedDisplayName   *string    `json:"approved_display_name"`
	DisplayNameApprovedAt *time.Time `json:"display_name_approved_at"`
	CreatedAt             time.Time  `json:"created_at"`
	UpdatedAt             time.Time  `json:"updated_at"`

	User *User `json:"user,omitzero" model:"belongs_to"`
}

func (p *Publisher) Updating(ctx context.Context, values db.Values) error {
	type storedDisplayName struct {
		ApprovedDisplayName   *string    `db:"approved_display_name"`
		DisplayNameApprovedAt *time.Time `db:"display_name_approved_at"`
	}

	// Read the stored row because model.Save passes the modified receiver...
	var stored storedDisplayName
	if err := db.Table("publishers").
		Select("approved_display_name", "display_name_approved_at").
		WhereEq("id", p.ID).
		FirstInto(ctx, &stored); err != nil {
		return fmt.Errorf("reading publisher %d display name state: %w", p.ID, err)
	}
	if stored.DisplayNameApprovedAt == nil {
		return nil
	}

	if v, ok := values["approved_display_name"]; ok && !equalOptionalString(stored.ApprovedDisplayName, v) {
		return ErrApprovedDisplayNameImmutable
	}
	if v, ok := values["display_name_approved_at"]; ok && !equalOptionalTime(stored.DisplayNameApprovedAt, v) {
		return ErrApprovedDisplayNameImmutable
	}

	return nil
}

func ApprovedPublishersQuery(now time.Time) *model.Builder[Publisher] {
	return model.Query[Publisher]().
		WhereNotNull("publishers.approved_at").
		WhereLe("publishers.approved_at", now).
		WhereNull("publishers.revoked_at").
		WhereRaw("EXISTS (SELECT 1 FROM users WHERE users.id = publishers.user_id)")
}

func PublicPublisherDisplayName(p Publisher, now time.Time) *string {
	if p.DisplayNameApprovedAt == nil || p.DisplayNameApprovedAt.After(now) {
		return nil
	}
	if p.ApprovedDisplayName == nil || strings.TrimSpace(*p.ApprovedDisplayName) == "" {
		return nil
	}

	name := *p.ApprovedDisplayName
	return &name
}

type PropertyAsset struct {
	model.Model

	ID             int64     `json:"id"`
	PublisherID    int64     `json:"publisher_id"`
	Category       string    `json:"category"`
	PrivateAddress *string   `json:"-"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`

	Publisher *Publisher     `json:"publisher,omitzero" model:"belongs_to"`
	Mandates  []AgentMandate `json:"mandates,omitzero" model:"has_many,foreign_key=property_asset_id"`
	Listings  []Listing      `json:"listings,omitzero" model:"has_many,foreign_key=property_asset_id"`
}

type AgentMandate struct {
	model.Model

	ID              int64      `json:"id"`
	PropertyAssetID int64      `json:"property_asset_id"`
	PublisherID     int64      `json:"publisher_id"`
	CanEdit         bool       `json:"can_edit" db:",default"`
	CanWithdraw     bool       `json:"can_withdraw" db:",default"`
	StartsAt        time.Time  `json:"starts_at"`
	ExpiresAt       time.Time  `json:"expires_at"`
	RevokedAt       *time.Time `json:"revoked_at"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`

	Publisher     *Publisher     `json:"publisher,omitzero" model:"belongs_to"`
	PropertyAsset *PropertyAsset `json:"property_asset,omitzero" model:"belongs_to"`
}

func ActiveMandatesQuery(now time.Time) *model.Builder[AgentMandate] {
	return model.Query[AgentMandate]().
		WhereNull("revoked_at").
		WhereLe("starts_at", now).
		WhereGt("expires_at", now)
}

type Listing struct {
	model.Model

	ID               int64      `json:"id"`
	PublicID         uuid.UUID  `json:"public_id"`
	PropertyAssetID  int64      `json:"property_asset_id"`
	PublicRevisionID *int64     `json:"public_revision_id"`
	WithdrawnAt      *time.Time `json:"withdrawn_at"`
	SuspendedAt      *time.Time `json:"suspended_at"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`

	PropertyAsset *PropertyAsset    `json:"property_asset,omitzero" model:"belongs_to"`
	Revisions     []ListingRevision `json:"revisions,omitzero" model:"has_many,foreign_key=listing_id"`
}

func (l *Listing) Creating(_ context.Context) error {
	if l.PublicID == uuid.Nil() {
		l.PublicID = uuid.New()
	}

	return nil
}

type ListingRevision struct {
	model.Model

	ID            int64            `json:"id"`
	ListingID     int64            `json:"listing_id"`
	SubmittedBy   *int64           `json:"submitted_by"`
	Title         string           `json:"title"`
	Description   string           `json:"description"`
	Purpose       string           `json:"purpose"`
	Category      string           `json:"category"`
	City          string           `json:"city"`
	Area          string           `json:"area"`
	PriceUnits    int64            `json:"price_units"`
	Currency      string           `json:"currency"`
	RentalPeriod  *string          `json:"rental_period"`
	Bedrooms      *int16           `json:"bedrooms"`
	Bathrooms     *int16           `json:"bathrooms"`
	Size          *numeric.Decimal `json:"size"`
	SizeUnit      *string          `json:"size_unit"`
	ApprovedAt    *time.Time       `json:"approved_at"`
	CreatedAt     time.Time        `json:"created_at"`
	CoverImageID  *uuid.UUID       `json:"cover_image_id"`
	CoverImageAlt *string          `json:"cover_image_alt"`

	Listing *Listing `json:"listing,omitzero" model:"belongs_to"`
}

func (r *ListingRevision) Creating(ctx context.Context) error {
	if r.CreatedAt.IsZero() {
		r.CreatedAt = date.Now(ctx)
	}

	return nil
}

func (*ListingRevision) Updating(_ context.Context, _ db.Values) error {
	return ErrListingRevisionImmutable
}

func (*ListingRevision) Deleting(_ context.Context) error {
	return ErrListingRevisionDeleteForbidden
}

func (r ListingRevision) HasCoverImage() bool {
	return r.CoverImageID != nil && *r.CoverImageID != uuid.Nil() &&
		r.CoverImageAlt != nil && strings.TrimSpace(*r.CoverImageAlt) != ""
}

type PublicListingRow struct {
	ID                   int64            `db:"id"`
	ListingID            int64            `db:"listing_id"`
	PublicID             uuid.UUID        `db:"public_id"`
	Title                string           `db:"title"`
	Description          string           `db:"description"`
	Purpose              string           `db:"purpose"`
	Category             string           `db:"category"`
	City                 string           `db:"city"`
	Area                 string           `db:"area"`
	PriceUnits           int64            `db:"price_units"`
	Currency             string           `db:"currency"`
	RentalPeriod         *string          `db:"rental_period"`
	Bedrooms             *int16           `db:"bedrooms"`
	Bathrooms            *int16           `db:"bathrooms"`
	Size                 *numeric.Decimal `db:"size"`
	SizeUnit             *string          `db:"size_unit"`
	ApprovedAt           time.Time        `db:"approved_at"`
	CreatedAt            time.Time        `db:"created_at"`
	CoverImageID         *uuid.UUID       `db:"cover_image_id"`
	CoverImageAlt        *string          `db:"cover_image_alt"`
	PublisherDisplayName *string          `db:"publisher_display_name"`
}

func (r PublicListingRow) HasCoverImage() bool {
	return r.CoverImageID != nil && *r.CoverImageID != uuid.Nil() &&
		r.CoverImageAlt != nil && strings.TrimSpace(*r.CoverImageAlt) != ""
}

// PubliclyVisibleListingsQuery applies the single eligibility predicate shared
// across home, discovery, detail, cover serving, and sitemap endpoints...
func PubliclyVisibleListingsQuery(now time.Time) *db.Query {
	return db.Table("listing_revisions").
		Select("listing_revisions.*", "listings.public_id").
		SelectRaw(
			"CASE WHEN publishers.display_name_approved_at IS NOT NULL AND publishers.display_name_approved_at <= ? AND TRIM(publishers.approved_display_name) <> '' THEN publishers.approved_display_name ELSE NULL END AS publisher_display_name",
			now,
		).
		JoinOn("listings", func(q *db.Query) *db.Query {
			return q.WhereColumn("listings.public_revision_id", "=", "listing_revisions.id").
				WhereColumn("listings.id", "=", "listing_revisions.listing_id")
		}).
		Join("property_assets", "property_assets.id", "=", "listings.property_asset_id").
		Join("publishers", "publishers.id", "=", "property_assets.publisher_id").
		Join("users", "users.id", "=", "publishers.user_id").
		WhereNull("listings.withdrawn_at").
		WhereNull("listings.suspended_at").
		WhereNotNull("publishers.approved_at").
		WhereLe("publishers.approved_at", now).
		WhereNull("publishers.revoked_at").
		WhereNotNull("listing_revisions.approved_at").
		WhereLe("listing_revisions.approved_at", now).
		WhereIn("listing_revisions.category", MarketplaceCategories).
		WhereGt("listing_revisions.price_units", 0).
		WhereIn("listing_revisions.currency", MarketplaceCurrencies).
		WhereGroup(func(q *db.Query) *db.Query {
			return q.WhereGroup(func(q *db.Query) *db.Query {
				return q.WhereEq("listing_revisions.purpose", "sale").
					WhereNull("listing_revisions.rental_period")
			}).OrWhereGroup(func(q *db.Query) *db.Query {
				return q.WhereEq("listing_revisions.purpose", "rent").
					WhereIn("listing_revisions.rental_period", MarketplaceRentalPeriods)
			})
		})
}

type PublisherNameReviewer struct {
	model.Model

	ID          int64      `json:"id"`
	PublisherID int64      `json:"publisher_id"`
	UserID      int64      `json:"user_id"`
	RevokedAt   *time.Time `json:"revoked_at"`
}

type PublisherNameRequest struct {
	model.Model

	ID           int64      `json:"id"`
	PublisherID  int64      `json:"publisher_id"`
	ProposedName string     `json:"proposed_name"`
	Status       string     `json:"status" db:",default"`
	CreatedAt    time.Time  `json:"created_at"`
	DecidedAt    *time.Time `json:"decided_at"`
}

type PublisherAuditEvent struct {
	model.Model

	ID            int64     `json:"id"`
	PublisherID   int64     `json:"publisher_id"`
	ActorID       int64     `json:"actor_id"`
	Event         string    `json:"event"`
	NameRequestID *int64    `json:"name_request_id"`
	CreatedAt     time.Time `json:"created_at"`
}

func CanCreatePropertyAsset() auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		ok, err := ApprovedPublishersQuery(date.Now(ctx)).WhereEq("user_id", user.ID).Exists(ctx)
		if err != nil {
			return err
		}

		return auth.Allow(ok)
	}
}

func CanUpdatePropertyAsset(asset *PropertyAsset) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		ok, err := assetAllowed(ctx, user, asset, "can_edit")
		if err != nil {
			return err
		}
		if !ok {
			return auth.DenyAsNotFound()
		}

		return nil
	}
}

func CanWithdrawPropertyAsset(asset *PropertyAsset) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		ok, err := assetAllowed(ctx, user, asset, "can_withdraw")
		if err != nil {
			return err
		}
		if !ok {
			return auth.DenyAsNotFound()
		}

		return nil
	}
}

func CanRevokeAssetMandate(asset *PropertyAsset) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		ok, err := ApprovedPublishersQuery(date.Now(ctx)).
			WhereEq("id", asset.PublisherID).
			WhereEq("user_id", user.ID).
			Exists(ctx)
		if err != nil {
			return err
		}
		if !ok {
			return auth.DenyAsNotFound()
		}

		return nil
	}
}

func CanViewListing(listing *Listing) auth.Ability[User] {
	return requireListingCapability(listing, "can_edit")
}

func CanUpdateListing(listing *Listing) auth.Ability[User] {
	return requireListingCapability(listing, "can_edit")
}

func CanWithdrawListing(listing *Listing) auth.Ability[User] {
	return requireListingCapability(listing, "can_withdraw")
}

func requireListingCapability(listing *Listing, capability string) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		asset, err := model.Query[PropertyAsset]().WhereEq("id", listing.PropertyAssetID).First(ctx)
		if err != nil {
			return err
		}
		ok, err := assetAllowed(ctx, user, &asset, capability)
		if err != nil {
			return err
		}
		if !ok {
			return auth.DenyAsNotFound()
		}

		return nil
	}
}

func assetAllowed(ctx context.Context, user *User, asset *PropertyAsset, capability string) (bool, error) {
	now := date.Now(ctx)
	ownerApproved, err := ApprovedPublishersQuery(now).WhereEq("id", asset.PublisherID).Exists(ctx)
	if err != nil {
		return false, err
	}
	if !ownerApproved {
		return false, nil
	}

	publisher, err := ApprovedPublishersQuery(now).WhereEq("user_id", user.ID).First(ctx)
	if err != nil {
		if _, ok := errors.AsType[*db.NotFoundError](err); ok {
			return false, nil
		}

		return false, err
	}
	if publisher.ID == asset.PublisherID {
		return true, nil
	}

	return ActiveMandatesQuery(now).
		WhereEq("property_asset_id", asset.ID).
		WhereEq("publisher_id", publisher.ID).
		WhereEq(capability, true).
		Exists(ctx)
}

func equalOptionalString(stored *string, incoming any) bool {
	switch v := incoming.(type) {
	case nil:
		return stored == nil
	case string:
		return stored != nil && *stored == v
	case *string:
		if v == nil {
			return stored == nil
		}

		return stored != nil && *stored == *v
	default:
		return false
	}
}

func equalOptionalTime(stored *time.Time, incoming any) bool {
	switch v := incoming.(type) {
	case nil:
		return stored == nil
	case time.Time:
		return stored != nil && stored.Equal(v)
	case *time.Time:
		if v == nil {
			return stored == nil
		}

		return stored != nil && stored.Equal(*v)
	default:
		return false
	}
}
