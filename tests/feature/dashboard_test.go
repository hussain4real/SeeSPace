package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestGuestsAreRedirectedToLoginFromDashboard(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	team, err := user.PersonalTeam(client.Context())
	if err != nil || team == nil {
		t.Fatalf("expected personal team: %v", err)
	}

	client.Get("/teams/" + team.Slug + "/dashboard").AssertRedirect("/login")
}

func TestAuthenticatedUsersCanVisitDashboardAndSwitchTeams(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	personal, err := user.PersonalTeam(client.Context())
	if err != nil || personal == nil {
		t.Fatalf("expected personal team: %v", err)
	}
	otherTeam := client.Create(factories.Team, func(tm *models.Team) { tm.Name = "Studio Team" })
	if err := model.Create(client.Context(), &models.Membership{TeamID: otherTeam.ID, UserID: user.ID, Role: models.TeamRoleMember}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).
		Get("/teams/"+personal.Slug+"/dashboard").
		AssertOK().
		AssertInertia("Dashboard").
		AssertPropCount("pendingInvitations", 0)

	client.ActingAs(&user).
		Get("/teams/"+otherTeam.Slug+"/dashboard").
		AssertOK().
		AssertInertia("Dashboard").
		AssertProp("currentTeam.slug", otherTeam.Slug)

	client.Refresh(&user)
	if user.CurrentTeamID == nil || *user.CurrentTeamID != otherTeam.ID {
		t.Fatalf("expected current_team_id to switch to %d", otherTeam.ID)
	}
}

func TestNonMembersAndSoftDeletedTeamsAreForbiddenOnDashboard(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	foreignTeam := client.Create(factories.Team)
	deletedTeam := client.Create(factories.Team.State(factories.Trashed))
	if err := model.Create(client.Context(), &models.Membership{TeamID: deletedTeam.ID, UserID: user.ID, Role: models.TeamRoleOwner}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).Get("/teams/" + foreignTeam.Slug + "/dashboard").AssertForbidden()
	client.ActingAs(&user).Get("/teams/" + deletedTeam.Slug + "/dashboard").AssertForbidden()
}

func TestDashboardIncludesPendingInvitationsCaseInsensitively(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User, func(u *models.User) { u.Name = "Taylor Otwell" })
	invitedUser := client.Create(factories.User, func(u *models.User) { u.Email = "invited@example.com" })
	personal, _ := invitedUser.PersonalTeam(client.Context())
	team := client.Create(factories.Team, func(tm *models.Team) { tm.Name = "Laravel Team" })
	if err := model.Create(client.Context(), &models.Membership{TeamID: team.ID, UserID: owner.ID, Role: models.TeamRoleOwner}); err != nil {
		t.Fatal(err)
	}
	invitation := client.Create(factories.TeamInvitation.For(team).For(owner, "inviter"), func(inv *models.TeamInvitation) {
		inv.Email = "Invited@Example.com"
	})

	client.ActingAs(&invitedUser).
		Get("/teams/"+personal.Slug+"/dashboard").
		AssertOK().
		AssertInertia("Dashboard").
		AssertPropCount("pendingInvitations", 1).
		AssertProp("pendingInvitations.0.code", invitation.Code).
		AssertProp("pendingInvitations.0.inviterName", "Taylor Otwell").
		AssertProp("pendingInvitations.0.team.name", "Laravel Team").
		AssertProp("pendingInvitations.0.team.slug", team.Slug).
		AssertPropMissing("pendingInvitations.0.teamName")
}

func TestDashboardExcludesAcceptedExpiredDeletedTeamAndOtherUsersInvitationsWithoutDeleting(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	invitedUser := client.Create(factories.User, func(u *models.User) { u.Email = "invited@example.com" })
	personal, _ := invitedUser.PersonalTeam(client.Context())
	team := client.Create(factories.Team)
	deletedTeam := client.Create(factories.Team.State(factories.Trashed))
	if err := model.Create(client.Context(), &models.Membership{TeamID: team.ID, UserID: owner.ID, Role: models.TeamRoleOwner}); err != nil {
		t.Fatal(err)
	}

	client.Create(factories.TeamInvitation.For(team).For(owner, "inviter").State(factories.AcceptedInvitation), func(inv *models.TeamInvitation) {
		inv.Email = "invited@example.com"
	})
	expired := client.Create(factories.TeamInvitation.For(team).For(owner, "inviter").State(factories.ExpiredInvitation), func(inv *models.TeamInvitation) {
		inv.Email = "invited@example.com"
	})
	otherExpired := client.Create(factories.TeamInvitation.For(team).For(owner, "inviter").State(factories.ExpiredInvitation), func(inv *models.TeamInvitation) {
		inv.Email = "someone@example.com"
	})
	client.Create(factories.TeamInvitation.For(deletedTeam).For(owner, "inviter"), func(inv *models.TeamInvitation) {
		inv.Email = "invited@example.com"
	})

	client.ActingAs(&invitedUser).
		Get("/teams/"+personal.Slug+"/dashboard").
		AssertOK().
		AssertInertia("Dashboard").
		AssertPropCount("pendingInvitations", 0)

	client.AssertDatabaseHas("team_invitations", db.Values{"id": expired.ID})
	client.AssertDatabaseHas("team_invitations", db.Values{"id": otherExpired.ID})
}
