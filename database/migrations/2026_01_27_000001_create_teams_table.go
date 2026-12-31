package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createTeamsTable(ctx context.Context) error {
	if err := schema.Create(ctx, "teams", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("slug").Unique()
		table.Boolean("is_personal").Default(false)
		table.Timestamps()
		table.SoftDeletes()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "team_members", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("team_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("role")
		table.Timestamps()

		table.Check("team_members_role_check", "role IN ('owner', 'admin', 'member')")
		table.Unique("team_id", "user_id")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "team_invitations", func(table *schema.Blueprint) {
		table.ID()
		table.String("code").Length(64).Unique()
		table.ForeignID("team_id").Constrained().CascadeOnDelete()
		table.String("email")
		table.String("role")
		table.ForeignID("invited_by").References("users").CascadeOnDelete()
		table.Timestamp("expires_at").Nullable()
		table.Timestamp("accepted_at").Nullable()
		table.Timestamps()

		table.Check("team_invitations_role_check", "role IN ('owner', 'admin', 'member')")
	})
}
