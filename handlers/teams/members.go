package teams

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

var errMembershipNotFound = errors.New("team membership not found")

type UpdateTeamMemberForm struct {
	Role string `json:"role"`
}

func (f *UpdateTeamMemberForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Role, rule.Required, rule.In(assignableRoleValues()...)),
	)
}

func UpdateMember(r *web.Request) *web.Response {
	team, err := loadActiveTeam(r)
	if err != nil {
		return web.Fail(err)
	}

	targetUserID, err := r.PathInt("user")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.CanUpdateTeamMember(&team)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdateTeamMemberForm]()
	if err != nil {
		return web.Fail(err)
	}

	actor := models.CurrentUser(r)
	err = db.Transaction(r, func(ctx context.Context) error {
		lockedUsers, err := model.Query[models.User]().
			WhereIn("id", uniqueSortedIDs(actor.ID, targetUserID)).
			OrderBy("id").
			LockForUpdate().
			Get(ctx)
		if err != nil {
			return fmt.Errorf("locking users for team %d member update: %w", team.ID, err)
		}

		lockedTeam, err := models.ActiveTeamsQuery().WhereEq("id", team.ID).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}

		memberships, err := model.Query[models.Membership]().
			WhereEq("team_id", lockedTeam.ID).
			OrderBy("id").
			LockForUpdate().
			Get(ctx)
		if err != nil {
			return fmt.Errorf("locking memberships for team %d: %w", lockedTeam.ID, err)
		}

		lockedActor, ok := findUser(lockedUsers, actor.ID)
		if !ok {
			return auth.Deny("")
		}
		if err := models.CanUpdateTeamMember(&lockedTeam)(ctx, &lockedActor); err != nil {
			return err
		}

		membership, ok := findMembership(memberships, targetUserID)
		if !ok {
			return errMembershipNotFound
		}

		if membership.Role == models.TeamRoleOwner && !hasAnotherOwner(memberships, targetUserID) {
			return auth.Deny("The last team owner cannot be demoted.")
		}

		return model.Update(ctx, membership, db.Values{"role": form.Role})
	})
	if err != nil {
		if errors.Is(err, errMembershipNotFound) {
			return web.Abort(http.StatusNotFound)
		}
		if _, ok := errors.AsType[*db.NotFoundError](err); ok {
			return web.Abort(http.StatusNotFound)
		}

		return web.Fail(err)
	}

	flashToast(r, "success", "Member role updated.")

	return web.RedirectRoute("teams.edit", "team", team.Slug)
}

func RemoveMember(r *web.Request) *web.Response {
	team, err := loadActiveTeam(r)
	if err != nil {
		return web.Fail(err)
	}

	targetUserID, err := r.PathInt("user")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.CanRemoveTeamMember(&team)); err != nil {
		return web.Fail(err)
	}

	actor := models.CurrentUser(r)
	err = db.Transaction(r, func(ctx context.Context) error {
		lockedUsers, err := model.Query[models.User]().
			WhereIn("id", uniqueSortedIDs(actor.ID, targetUserID)).
			OrderBy("id").
			LockForUpdate().
			Get(ctx)
		if err != nil {
			return fmt.Errorf("locking users for team %d member removal: %w", team.ID, err)
		}

		lockedTeam, err := models.ActiveTeamsQuery().WhereEq("id", team.ID).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}

		memberships, err := model.Query[models.Membership]().
			WhereEq("team_id", lockedTeam.ID).
			OrderBy("id").
			LockForUpdate().
			Get(ctx)
		if err != nil {
			return fmt.Errorf("locking memberships for team %d: %w", lockedTeam.ID, err)
		}

		lockedActor, ok := findUser(lockedUsers, actor.ID)
		if !ok {
			return auth.Deny("")
		}
		if err := models.CanRemoveTeamMember(&lockedTeam)(ctx, &lockedActor); err != nil {
			return err
		}

		membership, ok := findMembership(memberships, targetUserID)
		if !ok {
			return errMembershipNotFound
		}
		if membership.Role == models.TeamRoleOwner {
			return auth.Deny("The team owner cannot be removed.")
		}

		if err := model.Delete(ctx, membership); err != nil {
			return fmt.Errorf("deleting membership for user %d on team %d: %w", targetUserID, lockedTeam.ID, err)
		}

		lockedTarget, ok := findUser(lockedUsers, targetUserID)
		if !ok || !lockedTarget.IsCurrentTeam(lockedTeam) {
			return nil
		}

		personalTeam, err := lockedTarget.PersonalTeam(ctx)
		if err != nil {
			return err
		}
		if personalTeam != nil {
			if _, err := lockedTarget.SwitchTeam(ctx, *personalTeam); err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		if errors.Is(err, errMembershipNotFound) {
			return web.Abort(http.StatusNotFound)
		}
		if _, ok := errors.AsType[*db.NotFoundError](err); ok {
			return web.Abort(http.StatusNotFound)
		}

		return web.Fail(err)
	}

	flashToast(r, "success", "Member removed.")

	return web.RedirectRoute("teams.edit", "team", team.Slug)
}

func hasAnotherOwner(memberships []models.Membership, excludedUserID int64) bool {
	for _, membership := range memberships {
		if membership.Role == models.TeamRoleOwner && membership.UserID != excludedUserID {
			return true
		}
	}

	return false
}
