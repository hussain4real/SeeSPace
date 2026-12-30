package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPublisherNameWorkflowTables(ctx context.Context) error {
	if err := schema.Create(ctx, "publisher_name_reviewers", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("publisher_id").Constrained().RestrictOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.Timestamp("revoked_at").Nullable()

		table.Unique("publisher_id", "user_id")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "publisher_name_requests", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("publisher_id").Constrained().RestrictOnDelete()
		table.String("proposed_name").Length(160)
		table.String("status").Length(32).Default("pending")
		table.Timestamp("created_at")
		table.Timestamp("decided_at").Nullable()

		table.Index("publisher_id", "status")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "publisher_audit_events", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("publisher_id").Constrained().RestrictOnDelete()
		// Historical actor identifier survives account closure without contact data...
		table.BigInteger("actor_id")
		table.String("event").Length(64)
		table.ForeignID("name_request_id").Nullable().References("publisher_name_requests").RestrictOnDelete()
		table.Timestamp("created_at")
	})
}
