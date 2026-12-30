package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/commands"
	"app/database/factories"
	"app/mails"
	"app/models"
	"app/tests"
)

func TestTeamInvitationsCanBeCreatedAndQueued(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	owner := client.Create(factories.User)
	team := client.Create(factories.Team)
	attachTeamMember(t, client.Context(), team, owner, models.TeamRoleOwner)

	client.ActingAs(&owner).
		Post(client.Route("teams.invitations.store", "team", team.Slug), url.Values{
			"email": {"Invited@Example.com"},
			"role":  {"member"},
		}).
		AssertRedirect(client.Route("teams.edit", "team", team.Slug)).
		AssertOK().
		AssertFlash("toast", map[string]string{"type": "success", "message": "Invitation sent."})

	client.AssertDatabaseHas("team_invitations", db.Values{
		"team_id": team.ID,
		"email":   "invited@example.com",
		"role":    string(models.TeamRoleMember),
	})

	inv, err := model.Query[models.TeamInvitation]().
		WhereEq("team_id", team.ID).
		WhereEq("email", "invited@example.com").
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if inv.ExpiresAt == nil || inv.ExpiresAt.Before(date.Now(client.Context()).Add(71*time.Hour)) {
		t.Fatalf("unexpected expires_at: %v", inv.ExpiresAt)
	}

	emails.AssertQueued(func(m mails.TeamInvitationMail, email mail.QueuedEmail) bool {
		return m.Code == inv.Code &&
			m.TeamName == team.Name &&
			m.InviterName == owner.Name &&
			email.HasTo("invited@example.com") &&
			strings.Contains(email.HTML, "/login?invitation="+inv.Code) &&
			strings.Contains(email.Text, "/login?invitation="+inv.Code)
	})
}

func TestInvitationEmailUsesLoginRoute(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	team := client.Create(factories.Team)
	attachTeamMember(t, client.Context(), team, owner, models.TeamRoleOwner)
	inv := client.Create(factories.TeamInvitation.For(team).For(owner, "inviter"))

	email, err := mail.Render(client.Context(), mails.TeamInvitationMail{
		Code:        inv.Code,
		TeamName:    team.Name,
		InviterName: owner.Name,
	})
	if err != nil {
		t.Fatal(err)
	}

	wantURL := client.Route("login", "invitation", inv.Code)
	if !strings.Contains(email.HTML, wantURL) {
		t.Errorf("expected HTML body to contain %q", wantURL)
	}
	if !strings.Contains(strings.ToLower(email.Text), "dashboard") || !strings.Contains(strings.ToLower(email.Text), "log in") {
		t.Errorf("unexpected text body: %q", email.Text)
	}
}

func TestTeamInvitationsCanBeCreatedByAdmins(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	owner := client.Create(factories.User)
	admin := client.Create(factories.User)
	team := client.Create(factories.Team)
	attachTeamMember(t, client.Context(), team, owner, models.TeamRoleOwner)
	attachTeamMember(t, client.Context(), team, admin, models.TeamRoleAdmin)

	client.ActingAs(&admin).
		Post(client.Route("teams.invitations.store", "team", team.Slug), url.Values{
			"email": {"invited@example.com"},
			"role":  {"admin"},
		}).
		AssertRedirect(client.Route("teams.edit", "team", team.Slug))

	emails.AssertQueuedTimes[mails.TeamInvitationMail](1)
}

func TestTeamInvitationRoleCannotBeOwner(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	owner := client.Create(factories.User)
	team := client.Create(factories.Team)
	attachTeamMember(t, client.Context(), team, owner, models.TeamRoleOwner)

	client.ActingAs(&owner).
		PostJSON(client.Route("teams.invitations.store", "team", team.Slug), map[string]any{
			"email": "invited@example.com",
			"role":  "owner",
		}).
		AssertStatus(422).
		AssertInvalid("role")

	emails.AssertNothingSent()
}

