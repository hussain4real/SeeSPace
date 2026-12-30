package teams

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type SaveTeamForm struct {
	Name string `json:"name"`
}

func (f *SaveTeamForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255), rule.Func(validateTeamName)),
	)
}

type DeleteTeamForm struct {
	Name string `json:"name"`
}

func (f *DeleteTeamForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required),
	)
}

type teamSummaryProp struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	Slug       string `json:"slug"`
	IsPersonal bool   `json:"isPersonal"`
}

type teamMemberProp struct {
	ID        int64   `json:"id"`
	Name      string  `json:"name"`
	Email     string  `json:"email"`
	Avatar    *string `json:"avatar"`
	Role      string  `json:"role"`
	RoleLabel string  `json:"role_label"`
}

type teamInvitationProp struct {
	Code      string `json:"code"`
	Email     string `json:"email"`
	Role      string `json:"role"`
	RoleLabel string `json:"role_label"`
	CreatedAt string `json:"created_at"`
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	teams, err := user.ToUserTeams(r, true)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("teams/Index", inertia.Props{
		"teams": teams,
	})
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.CanCreateTeam()); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[SaveTeamForm]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	team, err := models.CreateTeam(r, user, form.Name, false)
	if err != nil {
		return web.Fail(err)
	}

	flashToast(r, "success", "Team created.")

	return web.RedirectRoute("teams.edit", "team", team.Slug)
}

func Edit(r *web.Request) *web.Response {
	team, err := loadActiveTeam(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.CanViewTeam(&team)); err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	members, err := loadTeamMemberProps(r, team.ID)
	if err != nil {
		return web.Fail(err)
	}

	invitations, err := loadTeamInvitationProps(r, team.ID)
	if err != nil {
		return web.Fail(err)
	}

	permissions, err := user.ToTeamPermissions(r, team)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("teams/Edit", inertia.Props{
		"team": teamSummaryProp{
			ID:         team.ID,
			Name:       team.Name,
			Slug:       team.Slug,
			IsPersonal: team.IsPersonal,
		},
		"members":        members,
		"invitations":    invitations,
		"permissions":    permissions,
		"availableRoles": models.AssignableTeamRoles(),
	})
}

func Update(r *web.Request) *web.Response {
	team, err := loadActiveTeam(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.CanUpdateTeam(&team)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[SaveTeamForm]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	updated, err := db.TransactionValue(r, func(ctx context.Context) (models.Team, error) {
		lockedUser, err := models.LockUserForWrite(ctx, user.ID)
		if err != nil {
			return models.Team{}, err
		}

		lockedTeam, err := models.ActiveTeamsQuery().WhereEq("id", team.ID).LockForUpdate().First(ctx)
		if err != nil {
			return models.Team{}, err
		}

		if err := models.CanUpdateTeam(&lockedTeam)(ctx, &lockedUser); err != nil {
			return models.Team{}, err
		}

		if err := model.Update(ctx, &lockedTeam, db.Values{"name": form.Name}); err != nil {
			return models.Team{}, err
		}

		return model.Find[models.Team](ctx, lockedTeam.ID)
	})
	if err != nil {
		if _, ok := errors.AsType[*db.NotFoundError](err); ok {
			return web.Abort(http.StatusNotFound)
		}

		return web.Fail(err)
	}

	flashToast(r, "success", "Team updated.")

	return web.RedirectRoute("teams.edit", "team", updated.Slug)
}

func Destroy(r *web.Request) *web.Response {
	team, err := loadActiveTeam(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.CanDeleteTeam(&team)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[DeleteTeamForm]()
	if err != nil {
		return web.Fail(err)
	}
	if form.Name != team.Name {
		return web.Invalid("name", "The team name does not match.")
	}

	user := models.CurrentUser(r)
	if err := models.DeleteTeam(r, user, team, form.Name); err != nil {
		if _, ok := errors.AsType[*db.NotFoundError](err); ok {
			return web.Abort(http.StatusNotFound)
		}

		return web.Fail(err)
	}

	flashToast(r, "success", "Team deleted.")

	return web.RedirectRoute("teams.index")
}

func Switch(r *web.Request) *web.Response {
	team, err := loadActiveTeam(r)
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	err = db.Transaction(r, func(ctx context.Context) error {
		lockedUser, err := models.LockUserForWrite(ctx, user.ID)
		if err != nil {
			return err
		}

		lockedTeam, err := models.ActiveTeamsQuery().WhereEq("id", team.ID).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}

		switched, err := lockedUser.SwitchTeam(ctx, lockedTeam)
		if err != nil {
			return err
		}
		if !switched {
			return auth.Deny("")
		}

		user.CurrentTeamID = lockedUser.CurrentTeamID
		user.CurrentTeam = lockedUser.CurrentTeam

		return nil
	})
	if err != nil {
		if _, ok := errors.AsType[*db.NotFoundError](err); ok {
			return web.Abort(http.StatusForbidden)
		}

		return web.Fail(err)
	}

	return web.Back()
}

func Leave(r *web.Request) *web.Response {
	team, err := loadActiveTeam(r)
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	err = db.Transaction(r, func(ctx context.Context) error {
		lockedUser, err := models.LockUserForWrite(ctx, user.ID)
		if err != nil {
			return err
		}

		lockedTeam, err := models.ActiveTeamsQuery().WhereEq("id", team.ID).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}

		if _, err := model.Query[models.Membership]().
			WhereEq("team_id", lockedTeam.ID).
			OrderBy("id").
			LockForUpdate().
			Get(ctx); err != nil {
			return fmt.Errorf("locking memberships for team %d: %w", lockedTeam.ID, err)
		}

		if err := models.CanLeaveTeam(&lockedTeam)(ctx, &lockedUser); err != nil {
			return err
		}

		var fallback *models.Team
		if lockedUser.IsCurrentTeam(lockedTeam) {
			fallback, err = lockedUser.FallbackTeam(ctx, &lockedTeam.ID)
			if err != nil {
				return err
			}
		}

		if _, err := db.Table("team_members").
			WhereEq("team_id", lockedTeam.ID).
			WhereEq("user_id", lockedUser.ID).
			Delete(ctx); err != nil {
			return fmt.Errorf("removing user %d from team %d: %w", lockedUser.ID, lockedTeam.ID, err)
		}

		if fallback != nil {
			if _, err := lockedUser.SwitchTeam(ctx, *fallback); err != nil {
				return err
			}
			user.CurrentTeamID = lockedUser.CurrentTeamID
			user.CurrentTeam = lockedUser.CurrentTeam
		}

		return nil
	})
	if err != nil {
		if _, ok := errors.AsType[*db.NotFoundError](err); ok {
			return web.Abort(http.StatusNotFound)
		}

		return web.Fail(err)
	}

	flashToast(r, "success", fmt.Sprintf("You left the team \"%s\"", team.Name))

	return web.RedirectRoute("teams.index")
}

