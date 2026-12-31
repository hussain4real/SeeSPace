package models

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/model"
)

type User struct {
	model.Model

	ID              int64                                       `json:"id"`
	Name            string                                      `json:"name"`
	Email           string                                      `json:"email"`
	EmailVerifiedAt *time.Time                                  `json:"email_verified_at"`
	Password        string                                      `json:"-"`
	RememberToken   *string                                     `json:"-"`
	TwoFactor       *crypt.Encrypted[auth.TwoFactorCredentials] `json:"-"`
	CurrentTeamID   *int64                                      `json:"current_team_id"`
	CreatedAt       time.Time                                   `json:"created_at"`
	UpdatedAt       time.Time                                   `json:"updated_at"`

	CurrentTeam     *Team        `json:"current_team,omitzero" model:"belongs_to,foreign_key=current_team_id"`
	Teams           []Team       `json:"teams,omitzero" model:"belongs_to_many,table=team_members,parent_column=user_id,related_column=team_id"`
	TeamMemberships []Membership `json:"team_memberships,omitzero" model:"has_many,foreign_key=user_id"`
	Publisher       *Publisher   `json:"publisher,omitzero" model:"has_one,foreign_key=user_id"`
}

var (
	_ auth.Authenticatable          = User{}
	_ auth.MustVerifyEmail          = User{}
	_ auth.TwoFactorAuthenticatable = User{}
)

func (u User) AuthIdentifier() string {
	return strconv.FormatInt(u.ID, 10)
}

func (u User) AuthPassword() string {
	return u.Password
}

func (u User) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}

	return *u.RememberToken
}

func (u User) HasVerifiedEmail() bool {
	return u.EmailVerifiedAt != nil
}

func (u User) EmailForVerification() string {
	return u.Email
}

func (u User) MailAddress() mail.Address {
	return mail.Address{Name: u.Name, Email: u.Email}
}

func (u User) TwoFactorAccount() string {
	return u.Email
}

func (u User) TwoFactorCredentials() *auth.TwoFactorCredentials {
	if u.TwoFactor == nil {
		return nil
	}

	return &u.TwoFactor.Value
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}

func PasswordRulesString(isProduction bool) string {
	if isProduction {
		return "minlength: 12; required: lower; required: upper; required: digit; required: special;"
	}

	return "minlength: 8;"
}

// LockUserForWrite acquires the user row lock inside an active transaction
// before locking teams or memberships so lock ordering stays deadlock-free...
func LockUserForWrite(ctx context.Context, userID int64) (User, error) {
	return model.Query[User]().WhereEq("id", userID).LockForUpdate().First(ctx)
}

func (u *User) ActiveTeams(ctx context.Context) ([]Team, error) {
	return ActiveTeamsQuery().
		Join("team_members", "team_members.team_id", "=", "teams.id").
		WhereEq("team_members.user_id", u.ID).
		OrderBy("teams.id").
		Get(ctx)
}

func (u *User) TeamRole(ctx context.Context, team Team) (TeamRole, bool, error) {
	membership, err := model.Query[Membership]().
		Join("teams", "teams.id", "=", "team_members.team_id").
		WhereEq("team_members.team_id", team.ID).
		WhereEq("team_members.user_id", u.ID).
		WhereNull("teams.deleted_at").
		First(ctx)
	if err != nil {
		if _, ok := errors.AsType[*db.NotFoundError](err); ok {
			return "", false, nil
		}

		return "", false, fmt.Errorf("looking up role for user %d on team %d: %w", u.ID, team.ID, err)
	}

	return membership.Role, true, nil
}

func (u *User) BelongsToTeam(ctx context.Context, team Team) (bool, error) {
	return model.Query[Membership]().
		Join("teams", "teams.id", "=", "team_members.team_id").
		WhereEq("team_members.team_id", team.ID).
		WhereEq("team_members.user_id", u.ID).
		WhereNull("teams.deleted_at").
		Exists(ctx)
}

func (u *User) IsCurrentTeam(team Team) bool {
	return u.CurrentTeamID != nil && *u.CurrentTeamID == team.ID
}

func (u *User) OwnsTeam(ctx context.Context, team Team) (bool, error) {
	role, ok, err := u.TeamRole(ctx, team)
	if err != nil {
		return false, err
	}

	return ok && role == TeamRoleOwner, nil
}

func (u *User) HasTeamPermission(ctx context.Context, team Team, permission TeamPermission) (bool, error) {
	role, ok, err := u.TeamRole(ctx, team)
	if err != nil {
		return false, err
	}

	return ok && role.HasPermission(permission), nil
}

func (u *User) ToTeamPermissions(ctx context.Context, team Team) (TeamPermissions, error) {
	role, ok, err := u.TeamRole(ctx, team)
	if err != nil {
		return TeamPermissions{}, err
	}
	if !ok {
		return TeamPermissions{}, nil
	}

	return TeamPermissions{
		CanUpdateTeam:       role.HasPermission(PermissionUpdateTeam),
		CanDeleteTeam:       role.HasPermission(PermissionDeleteTeam),
		CanAddMember:        role.HasPermission(PermissionAddMember),
		CanUpdateMember:     role.HasPermission(PermissionUpdateMember),
		CanRemoveMember:     role.HasPermission(PermissionRemoveMember),
		CanCreateInvitation: role.HasPermission(PermissionCreateInvitation),
		CanCancelInvitation: role.HasPermission(PermissionCancelInvitation),
	}, nil
}

