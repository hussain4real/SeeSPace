package commands_test

import (
	"testing"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/laraveltest"

	"app/commands"
	"app/database/factories"
	"app/database/migrations"
)

func TestPruneExpiredTeamInvitations(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{
		Drivers:    []db.Driver{postgres.Driver},
		Migrations: migrations.All,
	}, laraveltest.Env(map[string]string{
		"APP_ENV":           "testing",
		"CACHE_STORE":       "memory",
		"SESSION_DRIVER":    "memory",
		"OTEL_SDK_DISABLED": "true",
	}), laraveltest.RefreshDatabase)

	expired := client.Create(factories.TeamInvitation.State(factories.ExpiredInvitation))
	active := client.Create(factories.TeamInvitation.State(factories.ExpiresIn(24 * time.Hour)))
	noExpiry := client.Create(factories.TeamInvitation)

	if err := commands.PruneExpiredTeamInvitations(client.Context()); err != nil {
		t.Fatalf("PruneExpiredTeamInvitations: %v", err)
	}

	client.AssertDatabaseMissing("team_invitations", db.Values{"id": expired.ID})
	client.AssertDatabaseHas("team_invitations", db.Values{"id": active.ID})
	client.AssertDatabaseHas("team_invitations", db.Values{"id": noExpiry.ID})
}
