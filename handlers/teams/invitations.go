package teams

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/mails"
	"app/models"
)

const invitationLifetime = 72 * time.Hour

var errInvitationNotFound = errors.New("team invitation not found")

type StoreInvitationForm struct {
	Email string `json:"email" transform:"lowercase"`
	Role  string `json:"role"`
}

func (f *StoreInvitationForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)),
		rule.Field(&f.Role, rule.Required, rule.In(assignableRoleValues()...)),
	)
}

func StoreInvitation(r *web.Request) *web.Response {
	team, err := loadActiveTeam(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.CanInviteTeamMember(&team)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[StoreInvitationForm]()
	if err != nil {
		return web.Fail(err)
	}

	type createdInvitation struct {
		invitation models.TeamInvitation
		teamName   string
	}

	user := models.CurrentUser(r)
	created, err := db.TransactionValue(r, func(ctx context.Context) (createdInvitation, error) {
		lockedUser, err := models.LockUserForWrite(ctx, user.ID)
		if err != nil {
			return createdInvitation{}, err
		}

		lockedTeam, err := models.ActiveTeamsQuery().WhereEq("id", team.ID).LockForUpdate().First(ctx)
		if err != nil {
			return createdInvitation{}, err
		}

		memberships, err := lockTeamMemberships(ctx, lockedTeam.ID)
		if err != nil {
			return createdInvitation{}, err
		}
		if !teamHasOwner(memberships) {
			return createdInvitation{}, inputError("email", "This team has no owner and cannot accept new invitations or members.")
		}

		if err := models.CanInviteTeamMember(&lockedTeam)(ctx, &lockedUser); err != nil {
			return createdInvitation{}, err
		}

		if err := ensureEmailCanBeInvited(ctx, lockedTeam.ID, form.Email, date.Now(ctx)); err != nil {
			return createdInvitation{}, err
		}

		expiresAt := date.Now(ctx).Add(invitationLifetime)
		inv := models.TeamInvitation{
			TeamID:    lockedTeam.ID,
			Email:     form.Email,
			Role:      models.TeamRole(form.Role),
			InvitedBy: lockedUser.ID,
			ExpiresAt: &expiresAt,
		}
		if err := model.Create(ctx, &inv); err != nil {
			return createdInvitation{}, fmt.Errorf("creating invitation for team %d: %w", lockedTeam.ID, err)
		}

		return createdInvitation{invitation: inv, teamName: lockedTeam.Name}, nil
	})
	if err != nil {
		if _, ok := errors.AsType[*db.NotFoundError](err); ok {
			return web.Abort(http.StatusNotFound)
		}

		return web.Fail(err)
	}

	if err := mail.To(mail.Addr(created.invitation.Email)).Queue(r, mails.TeamInvitationMail{
		Code:        created.invitation.Code,
		TeamName:    created.teamName,
		InviterName: user.Name,
	}); err != nil {
		return web.Fail(err)
	}

	flashToast(r, "success", "Invitation sent.")

	return web.RedirectRoute("teams.edit", "team", team.Slug)
}

func DestroyInvitation(r *web.Request) *web.Response {
	team, err := loadActiveTeam(r)
	if err != nil {
		return web.Fail(err)
	}

	invitation, err := loadInvitationByCode(r)
	if err != nil {
		return web.Fail(err)
	}
	if invitation.TeamID != team.ID {
		return web.Abort(http.StatusNotFound)
	}

	if err := auth.Authorize(r, models.CanCancelTeamInvitation(&team)); err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &invitation); err != nil {
		return web.Fail(err)
	}

	flashToast(r, "success", "Invitation cancelled.")

	return web.RedirectRoute("teams.edit", "team", team.Slug)
}

func AcceptInvitation(r *web.Request) *web.Response {
	invitation, err := loadInvitationByCode(r)
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	teamSlug, err := db.TransactionValue(r, func(ctx context.Context) (string, error) {
		lockedUsers, err := model.Query[models.User]().
			WhereIn("id", uniqueSortedIDs(user.ID, invitation.InvitedBy)).
			OrderBy("id").
			LockForUpdate().
			Get(ctx)
		if err != nil {
			return "", fmt.Errorf("locking users for invitation acceptance: %w", err)
		}

		lockedUser, ok := findUser(lockedUsers, user.ID)
		if !ok {
			return "", auth.Deny("")
		}

		lockedTeam, err := models.ActiveTeamsQuery().WhereEq("id", invitation.TeamID).LockForUpdate().First(ctx)
		if err != nil {
			if _, ok := errors.AsType[*db.NotFoundError](err); ok {
				return "", inputError("invitation", "This team has no owner and cannot accept new invitations or members.")
			}

			return "", err
		}

		lockedInvitation, err := model.Query[models.TeamInvitation]().
			WhereEq("id", invitation.ID).
			LockForUpdate().
			First(ctx)
		if err != nil {
			if _, ok := errors.AsType[*db.NotFoundError](err); ok {
				return "", errInvitationNotFound
			}

			return "", err
		}

		now := date.Now(ctx)
		if err := validateInvitationState(lockedInvitation, &lockedUser, now); err != nil {
			return "", err
		}

		memberships, err := lockTeamMemberships(ctx, lockedTeam.ID)
		if err != nil {
			return "", err
		}
		if !teamHasOwner(memberships) {
			return "", inputError("invitation", "This team has no owner and cannot accept new invitations or members.")
		}

		inviterMembership, ok := findMembership(memberships, lockedInvitation.InvitedBy)
		if !ok || !inviterMembership.Role.HasPermission(models.PermissionCreateInvitation) {
			return "", inputError("invitation", "This invitation is no longer authorized. Ask a current team owner to send a new invitation.")
		}

		if _, exists := findMembership(memberships, lockedUser.ID); !exists {
			membership := models.Membership{
				TeamID: lockedTeam.ID,
				UserID: lockedUser.ID,
				Role:   lockedInvitation.Role,
			}
			if err := model.Create(ctx, &membership); err != nil {
				return "", fmt.Errorf("creating membership for user %d on team %d: %w", lockedUser.ID, lockedTeam.ID, err)
			}
		}

		if err := model.Update(ctx, &lockedInvitation, db.Values{"accepted_at": now}); err != nil {
			return "", fmt.Errorf("marking invitation %d accepted: %w", lockedInvitation.ID, err)
		}

		if _, err := lockedUser.SwitchTeam(ctx, lockedTeam); err != nil {
			return "", err
		}
		user.CurrentTeamID = lockedUser.CurrentTeamID
		user.CurrentTeam = lockedUser.CurrentTeam

		return lockedTeam.Slug, nil
	})
	if err != nil {
		if errors.Is(err, errInvitationNotFound) {
			return web.Abort(http.StatusNotFound)
		}

		return web.Fail(err)
	}

	flashToast(r, "success", "Invitation accepted.")

	return web.RedirectRoute("dashboard", "current_team", teamSlug)
}