func validateTeamName(_ context.Context, field validation.Field) error {
	if err := models.ValidateTeamName(field.String()); err != nil {
		return field.Fail(err.Error())
	}

	return nil
}

func loadActiveTeam(r *web.Request) (models.Team, error) {
	return models.ActiveTeamsQuery().WhereEq("slug", r.PathValue("team")).First(r)
}

func loadTeamMemberProps(ctx context.Context, teamID int64) ([]teamMemberProp, error) {
	type memberRow struct {
		ID    int64           `db:"id"`
		Name  string          `db:"name"`
		Email string          `db:"email"`
		Role  models.TeamRole `db:"role"`
	}

	var rows []memberRow
	err := db.Table("team_members").
		Select("users.id", "users.name", "users.email", "team_members.role").
		Join("users", "users.id", "=", "team_members.user_id").
		WhereEq("team_members.team_id", teamID).
		OrderBy("team_members.id").
		GetInto(ctx, &rows)
	if err != nil {
		return nil, fmt.Errorf("loading members for team %d: %w", teamID, err)
	}

	members := make([]teamMemberProp, 0, len(rows))
	for _, row := range rows {
		members = append(members, teamMemberProp{
			ID:        row.ID,
			Name:      row.Name,
			Email:     row.Email,
			Avatar:    nil,
			Role:      string(row.Role),
			RoleLabel: row.Role.Label(),
		})
	}

	return members, nil
}

func loadTeamInvitationProps(ctx context.Context, teamID int64) ([]teamInvitationProp, error) {
	rows, err := model.Query[models.TeamInvitation]().
		WhereEq("team_id", teamID).
		WhereNull("accepted_at").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("loading invitations for team %d: %w", teamID, err)
	}

	invitations := make([]teamInvitationProp, 0, len(rows))
	for _, row := range rows {
		invitations = append(invitations, teamInvitationProp{
			Code:      row.Code,
			Email:     row.Email,
			Role:      string(row.Role),
			RoleLabel: row.Role.Label(),
			CreatedAt: row.CreatedAt.UTC().Format(time.RFC3339),
		})
	}

	return invitations, nil
}

func flashToast(r *web.Request, toastType, message string) {
	inertia.Flash(r, "toast", map[string]string{
		"type":    toastType,
		"message": message,
	})
}

func inputError(field, message string) error {
	return &web.InputError{
		Fields: validation.Errors{
			{Field: field, Messages: []string{message}},
		},
	}
}

func assignableRoleValues() []string {
	options := models.AssignableTeamRoles()
	values := make([]string, len(options))
	for i, option := range options {
		values[i] = option.Value
	}

	return values
}

func uniqueSortedIDs(ids ...int64) []int64 {
	sorted := slices.Clone(ids)
	slices.Sort(sorted)

	return slices.Compact(sorted)
}

func findUser(users []models.User, id int64) (models.User, bool) {
	for _, user := range users {
		if user.ID == id {
			return user, true
		}
	}

	return models.User{}, false
}

func findMembership(memberships []models.Membership, userID int64) (*models.Membership, bool) {
	for i := range memberships {
		if memberships[i].UserID == userID {
			return &memberships[i], true
		}
	}

	return nil, false
}
