package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addCoverImageToListingRevisionsTable(ctx context.Context) error {
	return schema.Alter(ctx, "listing_revisions", func(table *schema.Blueprint) {
		table.UUID("cover_image_id").Nullable()
		table.String("cover_image_alt").Length(160).Nullable()
	})
}