func DeclineInvitation(r *web.Request) *web.Response {
	invitation, err := loadInvitationByCode(r)
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	redirectTeamSlug, err := db.TransactionValue(r, func(ctx context.Context) (string, error) {
		lockedInvitation, err := model.Query[models.TeamInvitation]().
			WhereEq("id", invitation.ID).
			LockForUpdate().
			First(ctx)
		if err != nil {
			if _, ok := errors.AsType[*db.NotFoundError](err); ok {
				return "", errInvitationNotFound
			}

			return "", err
		}

		if err := validateInvitationState(lockedInvitation, user, date.Now(ctx)); err != nil {
			return "", err
		}

		if err := model.Delete(ctx, &lockedInvitation); err != nil {
			return "", fmt.Errorf("declining invitation %d: %w", lockedInvitation.ID, err)
		}

		team, err := user.CurrentOrPersonalTeam(ctx)
		if err != nil {
			return "", err
		}
		if team == nil {
			return "", nil
		}

		return team.Slug, nil
	})
	if err != nil {
		if errors.Is(err, errInvitationNotFound) {
			return web.Abort(http.StatusNotFound)
		}

		return web.Fail(err)
	}

	flashToast(r, "success", "Invitation declined.")

	if redirectTeamSlug == "" {
		return web.RedirectRoute("teams.index")
	}

	return web.RedirectRoute("dashboard", "current_team", redirectTeamSlug)
}

func loadInvitationByCode(r *web.Request) (models.TeamInvitation, error) {
	return model.Query[models.TeamInvitation]().WhereEq("code", r.PathValue("invitation")).First(r)
}

func lockTeamMemberships(ctx context.Context, teamID int64) ([]models.Membership, error) {
	memberships, err := model.Query[models.Membership]().
		WhereEq("team_id", teamID).
		OrderBy("id").
		LockForUpdate().
		Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("locking memberships for team %d: %w", teamID, err)
	}

	return memberships, nil
}

func teamHasOwner(memberships []models.Membership) bool {
	for _, membership := range memberships {
		if membership.Role == models.TeamRoleOwner {
			return true
		}
	}

	return false
}

func ensureEmailCanBeInvited(ctx context.Context, teamID int64, email string, now time.Time) error {
	normalized := strings.ToLower(strings.TrimSpace(email))

	isMember, err := db.Table("team_members").
		Join("users", "users.id", "=", "team_members.user_id").
		WhereEq("team_members.team_id", teamID).
		WhereRaw("LOWER(users.email) = ?", normalized).
		Exists(ctx)
	if err != nil {
		return fmt.Errorf("checking existing team membership for %s: %w", normalized, err)
	}
	if isMember {
		return inputError("email", "This user is already a member of the team.")
	}

	hasPending, err := db.Table("team_invitations").
		WhereEq("team_id", teamID).
		WhereRaw("LOWER(email) = ?", normalized).
		WhereNull("accepted_at").
		WhereGroup(func(q *db.Query) *db.Query {
			return q.WhereNull("expires_at").OrWhereGt("expires_at", now)
		}).
		Exists(ctx)
	if err != nil {
		return fmt.Errorf("checking pending team invitations for %s: %w", normalized, err)
	}
	if hasPending {
		return inputError("email", "An invitation has already been sent to this email address.")
	}

	return nil
}

func validateInvitationState(invitation models.TeamInvitation, user *models.User, now time.Time) error {
	if user == nil {
		return inputError("invitation", "This invitation was sent to a different email address.")
	}
	if invitation.IsAccepted() {
		return inputError("invitation", "This invitation has already been accepted.")
	}
	if invitation.IsExpired(now) {
		return inputError("invitation", "This invitation has expired.")
	}
	if !strings.EqualFold(invitation.Email, user.Email) {
		return inputError("invitation", "This invitation was sent to a different email address.")
	}

	return nil
}
