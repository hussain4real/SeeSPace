package feature_test

import (
	"context"
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func attachTeamMember(t *testing.T, ctx context.Context, team models.Team, user models.User, role models.TeamRole) {
	t.Helper()
	membership := models.Membership{
		TeamID: team.ID,
		UserID: user.ID,
		Role:   role,
	}
	if err := model.Create(ctx, &membership); err != nil {
		t.Fatalf("attach team member: %v", err)
	}
}

func TestTeamsIndexPageCanBeRendered(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).
		GetRoute("teams.index").
		AssertOK().
		AssertInertia("teams/Index").
		AssertPropCount("teams", 1).
		AssertProp("teams.0.isPersonal", true).
		AssertProp("teams.0.isCurrent", true)
}

func TestTeamsCanBeCreated(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	response := client.ActingAs(&user).
		Post("/settings/teams", url.Values{"name": {"Test Team"}})

	client.AssertDatabaseHas("teams", db.Values{
		"name":        "Test Team",
		"is_personal": false,
	})

	team, err := models.ActiveTeamsQuery().WhereEq("name", "Test Team").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	response.AssertRedirectToRoute("teams.edit", "team", team.Slug).
		AssertOK().
		AssertFlash("toast", map[string]string{"type": "success", "message": "Team created."})
}

func TestReservedTeamNameIsRejected(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).
		From("/settings/teams").
		Post("/settings/teams", url.Values{"name": {"settings"}}).
		AssertRedirectBackWithErrors("name")

	client.AssertDatabaseMissing("teams", db.Values{"name": "settings"})
}

func TestTeamSlugUsesNextAvailableSuffix(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Create(factories.Team, func(team *models.Team) {
		team.Name = "Acme"
		team.Slug = "acme"
	})
	client.Create(factories.Team, func(team *models.Team) {
		team.Name = "Acme One"
		team.Slug = "acme-1"
	})
	client.Create(factories.Team.State(factories.Trashed), func(team *models.Team) {
		team.Name = "Acme Ten"
		team.Slug = "acme-10"
	})

	client.ActingAs(&user).
		Post("/settings/teams", url.Values{"name": {"Acme"}}).
		AssertRedirectToRoute("teams.edit", "team", "acme-11")

	client.AssertDatabaseHas("teams", db.Values{
		"name": "Acme",
		"slug": "acme-11",
	})
}

func TestTeamEditPageCanBeRendered(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	team := client.Create(factories.Team)
	attachTeamMember(t, client.Context(), team, owner, models.TeamRoleOwner)
	pending := client.Create(factories.TeamInvitation.For(team).For(owner, "inviter"), func(inv *models.TeamInvitation) {
		inv.Email = "pending@example.com"
	})
	client.Create(factories.TeamInvitation.For(team).For(owner, "inviter").State(factories.AcceptedInvitation), func(inv *models.TeamInvitation) {
		inv.Email = "accepted@example.com"
	})

	client.ActingAs(&owner).
		GetRoute("teams.edit", "team", team.Slug).
		AssertOK().
		AssertInertia("teams/Edit").
		AssertProp("team.id", team.ID).
		AssertProp("team.name", team.Name).
		AssertProp("team.slug", team.Slug).
		AssertProp("team.isPersonal", false).
		AssertProp("members.0.role", string(models.TeamRoleOwner)).
		AssertProp("members.0.role_label", models.TeamRoleOwner.Label()).
		AssertPropCount("invitations", 1).
		AssertProp("invitations.0.code", pending.Code).
		AssertProp("permissions.canUpdateTeam", true).
		AssertProp("permissions.canDeleteTeam", true).
		AssertPropCount("availableRoles", 2)
}