func TestExistingTeamMembersAndDuplicatePendingInvitationsCannotBeInvited(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	owner := client.Create(factories.User)
	member := client.Create(factories.User, func(u *models.User) { u.Email = "member@example.com" })
	team := client.Create(factories.Team)
	attachTeamMember(t, client.Context(), team, owner, models.TeamRoleOwner)
	attachTeamMember(t, client.Context(), team, member, models.TeamRoleMember)

	client.ActingAs(&owner).
		PostJSON(client.Route("teams.invitations.store", "team", team.Slug), map[string]any{
			"email": "MEMBER@example.com",
			"role":  "member",
		}).
		AssertStatus(422).
		AssertInvalid("email")

	client.Create(factories.TeamInvitation.For(team).For(owner, "inviter").State(factories.ExpiresIn(24*time.Hour)), func(inv *models.TeamInvitation) {
		inv.Email = "pending@example.com"
	})

	client.ActingAs(&owner).
		PostJSON(client.Route("teams.invitations.store", "team", team.Slug), map[string]any{
			"email": "PENDING@example.com",
			"role":  "member",
		}).
		AssertStatus(422).
		AssertInvalid("email")

	// An expired invitation should not block sending a fresh one...
	client.Create(factories.TeamInvitation.For(team).For(owner, "inviter").State(factories.ExpiredInvitation), func(inv *models.TeamInvitation) {
		inv.Email = "expired@example.com"
	})
	client.ActingAs(&owner).
		Post(client.Route("teams.invitations.store", "team", team.Slug), url.Values{
			"email": {"expired@example.com"},
			"role":  {"member"},
		}).
		AssertRedirect(client.Route("teams.edit", "team", team.Slug))

	emails.AssertQueuedTimes[mails.TeamInvitationMail](1)
}

func TestTeamInvitationsCannotBeCreatedByMembers(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	member := client.Create(factories.User)
	team := client.Create(factories.Team)
	attachTeamMember(t, client.Context(), team, owner, models.TeamRoleOwner)
	attachTeamMember(t, client.Context(), team, member, models.TeamRoleMember)

	client.ActingAs(&member).
		Post(client.Route("teams.invitations.store", "team", team.Slug), url.Values{
			"email": {"invited@example.com"},
			"role":  {"member"},
		}).
		AssertForbidden()
}

func TestTeamInvitationsCanBeCancelledWithTeamScoping(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	otherOwner := client.Create(factories.User)
	team := client.Create(factories.Team)
	otherTeam := client.Create(factories.Team)
	attachTeamMember(t, client.Context(), team, owner, models.TeamRoleOwner)
	attachTeamMember(t, client.Context(), otherTeam, otherOwner, models.TeamRoleOwner)

	inv := client.Create(factories.TeamInvitation.For(team).For(owner, "inviter"))
	otherInv := client.Create(factories.TeamInvitation.For(otherTeam).For(otherOwner, "inviter"))

	client.ActingAs(&owner).
		Delete(client.Route("teams.invitations.destroy", "team", team.Slug, "invitation", otherInv.Code)).
		AssertNotFound()

	client.ActingAs(&owner).
		Delete(client.Route("teams.invitations.destroy", "team", team.Slug, "invitation", inv.Code)).
		AssertRedirect(client.Route("teams.edit", "team", team.Slug)).
		AssertOK().
		AssertFlash("toast", map[string]string{"type": "success", "message": "Invitation cancelled."})

	client.AssertDatabaseMissing("team_invitations", db.Values{"id": inv.ID})
	client.AssertDatabaseHas("team_invitations", db.Values{"id": otherInv.ID})
}

