package commands

import (
	"context"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/schedule"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Command("inspire").Hourly()
	s.Call("prune-expired-team-invitations", PruneExpiredTeamInvitations).Daily()
}

func PruneExpiredTeamInvitations(ctx context.Context) error {
	if _, err := db.Table("team_invitations").
		WhereNotNull("expires_at").
		WhereLt("expires_at", date.Now(ctx)).
		Delete(ctx); err != nil {
		return fmt.Errorf("pruning expired team invitations: %w", err)
	}

	return nil
}