func TestTeamsCanBeUpdatedByOwnersAndAdmins(t *testing.T) {
	for _, role := range []models.TeamRole{models.TeamRoleOwner, models.TeamRoleAdmin} {
		t.Run(string(role), func(t *testing.T) {
			client := tests.New(t)
			owner := client.Create(factories.User)
			actor := owner
			team := client.Create(factories.Team, func(team *models.Team) {
				team.Name = "Original Name"
			})
			attachTeamMember(t, client.Context(), team, owner, models.TeamRoleOwner)
			if role != models.TeamRoleOwner {
				actor = client.Create(factories.User)
				attachTeamMember(t, client.Context(), team, actor, role)
			}

			response := client.ActingAs(&actor).
				Patch(client.Route("teams.update", "team", team.Slug), url.Values{"name": {"Updated Name"}})

			client.Refresh(&team)
			response.AssertRedirect(client.Route("teams.edit", "team", team.Slug)).
				AssertOK().
				AssertFlash("toast", map[string]string{"type": "success", "message": "Team updated."})

			client.AssertDatabaseHas("teams", db.Values{
				"id":   team.ID,
				"name": "Updated Name",
				"slug": "updated-name",
			})
		})
	}
}

func TestTeamsCannotBeUpdatedByMembers(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	member := client.Create(factories.User)
	team := client.Create(factories.Team)
	attachTeamMember(t, client.Context(), team, owner, models.TeamRoleOwner)
	attachTeamMember(t, client.Context(), team, member, models.TeamRoleMember)

	client.ActingAs(&member).
		Patch(client.Route("teams.update", "team", team.Slug), url.Values{"name": {"Updated Name"}}).
		AssertForbidden()
}

func TestTeamsCanBeDeletedByOwners(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	team := client.Create(factories.Team)
	attachTeamMember(t, client.Context(), team, owner, models.TeamRoleOwner)
	inv := client.Create(factories.TeamInvitation.For(team).For(owner, "inviter"))

	response := client.ActingAs(&owner).
		DeleteJSON(client.Route("teams.destroy", "team", team.Slug), map[string]any{"name": team.Name})

	response.AssertRedirect(client.Route("teams.index"))

	client.Refresh(&team)
	if team.DeletedAt == nil {
		t.Fatal("expected team to be soft-deleted")
	}
	client.AssertDatabaseMissing("team_members", db.Values{"team_id": team.ID})
	client.AssertDatabaseMissing("team_invitations", db.Values{"id": inv.ID})
}

func TestTeamDeletionRequiresNameConfirmation(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	team := client.Create(factories.Team)
	attachTeamMember(t, client.Context(), team, owner, models.TeamRoleOwner)

	client.ActingAs(&owner).
		DeleteJSON(client.Route("teams.destroy", "team", team.Slug), map[string]any{"name": "Wrong Name"}).
		AssertStatus(422).
		AssertInvalid("name")

	client.Refresh(&team)
	if team.DeletedAt != nil {
		t.Fatal("expected team to remain active")
	}
}

func TestDeletingCurrentTeamSwitchesToAlphabeticallyFirstRemainingTeam(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(u *models.User) { u.Name = "Mike" })
	zulu := client.Create(factories.Team, func(team *models.Team) { team.Name = "Zulu Team" })
	alpha := client.Create(factories.Team, func(team *models.Team) { team.Name = "Alpha Team" })
	beta := client.Create(factories.Team, func(team *models.Team) { team.Name = "Beta Team" })
	attachTeamMember(t, client.Context(), zulu, user, models.TeamRoleOwner)
	attachTeamMember(t, client.Context(), alpha, user, models.TeamRoleOwner)
	attachTeamMember(t, client.Context(), beta, user, models.TeamRoleOwner)

	if err := model.Update(client.Context(), &user, db.Values{"current_team_id": zulu.ID}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).
		DeleteJSON(client.Route("teams.destroy", "team", zulu.Slug), map[string]any{"name": zulu.Name}).
		AssertRedirect(client.Route("teams.index"))

	client.Refresh(&zulu)
	client.Refresh(&user)
	if zulu.DeletedAt == nil {
		t.Fatal("expected zulu team to be soft-deleted")
	}
	if user.CurrentTeamID == nil || *user.CurrentTeamID != alpha.ID {
		t.Fatalf("current_team_id = %v, want %d", user.CurrentTeamID, alpha.ID)
	}
}

