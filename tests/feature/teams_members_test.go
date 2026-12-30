package feature_test

import (
	"fmt"
	"net/url"
	"slices"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func membershipSnapshot(t *testing.T, client *laraveltest.Client) []models.Membership {
	t.Helper()
	rows, err := model.Query[models.Membership]().OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	return rows
}

func TestTeamMemberRolesCanBeUpdatedByOwners(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	member := client.Create(factories.User)
	team := client.Create(factories.Team)
	attachTeamMember(t, client.Context(), team, owner, models.TeamRoleOwner)
	attachTeamMember(t, client.Context(), team, member, models.TeamRoleMember)

	client.ActingAs(&owner).
		Patch(client.Route("teams.members.update", "team", team.Slug, "user", member.ID), url.Values{"role": {"admin"}}).
		AssertRedirect(client.Route("teams.edit", "team", team.Slug)).
		AssertOK().
		AssertFlash("toast", map[string]string{"type": "success", "message": "Member role updated."})

	role, ok, err := member.TeamRole(client.Context(), team)
	if err != nil || !ok || role != models.TeamRoleAdmin {
		t.Fatalf("role=%q ok=%v err=%v, want admin", role, ok, err)
	}
}

func TestTeamMemberRolesCannotBeUpdatedByNonOwners(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	admin := client.Create(factories.User)
	member := client.Create(factories.User)
	team := client.Create(factories.Team)
	attachTeamMember(t, client.Context(), team, owner, models.TeamRoleOwner)
	attachTeamMember(t, client.Context(), team, admin, models.TeamRoleAdmin)
	attachTeamMember(t, client.Context(), team, member, models.TeamRoleMember)

	client.ActingAs(&admin).
		Patch(client.Route("teams.members.update", "team", team.Slug, "user", member.ID), url.Values{"role": {"admin"}}).
		AssertForbidden()
}

func TestTeamMembersCanBeRemovedByOwners(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	member := client.Create(factories.User)
	team := client.Create(factories.Team)
	attachTeamMember(t, client.Context(), team, owner, models.TeamRoleOwner)
	attachTeamMember(t, client.Context(), team, member, models.TeamRoleMember)

	client.ActingAs(&owner).
		Delete(client.Route("teams.members.destroy", "team", team.Slug, "user", member.ID)).
		AssertRedirect(client.Route("teams.edit", "team", team.Slug)).
		AssertOK().
		AssertFlash("toast", map[string]string{"type": "success", "message": "Member removed."})

	belongs, err := member.BelongsToTeam(client.Context(), team)
	if err != nil || belongs {
		t.Fatalf("expected member removed (belongs=%v err=%v)", belongs, err)
	}
}

func TestTeamMembersCannotBeRemovedByNonOwners(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	admin := client.Create(factories.User)
	member := client.Create(factories.User)
	team := client.Create(factories.Team)
	attachTeamMember(t, client.Context(), team, owner, models.TeamRoleOwner)
	attachTeamMember(t, client.Context(), team, admin, models.TeamRoleAdmin)
	attachTeamMember(t, client.Context(), team, member, models.TeamRoleMember)

	client.ActingAs(&admin).
		Delete(client.Route("teams.members.destroy", "team", team.Slug, "user", member.ID)).
		AssertForbidden()
}

func TestTeamOwnerCannotBeRemoved(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	team := client.Create(factories.Team)
	attachTeamMember(t, client.Context(), team, owner, models.TeamRoleOwner)

	client.ActingAs(&owner).
		Delete(client.Route("teams.members.destroy", "team", team.Slug, "user", owner.ID)).
		AssertForbidden()

	belongs, err := owner.BelongsToTeam(client.Context(), team)
	if err != nil || !belongs {
		t.Fatalf("expected owner to stay in team (belongs=%v err=%v)", belongs, err)
	}
}

func TestTeamMemberRoleCannotBeSetToOwner(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	member := client.Create(factories.User)
	team := client.Create(factories.Team)
	attachTeamMember(t, client.Context(), team, owner, models.TeamRoleOwner)
	attachTeamMember(t, client.Context(), team, member, models.TeamRoleMember)

	client.ActingAs(&owner).
		From(client.Route("teams.edit", "team", team.Slug)).
		Patch(client.Route("teams.members.update", "team", team.Slug, "user", member.ID), url.Values{"role": {"owner"}}).
		AssertRedirectBackWithErrors("role")

	role, ok, err := member.TeamRole(client.Context(), team)
	if err != nil || !ok || role != models.TeamRoleMember {
		t.Fatalf("role=%q ok=%v err=%v, want member", role, ok, err)
	}
}

func TestRemovedMemberCurrentTeamIsSetToPersonalTeam(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	member := client.Create(factories.User)
	personal, err := member.PersonalTeam(client.Context())
	if err != nil || personal == nil {
		t.Fatalf("personal team lookup failed: %v", err)
	}
	team := client.Create(factories.Team)
	attachTeamMember(t, client.Context(), team, owner, models.TeamRoleOwner)
	attachTeamMember(t, client.Context(), team, member, models.TeamRoleMember)
	if err := model.Update(client.Context(), &member, db.Values{"current_team_id": team.ID}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&owner).
		Delete(client.Route("teams.members.destroy", "team", team.Slug, "user", member.ID)).
		AssertRedirect(client.Route("teams.edit", "team", team.Slug))

	client.Refresh(&member)
	if member.CurrentTeamID == nil || *member.CurrentTeamID != personal.ID {
		t.Fatalf("current_team_id = %v, want %d", member.CurrentTeamID, personal.ID)
	}
}

func TestTheLastOwnerCannotBeDemoted(t *testing.T) {
	for _, personal := range []bool{false, true} {
		for _, role := range []string{"admin", "member"} {
			t.Run(fmt.Sprintf("personal=%v/role=%s", personal, role), func(t *testing.T) {
				client := tests.New(t)
				owner := client.Create(factories.User)
				var team models.Team
				if personal {
					pt, err := owner.PersonalTeam(client.Context())
					if err != nil || pt == nil {
						t.Fatalf("personal team: %v", err)
					}
					team = *pt
				} else {
					team = client.Create(factories.Team)
					attachTeamMember(t, client.Context(), team, owner, models.TeamRoleOwner)
				}

				before := membershipSnapshot(t, client)
				currentTeamID := owner.CurrentTeamID

				client.ActingAs(&owner).
					Patch(client.Route("teams.members.update", "team", team.Slug, "user", owner.ID), url.Values{"role": {role}}).
					AssertForbidden()

				after := membershipSnapshot(t, client)
				if !slices.Equal(before, after) {
					t.Fatalf("memberships changed: before=%+v after=%+v", before, after)
				}
				client.Refresh(&owner)
				if owner.CurrentTeamID == nil || currentTeamID == nil || *owner.CurrentTeamID != *currentTeamID {
					t.Fatalf("current_team_id changed: %v vs %v", owner.CurrentTeamID, currentTeamID)
				}
			})
		}
	}
}

func TestAnOwnerCanBeDemotedOnlyWhileAnotherOwnerRemains(t *testing.T) {
	for _, personal := range []bool{false, true} {
		for _, self := range []bool{false, true} {
			for _, role := range []string{"admin", "member"} {
				t.Run(fmt.Sprintf("personal=%v/self=%v/role=%s", personal, self, role), func(t *testing.T) {
					client := tests.New(t)
					owner := client.Create(factories.User)
					otherOwner := client.Create(factories.User)
					var team models.Team
					if personal {
						pt, err := owner.PersonalTeam(client.Context())
						if err != nil || pt == nil {
							t.Fatalf("personal team: %v", err)
						}
						team = *pt
					} else {
						team = client.Create(factories.Team)
						attachTeamMember(t, client.Context(), team, owner, models.TeamRoleOwner)
					}
					attachTeamMember(t, client.Context(), team, otherOwner, models.TeamRoleOwner)

					target := otherOwner
					remainingOwner := owner
					if self {
						target = owner
						remainingOwner = otherOwner
					}

					client.ActingAs(&owner).
						Patch(client.Route("teams.members.update", "team", team.Slug, "user", target.ID), url.Values{"role": {role}}).
						AssertRedirect(client.Route("teams.edit", "team", team.Slug))

					gotRole, ok, err := target.TeamRole(client.Context(), team)
					if err != nil || !ok || string(gotRole) != role {
						t.Fatalf("target role = %q (ok=%v err=%v), want %s", gotRole, ok, err, role)
					}

					before := membershipSnapshot(t, client)
					client.ActingAs(&remainingOwner).
						Patch(client.Route("teams.members.update", "team", team.Slug, "user", remainingOwner.ID), url.Values{"role": {role}}).
						AssertForbidden()
					client.ActingAs(&target).
						Patch(client.Route("teams.members.update", "team", team.Slug, "user", remainingOwner.ID), url.Values{"role": {role}}).
						AssertForbidden()

					after := membershipSnapshot(t, client)
					if !slices.Equal(before, after) {
						t.Fatalf("memberships changed after denied demotion")
					}
				})
			}
		}
	}
}

func TestUnauthorizedActorsCannotDemoteAnOwner(t *testing.T) {
	for _, personal := range []bool{false, true} {
		for _, actor := range []string{"guest", "unrelated", "admin", "member"} {
			t.Run(fmt.Sprintf("personal=%v/actor=%s", personal, actor), func(t *testing.T) {
				client := tests.New(t)
				owner := client.Create(factories.User)
				var team models.Team
				if personal {
					pt, err := owner.PersonalTeam(client.Context())
					if err != nil || pt == nil {
						t.Fatalf("personal team: %v", err)
					}
					team = *pt
				} else {
					team = client.Create(factories.Team)
					attachTeamMember(t, client.Context(), team, owner, models.TeamRoleOwner)
				}

				reqClient := client
				if actor != "guest" {
					user := client.Create(factories.User)
					if actor != "unrelated" {
						attachTeamMember(t, client.Context(), team, user, models.TeamRole(actor))
					}
					reqClient = client.ActingAs(&user)
				}

				before := membershipSnapshot(t, client)
				response := reqClient.Patch(client.Route("teams.members.update", "team", team.Slug, "user", owner.ID), url.Values{"role": {"member"}})
				if actor == "guest" {
					response.AssertRedirect(client.Route("login"))
				} else {
					response.AssertForbidden()
				}

				after := membershipSnapshot(t, client)
				if !slices.Equal(before, after) {
					t.Fatalf("memberships changed")
				}
			})
		}
	}
}

func TestNoOwnerCanBeRemovedFromTeamWithMultipleOwners(t *testing.T) {
	for _, removeFirst := range []bool{false, true} {
		t.Run(fmt.Sprintf("removeFirst=%v", removeFirst), func(t *testing.T) {
			client := tests.New(t)
			firstOwner := client.Create(factories.User)
			secondOwner := client.Create(factories.User)
			team := client.Create(factories.Team)
			attachTeamMember(t, client.Context(), team, firstOwner, models.TeamRoleOwner)
			attachTeamMember(t, client.Context(), team, secondOwner, models.TeamRoleOwner)

			target := secondOwner
			if removeFirst {
				target = firstOwner
			}
			before := membershipSnapshot(t, client)

			client.ActingAs(&firstOwner).
				Delete(client.Route("teams.members.destroy", "team", team.Slug, "user", target.ID)).
				AssertForbidden()

			after := membershipSnapshot(t, client)
			if !slices.Equal(before, after) {
				t.Fatalf("memberships changed")
			}
		})
	}
}

func TestAnOwnerCannotChangeOrRemoveMembershipBelongingToAnotherTeam(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	otherOwner := client.Create(factories.User)
	personal, err := owner.PersonalTeam(client.Context())
	if err != nil || personal == nil {
		t.Fatalf("personal team: %v", err)
	}
	before := membershipSnapshot(t, client)

	client.ActingAs(&owner).
		Patch(client.Route("teams.members.update", "team", personal.Slug, "user", otherOwner.ID), url.Values{"role": {"member"}}).
		AssertNotFound()

	client.ActingAs(&owner).
		Delete(client.Route("teams.members.destroy", "team", personal.Slug, "user", otherOwner.ID)).
		AssertNotFound()

	after := membershipSnapshot(t, client)
	if !slices.Equal(before, after) {
		t.Fatalf("memberships changed")
	}
}