func (u *User) ToUserTeam(ctx context.Context, team Team) (UserTeam, error) {
	role, ok, err := u.TeamRole(ctx, team)
	if err != nil {
		return UserTeam{}, err
	}

	var rolePtr, labelPtr *string
	if ok {
		r := string(role)
		l := role.Label()
		rolePtr = &r
		labelPtr = &l
	}
	isCurrent := u.IsCurrentTeam(team)

	return UserTeam{
		ID:         team.ID,
		Name:       team.Name,
		Slug:       team.Slug,
		IsPersonal: team.IsPersonal,
		Role:       rolePtr,
		RoleLabel:  labelPtr,
		IsCurrent:  &isCurrent,
	}, nil
}

func (u *User) ToUserTeams(ctx context.Context, includeCurrent bool) ([]UserTeam, error) {
	type teamRow struct {
		ID         int64    `db:"id"`
		Name       string   `db:"name"`
		Slug       string   `db:"slug"`
		IsPersonal bool     `db:"is_personal"`
		Role       TeamRole `db:"role"`
	}

	var rows []teamRow
	err := db.Table("teams").
		Select("teams.id", "teams.name", "teams.slug", "teams.is_personal", "team_members.role").
		Join("team_members", "team_members.team_id", "=", "teams.id").
		WhereEq("team_members.user_id", u.ID).
		WhereNull("teams.deleted_at").
		OrderBy("teams.id").
		GetInto(ctx, &rows)
	if err != nil {
		return nil, fmt.Errorf("loading teams for user %d: %w", u.ID, err)
	}

	teams := make([]UserTeam, 0, len(rows))
	for _, row := range rows {
		isCurrent := u.CurrentTeamID != nil && *u.CurrentTeamID == row.ID
		if !includeCurrent && isCurrent {
			continue
		}
		roleVal := string(row.Role)
		labelVal := row.Role.Label()
		current := isCurrent
		teams = append(teams, UserTeam{
			ID:         row.ID,
			Name:       row.Name,
			Slug:       row.Slug,
			IsPersonal: row.IsPersonal,
			Role:       &roleVal,
			RoleLabel:  &labelVal,
			IsCurrent:  &current,
		})
	}

	return teams, nil
}

func (u *User) PersonalTeam(ctx context.Context) (*Team, error) {
	team, err := ActiveTeamsQuery().
		Join("team_members", "team_members.team_id", "=", "teams.id").
		WhereEq("team_members.user_id", u.ID).
		WhereEq("team_members.role", string(TeamRoleOwner)).
		WhereEq("teams.is_personal", true).
		OrderBy("teams.id").
		First(ctx)
	if err != nil {
		if _, ok := errors.AsType[*db.NotFoundError](err); ok {
			return nil, nil
		}

		return nil, fmt.Errorf("loading personal team for user %d: %w", u.ID, err)
	}

	return &team, nil
}

func (u *User) FallbackTeam(ctx context.Context, excludingTeamID *int64) (*Team, error) {
	query := ActiveTeamsQuery().
		Join("team_members", "team_members.team_id", "=", "teams.id").
		WhereEq("team_members.user_id", u.ID)
	if excludingTeamID != nil {
		query = query.WhereNe("teams.id", *excludingTeamID)
	}

	team, err := query.
		OrderByRaw("LOWER(teams.name) ASC, teams.id ASC").
		First(ctx)
	if err != nil {
		if _, ok := errors.AsType[*db.NotFoundError](err); ok {
			return nil, nil
		}

		return nil, fmt.Errorf("loading fallback team for user %d: %w", u.ID, err)
	}

	return &team, nil
}

func (u *User) CurrentOrPersonalTeam(ctx context.Context) (*Team, error) {
	if u.CurrentTeamID != nil {
		team, err := ActiveTeamsQuery().
			Join("team_members", "team_members.team_id", "=", "teams.id").
			WhereEq("team_members.user_id", u.ID).
			WhereEq("teams.id", *u.CurrentTeamID).
			First(ctx)
		if err == nil {
			return &team, nil
		}
		if _, ok := errors.AsType[*db.NotFoundError](err); !ok {
			return nil, fmt.Errorf("loading current team for user %d: %w", u.ID, err)
		}
	}

	return u.PersonalTeam(ctx)
}

func (u *User) SwitchTeam(ctx context.Context, team Team) (bool, error) {
	belongs, err := u.BelongsToTeam(ctx, team)
	if err != nil {
		return false, err
	}
	if !belongs {
		return false, nil
	}

	if err := model.Update(ctx, u, db.Values{"current_team_id": team.ID}); err != nil {
		return false, fmt.Errorf("switching user %d to team %d: %w", u.ID, team.ID, err)
	}

	copied := team
	u.CurrentTeam = &copied

	return true, nil
}
