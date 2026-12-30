package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addApprovedDisplayNameToPublishersTable(ctx context.Context) error {
	return schema.Alter(ctx, "publishers", func(table *schema.Blueprint) {
		table.String("approved_display_name").Nullable()
		table.Timestamp("display_name_approved_at").Nullable()
	})
}