func TestTeamInvitationsCanBeAcceptedByUnverifiedUserCaseInsensitively(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	invited := client.Create(factories.User.State(factories.Unverified), func(u *models.User) {
		u.Email = "Invited@Example.com"
	})
	team := client.Create(factories.Team)
	attachTeamMember(t, client.Context(), team, owner, models.TeamRoleOwner)
	inv := client.Create(factories.TeamInvitation.For(team).For(owner, "inviter"), func(i *models.TeamInvitation) {
		i.Email = "invited@example.com"
		i.Role = models.TeamRoleMember
	})

	client.ActingAs(&invited).
		WithoutRedirects().
		Post(client.Route("invitations.accept", "invitation", inv.Code), nil).
		AssertRedirect(client.Route("dashboard", "current_team", team.Slug))

	client.Refresh(&invited)
	client.Refresh(&inv)
	belongs, err := invited.BelongsToTeam(client.Context(), team)
	if err != nil || !belongs {
		t.Fatalf("expected user to join team (belongs=%v err=%v)", belongs, err)
	}
	if inv.AcceptedAt == nil {
		t.Fatal("expected accepted_at to be set")
	}
	if invited.CurrentTeamID == nil || *invited.CurrentTeamID != team.ID {
		t.Fatalf("current_team_id = %v, want %d", invited.CurrentTeamID, team.ID)
	}
}

func TestTeamInvitationsCanBeDeclinedByInvitedUser(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	invited := client.Create(factories.User, func(u *models.User) { u.Email = "Invited@Example.com" })
	personal, err := invited.PersonalTeam(client.Context())
	if err != nil || personal == nil {
		t.Fatalf("personal team: %v", err)
	}
	team := client.Create(factories.Team)
	attachTeamMember(t, client.Context(), team, owner, models.TeamRoleOwner)
	inv := client.Create(factories.TeamInvitation.For(team).For(owner, "inviter"), func(i *models.TeamInvitation) {
		i.Email = "invited@example.com"
	})

	client.ActingAs(&invited).
		Delete(client.Route("invitations.decline", "invitation", inv.Code)).
		AssertRedirect(client.Route("dashboard", "current_team", personal.Slug)).
		AssertOK().
		AssertFlash("toast", map[string]string{"type": "success", "message": "Invitation declined."})

	client.AssertDatabaseMissing("team_invitations", db.Values{"id": inv.ID})
}

func TestInvalidInvitationsCannotBeAcceptedOrDeclined(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	invited := client.Create(factories.User, func(u *models.User) { u.Email = "invited@example.com" })
	uninvited := client.Create(factories.User, func(u *models.User) { u.Email = "uninvited@example.com" })
	team := client.Create(factories.Team)
	deletedTeam := client.Create(factories.Team.State(factories.Trashed))
	attachTeamMember(t, client.Context(), team, owner, models.TeamRoleOwner)
	attachTeamMember(t, client.Context(), deletedTeam, owner, models.TeamRoleOwner)

	pending := client.Create(factories.TeamInvitation.For(team).For(owner, "inviter"), func(i *models.TeamInvitation) {
		i.Email = "invited@example.com"
	})
	accepted := client.Create(factories.TeamInvitation.For(team).For(owner, "inviter").State(factories.AcceptedInvitation), func(i *models.TeamInvitation) {
		i.Email = "invited@example.com"
	})
	expired := client.Create(factories.TeamInvitation.For(team).For(owner, "inviter").State(factories.ExpiredInvitation), func(i *models.TeamInvitation) {
		i.Email = "invited@example.com"
	})
	onDeletedTeam := client.Create(factories.TeamInvitation.For(deletedTeam).For(owner, "inviter"), func(i *models.TeamInvitation) {
		i.Email = "invited@example.com"
	})

	client.ActingAs(&uninvited).PostJSON(client.Route("invitations.accept", "invitation", pending.Code), nil).AssertStatus(422).AssertInvalid("invitation")
	client.ActingAs(&uninvited).DeleteJSON(client.Route("invitations.decline", "invitation", pending.Code), nil).AssertStatus(422).AssertInvalid("invitation")
	client.ActingAs(&invited).DeleteJSON(client.Route("invitations.decline", "invitation", accepted.Code), nil).AssertStatus(422).AssertInvalid("invitation")
	client.ActingAs(&invited).PostJSON(client.Route("invitations.accept", "invitation", accepted.Code), nil).AssertStatus(422).AssertInvalid("invitation")
	client.ActingAs(&invited).PostJSON(client.Route("invitations.accept", "invitation", expired.Code), nil).AssertStatus(422).AssertInvalid("invitation")
	client.ActingAs(&invited).DeleteJSON(client.Route("invitations.decline", "invitation", expired.Code), nil).AssertStatus(422).AssertInvalid("invitation")
	client.ActingAs(&invited).PostJSON(client.Route("invitations.accept", "invitation", onDeletedTeam.Code), nil).AssertStatus(422).AssertInvalid("invitation")

	client.AssertDatabaseHas("team_invitations", db.Values{"id": pending.ID})
	client.AssertDatabaseHas("team_invitations", db.Values{"id": accepted.ID})
	client.AssertDatabaseHas("team_invitations", db.Values{"id": expired.ID})
	client.AssertDatabaseMissing("team_members", db.Values{"team_id": team.ID, "user_id": uninvited.ID})
	client.AssertDatabaseMissing("team_members", db.Values{"team_id": deletedTeam.ID, "user_id": invited.ID})
}