func TestDeletingCurrentTeamFallsBackToPersonalTeamWhenAlphabeticallyFirst(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(u *models.User) { u.Name = "Aaron" })
	personal, err := user.PersonalTeam(client.Context())
	if err != nil || personal == nil {
		t.Fatalf("personal team lookup failed: %v", err)
	}
	team := client.Create(factories.Team, func(team *models.Team) { team.Name = "Zulu Team" })
	attachTeamMember(t, client.Context(), team, user, models.TeamRoleOwner)
	if err := model.Update(client.Context(), &user, db.Values{"current_team_id": team.ID}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).
		DeleteJSON(client.Route("teams.destroy", "team", team.Slug), map[string]any{"name": team.Name}).
		AssertRedirect(client.Route("teams.index"))

	client.Refresh(&user)
	if user.CurrentTeamID == nil || *user.CurrentTeamID != personal.ID {
		t.Fatalf("current_team_id = %v, want %d", user.CurrentTeamID, personal.ID)
	}
}

func TestDeletingNonCurrentTeamLeavesCurrentTeamUnchanged(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	personal, err := user.PersonalTeam(client.Context())
	if err != nil || personal == nil {
		t.Fatalf("personal team lookup failed: %v", err)
	}
	team := client.Create(factories.Team)
	attachTeamMember(t, client.Context(), team, user, models.TeamRoleOwner)
	if err := model.Update(client.Context(), &user, db.Values{"current_team_id": personal.ID}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).
		DeleteJSON(client.Route("teams.destroy", "team", team.Slug), map[string]any{"name": team.Name}).
		AssertRedirect(client.Route("teams.index"))

	client.Refresh(&user)
	if user.CurrentTeamID == nil || *user.CurrentTeamID != personal.ID {
		t.Fatalf("current_team_id = %v, want %d", user.CurrentTeamID, personal.ID)
	}
}

func TestDeletingTeamSwitchesOtherAffectedUsersToTheirPersonalTeam(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	member := client.Create(factories.User)
	memberPersonal, err := member.PersonalTeam(client.Context())
	if err != nil || memberPersonal == nil {
		t.Fatalf("member personal team lookup failed: %v", err)
	}
	team := client.Create(factories.Team)
	attachTeamMember(t, client.Context(), team, owner, models.TeamRoleOwner)
	attachTeamMember(t, client.Context(), team, member, models.TeamRoleMember)

	if err := model.Update(client.Context(), &owner, db.Values{"current_team_id": team.ID}); err != nil {
		t.Fatal(err)
	}
	if err := model.Update(client.Context(), &member, db.Values{"current_team_id": team.ID}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&owner).
		DeleteJSON(client.Route("teams.destroy", "team", team.Slug), map[string]any{"name": team.Name}).
		AssertRedirect(client.Route("teams.index"))

	client.Refresh(&member)
	if member.CurrentTeamID == nil || *member.CurrentTeamID != memberPersonal.ID {
		t.Fatalf("member current_team_id = %v, want %d", member.CurrentTeamID, memberPersonal.ID)
	}
}

func TestMembersCanLeaveNonPersonalTeams(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	member := client.Create(factories.User)
	team := client.Create(factories.Team)
	attachTeamMember(t, client.Context(), team, owner, models.TeamRoleOwner)
	attachTeamMember(t, client.Context(), team, member, models.TeamRoleMember)

	client.ActingAs(&member).
		Delete(client.Route("teams.leave", "team", team.Slug)).
		AssertRedirect(client.Route("teams.index")).
		AssertOK().
		AssertFlash("toast", map[string]string{
			"type":    "success",
			"message": fmt.Sprintf("You left the team \"%s\"", team.Name),
		})

	belongs, err := member.BelongsToTeam(client.Context(), team)
	if err != nil {
		t.Fatal(err)
	}
	if belongs {
		t.Fatal("expected member to be removed from team")
	}
}

func TestLeavingCurrentTeamSwitchesToAlphabeticallyFirstRemainingTeam(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	member := client.Create(factories.User, func(u *models.User) { u.Name = "Mike" })
	zulu := client.Create(factories.Team, func(team *models.Team) { team.Name = "Zulu Team" })
	alpha := client.Create(factories.Team, func(team *models.Team) { team.Name = "Alpha Team" })
	beta := client.Create(factories.Team, func(team *models.Team) { team.Name = "Beta Team" })
	attachTeamMember(t, client.Context(), zulu, owner, models.TeamRoleOwner)
	attachTeamMember(t, client.Context(), zulu, member, models.TeamRoleMember)
	attachTeamMember(t, client.Context(), alpha, member, models.TeamRoleMember)
	attachTeamMember(t, client.Context(), beta, member, models.TeamRoleMember)
	if err := model.Update(client.Context(), &member, db.Values{"current_team_id": zulu.ID}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&member).
		Delete(client.Route("teams.leave", "team", zulu.Slug)).
		AssertRedirect(client.Route("teams.index"))

	client.Refresh(&member)
	if member.CurrentTeamID == nil || *member.CurrentTeamID != alpha.ID {
		t.Fatalf("current_team_id = %v, want %d", member.CurrentTeamID, alpha.ID)
	}
}

