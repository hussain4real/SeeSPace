package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createMarketplaceFoundationTables(ctx context.Context) error {
	if err := schema.Create(ctx, "publishers", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Nullable().Unique().Constrained().NullOnDelete()
		table.Timestamp("approved_at").Nullable()
		table.Timestamp("revoked_at").Nullable()
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "property_assets", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("publisher_id").Constrained().RestrictOnDelete()
		table.String("category").Length(16)
		table.Text("private_address").Nullable()
		table.Timestamps()

		table.Check("property_assets_category_check", "category IN ('house', 'land')")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "agent_mandates", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("property_asset_id").Constrained().RestrictOnDelete()
		table.ForeignID("publisher_id").Constrained().RestrictOnDelete()
		table.Boolean("can_edit").Default(false)
		table.Boolean("can_withdraw").Default(false)
		table.Timestamp("starts_at")
		table.Timestamp("expires_at")
		table.Timestamp("revoked_at").Nullable()
		table.Timestamps()

		table.Index("property_asset_id", "publisher_id")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "listings", func(table *schema.Blueprint) {
		table.ID()
		table.UUID("public_id").Unique()
		table.ForeignID("property_asset_id").Constrained().RestrictOnDelete()
		table.Timestamp("withdrawn_at").Nullable()
		table.Timestamp("suspended_at").Nullable()
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "listing_revisions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("listing_id").Constrained().RestrictOnDelete()
		table.ForeignID("submitted_by").Nullable().References("users").NullOnDelete()
		table.String("title").Length(160)
		table.Text("description")
		table.String("purpose").Length(16)
		table.String("category").Length(16)
		table.String("city").Length(100)
		table.String("area").Length(100)
		table.BigInteger("price_units")
		table.String("currency").Length(3)
		table.String("rental_period").Length(32).Nullable()
		table.Integer("bedrooms").Nullable()
		table.Integer("bathrooms").Nullable()
		table.Decimal("size", 12, 2).Nullable()
		table.String("size_unit").Length(32).Nullable()
		table.Timestamp("approved_at").Nullable()
		table.Timestamp("created_at")

		table.Check("listing_revisions_purpose_check", "purpose IN ('rent', 'sale')")
		table.Check("listing_revisions_category_check", "category IN ('house', 'land')")
		table.Check("listing_revisions_price_units_check", "price_units >= 0")
		table.Check("listing_revisions_bedrooms_check", "bedrooms IS NULL OR (bedrooms >= 0 AND bedrooms <= 65535)")
		table.Check("listing_revisions_bathrooms_check", "bathrooms IS NULL OR (bathrooms >= 0 AND bathrooms <= 65535)")
		table.Index("approved_at", "id")
	}); err != nil {
		return err
	}

	return schema.Alter(ctx, "listings", func(table *schema.Blueprint) {
		table.ForeignID("public_revision_id").Nullable().References("listing_revisions").RestrictOnDelete()
	})
}