func TestDepartedAdminsInvitationCannotRepopulatePersonalTeamAfterOwnerDeletion(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	owner := client.Create(factories.User)
	admin := client.Create(factories.User)
	invitee := client.Create(factories.User)
	personal, err := owner.PersonalTeam(client.Context())
	if err != nil || personal == nil {
		t.Fatalf("personal team: %v", err)
	}
	attachTeamMember(t, client.Context(), *personal, admin, models.TeamRoleAdmin)

	client.ActingAs(&admin).
		Post(client.Route("teams.invitations.store", "team", personal.Slug), url.Values{
			"email": {invitee.Email},
			"role":  {"member"},
		}).
		AssertRedirect(client.Route("teams.edit", "team", personal.Slug))
	inv, err := model.Query[models.TeamInvitation]().WhereEq("team_id", personal.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&owner).
		Delete(client.Route("teams.members.destroy", "team", personal.Slug, "user", admin.ID)).
		AssertRedirect(client.Route("teams.edit", "team", personal.Slug))

	client.ActingAs(&owner).
		DeleteJSON(client.Route("profile.destroy"), map[string]any{"password": "password"}).
		AssertRedirect("/")

	client.AssertModelMissing(&owner)
	client.AssertModelExists(&inv)
	prevTeamID := invitee.CurrentTeamID

	client.ActingAs(&invitee).
		PostJSON(client.Route("invitations.accept", "invitation", inv.Code), nil).
		AssertStatus(422).
		AssertInvalid("invitation")

	client.AssertDatabaseCount("team_members", 2) // admin & invitee personal teams only
	client.Refresh(&inv)
	client.Refresh(&invitee)
	if inv.AcceptedAt != nil {
		t.Fatal("expected invitation to stay unaccepted")
	}
	if invitee.CurrentTeamID == nil || prevTeamID == nil || *invitee.CurrentTeamID != *prevTeamID {
		t.Fatalf("invitee current_team_id changed: %v vs %v", invitee.CurrentTeamID, prevTeamID)
	}
	emails.AssertQueuedTimes[mails.TeamInvitationMail](1)
}