func TestPersonalTeamsCannotBeLeftOrDeleted(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	personal, err := user.PersonalTeam(client.Context())
	if err != nil || personal == nil {
		t.Fatalf("personal team lookup failed: %v", err)
	}

	client.ActingAs(&user).
		Delete(client.Route("teams.leave", "team", personal.Slug)).
		AssertForbidden()

	client.ActingAs(&user).
		DeleteJSON(client.Route("teams.destroy", "team", personal.Slug), map[string]any{"name": personal.Name}).
		AssertForbidden()

	client.Refresh(personal)
	if personal.DeletedAt != nil {
		t.Fatal("expected personal team to remain active")
	}
	belongs, err := user.BelongsToTeam(client.Context(), *personal)
	if err != nil || !belongs {
		t.Fatalf("expected user to remain in personal team (err=%v)", err)
	}
}

func TestTeamOwnersCannotLeaveTheirTeam(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	team := client.Create(factories.Team)
	attachTeamMember(t, client.Context(), team, owner, models.TeamRoleOwner)

	client.ActingAs(&owner).
		Delete(client.Route("teams.leave", "team", team.Slug)).
		AssertForbidden()

	belongs, err := owner.BelongsToTeam(client.Context(), team)
	if err != nil || !belongs {
		t.Fatalf("expected owner to remain in team (err=%v)", err)
	}
}

func TestTeamsCannotBeLeftOrDeletedByNonOwnersOrOutsiders(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	member := client.Create(factories.User)
	outsider := client.Create(factories.User)
	team := client.Create(factories.Team)
	attachTeamMember(t, client.Context(), team, owner, models.TeamRoleOwner)
	attachTeamMember(t, client.Context(), team, member, models.TeamRoleMember)

	client.ActingAs(&outsider).
		Delete(client.Route("teams.leave", "team", team.Slug)).
		AssertForbidden()

	client.ActingAs(&member).
		DeleteJSON(client.Route("teams.destroy", "team", team.Slug), map[string]any{"name": team.Name}).
		AssertForbidden()
}

func TestUsersCanSwitchTeams(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	team := client.Create(factories.Team)
	attachTeamMember(t, client.Context(), team, user, models.TeamRoleMember)

	client.ActingAs(&user).
		From("/settings/teams").
		Post(client.Route("teams.switch", "team", team.Slug), nil).
		AssertRedirect("/settings/teams")

	client.Refresh(&user)
	if user.CurrentTeamID == nil || *user.CurrentTeamID != team.ID {
		t.Fatalf("current_team_id = %v, want %d", user.CurrentTeamID, team.ID)
	}
}

func TestUsersCannotSwitchToNonMemberMissingOrDeletedTeam(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	otherTeam := client.Create(factories.Team)
	deletedTeam := client.Create(factories.Team.State(factories.Trashed))
	attachTeamMember(t, client.Context(), deletedTeam, user, models.TeamRoleOwner)

	client.ActingAs(&user).
		Post(client.Route("teams.switch", "team", otherTeam.Slug), nil).
		AssertForbidden()

	client.ActingAs(&user).
		Post(client.Route("teams.switch", "team", deletedTeam.Slug), nil).
		AssertForbidden()

	client.ActingAs(&user).
		Get(client.Route("teams.edit", "team", "missing-team-slug")).
		AssertForbidden()
}

func TestGuestsAndUnverifiedUsersCannotAccessTeamSettings(t *testing.T) {
	client := tests.New(t)
	unverified := client.Create(factories.User.State(factories.Unverified))

	client.GetRoute("teams.index").AssertRedirect(client.Route("login"))
	client.ActingAs(&unverified).GetRoute("teams.index").AssertRedirect(client.Route("verification.notice"))
}