func TestInvitationsFromRemovedOrDemotedAdminsCannotBeAcceptedWhileOwnerSurvives(t *testing.T) {
	for _, remove := range []bool{true, false} {
		t.Run(fmt.Sprintf("remove=%v", remove), func(t *testing.T) {
			client := tests.New(t)
			mailtest.New(client)
			owner := client.Create(factories.User)
			admin := client.Create(factories.User)
			invitee := client.Create(factories.User)
			personal, err := owner.PersonalTeam(client.Context())
			if err != nil || personal == nil {
				t.Fatalf("personal team: %v", err)
			}
			attachTeamMember(t, client.Context(), *personal, admin, models.TeamRoleAdmin)

			client.ActingAs(&admin).
				Post(client.Route("teams.invitations.store", "team", personal.Slug), url.Values{
					"email": {invitee.Email},
					"role":  {"member"},
				}).
				AssertRedirect(client.Route("teams.edit", "team", personal.Slug))
			inv, err := model.Query[models.TeamInvitation]().WhereEq("team_id", personal.ID).First(client.Context())
			if err != nil {
				t.Fatal(err)
			}

			if remove {
				client.ActingAs(&owner).
					Delete(client.Route("teams.members.destroy", "team", personal.Slug, "user", admin.ID)).
					AssertRedirect(client.Route("teams.edit", "team", personal.Slug))
			} else {
				client.ActingAs(&owner).
					Patch(client.Route("teams.members.update", "team", personal.Slug, "user", admin.ID), url.Values{"role": {"member"}}).
					AssertRedirect(client.Route("teams.edit", "team", personal.Slug))
			}

			client.ActingAs(&invitee).
				PostJSON(client.Route("invitations.accept", "invitation", inv.Code), nil).
				AssertStatus(422).
				AssertInvalidMessage("invitation", "This invitation is no longer authorized. Ask a current team owner to send a new invitation.")

			client.Refresh(&inv)
			if inv.AcceptedAt != nil {
				t.Fatal("expected invitation to remain unaccepted")
			}
		})
	}
}

func TestLegitimatePersonalTeamAcceptanceMakesLastOwnerDeletionUnsafe(t *testing.T) {
	client := tests.New(t)
	mailtest.New(client)
	owner := client.Create(factories.User)
	invitee := client.Create(factories.User)
	personal, err := owner.PersonalTeam(client.Context())
	if err != nil || personal == nil {
		t.Fatalf("personal team: %v", err)
	}

	client.ActingAs(&owner).
		Post(client.Route("teams.invitations.store", "team", personal.Slug), url.Values{
			"email": {invitee.Email},
			"role":  {"member"},
		}).
		AssertRedirect(client.Route("teams.edit", "team", personal.Slug))
	inv, err := model.Query[models.TeamInvitation]().WhereEq("team_id", personal.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&invitee).
		Post(client.Route("invitations.accept", "invitation", inv.Code), nil).
		AssertRedirect(client.Route("dashboard", "current_team", personal.Slug))

	client.ActingAs(&owner).
		DeleteJSON(client.Route("profile.destroy"), map[string]any{"password": "password"}).
		AssertStatus(422).
		AssertInvalid("account")

	client.AssertModelExists(&owner)
}

func TestPersonalOnlyDeletionBeforeAcceptanceCascadesOwnInvitation(t *testing.T) {
	client := tests.New(t)
	mailtest.New(client)
	owner := client.Create(factories.User)
	invitee := client.Create(factories.User)
	personal, err := owner.PersonalTeam(client.Context())
	if err != nil || personal == nil {
		t.Fatalf("personal team: %v", err)
	}

	client.ActingAs(&owner).
		Post(client.Route("teams.invitations.store", "team", personal.Slug), url.Values{
			"email": {invitee.Email},
			"role":  {"member"},
		}).
		AssertRedirect(client.Route("teams.edit", "team", personal.Slug))
	inv, err := model.Query[models.TeamInvitation]().WhereEq("team_id", personal.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&owner).
		DeleteJSON(client.Route("profile.destroy"), map[string]any{"password": "password"}).
		AssertRedirect("/")

	client.ActingAs(&invitee).
		Post(client.Route("invitations.accept", "invitation", inv.Code), nil).
		AssertNotFound()

	client.AssertModelMissing(&owner)
	client.AssertModelMissing(&inv)
}

func TestOwnerlessLegacyTeamsCannotIssueOrAcceptInvitations(t *testing.T) {
	for _, personal := range []bool{false, true} {
		t.Run(fmt.Sprintf("personal=%v", personal), func(t *testing.T) {
			client := tests.New(t)
			emails := mailtest.New(client)
			admin := client.Create(factories.User)
			invitee := client.Create(factories.User)
			team := client.Create(factories.Team, func(tm *models.Team) { tm.IsPersonal = personal })
			attachTeamMember(t, client.Context(), team, admin, models.TeamRoleAdmin)
			inv := client.Create(factories.TeamInvitation.For(team).For(admin, "inviter"), func(i *models.TeamInvitation) {
				i.Email = invitee.Email
				i.Role = models.TeamRoleMember
			})

			client.ActingAs(&admin).
				PostJSON(client.Route("teams.invitations.store", "team", team.Slug), map[string]any{
					"email": "new-invitation@example.test",
					"role":  "member",
				}).
				AssertStatus(422).
				AssertInvalid("email")

			client.ActingAs(&invitee).
				PostJSON(client.Route("invitations.accept", "invitation", inv.Code), nil).
				AssertStatus(422).
				AssertInvalidMessage("invitation", "This team has no owner and cannot accept new invitations or members.")

			client.Refresh(&inv)
			if inv.AcceptedAt != nil {
				t.Fatal("expected invitation to remain unaccepted")
			}
			emails.AssertNothingSent()
		})
	}
}

func TestCurrentAdminInvitationCanBeAcceptedWithSurvivingOwner(t *testing.T) {
	client := tests.New(t)
	mailtest.New(client)
	owner := client.Create(factories.User)
	admin := client.Create(factories.User)
	invitee := client.Create(factories.User)
	personal, err := owner.PersonalTeam(client.Context())
	if err != nil || personal == nil {
		t.Fatalf("personal team: %v", err)
	}
	attachTeamMember(t, client.Context(), *personal, admin, models.TeamRoleAdmin)

	client.ActingAs(&admin).
		Post(client.Route("teams.invitations.store", "team", personal.Slug), url.Values{
			"email": {invitee.Email},
			"role":  {"member"},
		}).
		AssertRedirect(client.Route("teams.edit", "team", personal.Slug))
	inv, err := model.Query[models.TeamInvitation]().WhereEq("team_id", personal.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&invitee).
		Post(client.Route("invitations.accept", "invitation", inv.Code), nil).
		AssertRedirect(client.Route("dashboard", "current_team", personal.Slug))

	belongs, err := invitee.BelongsToTeam(client.Context(), *personal)
	if err != nil || !belongs {
		t.Fatalf("expected invitee to belong to team (belongs=%v err=%v)", belongs, err)
	}
	client.Refresh(&inv)
	if inv.AcceptedAt == nil {
		t.Fatal("expected accepted_at to be set")
	}
}

func TestExpiredInvitationsArePrunedByScheduledCleanup(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(date.Now(client.Context()).Truncate(24 * time.Hour))

	owner := client.Create(factories.User)
	team := client.Create(factories.Team)
	attachTeamMember(t, client.Context(), team, owner, models.TeamRoleOwner)

	expired := client.Create(factories.TeamInvitation.For(team).For(owner, "inviter").State(factories.ExpiredInvitation))
	unexpired := client.Create(factories.TeamInvitation.For(team).For(owner, "inviter").State(factories.ExpiresIn(24 * time.Hour)))
	noExpiry := client.Create(factories.TeamInvitation.For(team).For(owner, "inviter"))

	if err := commands.PruneExpiredTeamInvitations(client.Context()); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseMissing("team_invitations", db.Values{"id": expired.ID})
	client.AssertDatabaseHas("team_invitations", db.Values{"id": unexpired.ID})
	client.AssertDatabaseHas("team_invitations", db.Values{"id": noExpiry.ID})
}
