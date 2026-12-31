package models

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"regexp"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/str"
)

type TeamPermission string

const (
	PermissionUpdateTeam       TeamPermission = "team:update"
	PermissionDeleteTeam       TeamPermission = "team:delete"
	PermissionAddMember        TeamPermission = "member:add"
	PermissionUpdateMember     TeamPermission = "member:update"
	PermissionRemoveMember     TeamPermission = "member:remove"
	PermissionCreateInvitation TeamPermission = "invitation:create"
	PermissionCancelInvitation TeamPermission = "invitation:cancel"
)

func AllTeamPermissions() []TeamPermission {
	return []TeamPermission{
		PermissionUpdateTeam,
		PermissionDeleteTeam,
		PermissionAddMember,
		PermissionUpdateMember,
		PermissionRemoveMember,
		PermissionCreateInvitation,
		PermissionCancelInvitation,
	}
}

type TeamRole string

const (
	TeamRoleOwner  TeamRole = "owner"
	TeamRoleAdmin  TeamRole = "admin"
	TeamRoleMember TeamRole = "member"
)

type TeamRoleOption struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

func ParseTeamRole(value string) (TeamRole, bool) {
	switch TeamRole(value) {
	case TeamRoleOwner, TeamRoleAdmin, TeamRoleMember:
		return TeamRole(value), true
	default:
		return "", false
	}
}

func (r TeamRole) Label() string {
	if r == "" {
		return ""
	}

	return strings.ToUpper(string(r[:1])) + string(r[1:])
}

func (r TeamRole) Level() int {
	switch r {
	case TeamRoleOwner:
		return 3
	case TeamRoleAdmin:
		return 2
	case TeamRoleMember:
		return 1
	default:
		return 0
	}
}

func (r TeamRole) Permissions() []TeamPermission {
	switch r {
	case TeamRoleOwner:
		return AllTeamPermissions()
	case TeamRoleAdmin:
		return []TeamPermission{
			PermissionUpdateTeam,
			PermissionCreateInvitation,
			PermissionCancelInvitation,
		}
	default:
		return nil
	}
}

func (r TeamRole) HasPermission(permission TeamPermission) bool {
	for _, allowed := range r.Permissions() {
		if allowed == permission {
			return true
		}
	}

	return false
}

func (r TeamRole) IsAtLeast(other TeamRole) bool {
	return r.Level() >= other.Level()
}

func AssignableTeamRoles() []TeamRoleOption {
	return []TeamRoleOption{
		{Value: string(TeamRoleAdmin), Label: TeamRoleAdmin.Label()},
		{Value: string(TeamRoleMember), Label: TeamRoleMember.Label()},
	}
}

type TeamPermissions struct {
	CanUpdateTeam       bool `json:"canUpdateTeam"`
	CanDeleteTeam       bool `json:"canDeleteTeam"`
	CanAddMember        bool `json:"canAddMember"`
	CanUpdateMember     bool `json:"canUpdateMember"`
	CanRemoveMember     bool `json:"canRemoveMember"`
	CanCreateInvitation bool `json:"canCreateInvitation"`
	CanCancelInvitation bool `json:"canCancelInvitation"`
}

type UserTeam struct {
	ID         int64   `json:"id"`
	Name       string  `json:"name"`
	Slug       string  `json:"slug"`
	IsPersonal bool    `json:"isPersonal"`
	Role       *string `json:"role"`
	RoleLabel  *string `json:"roleLabel"`
	IsCurrent  *bool   `json:"isCurrent,omitempty"`
}

type Team struct {
	model.Model

	ID         int64      `json:"id"`
	Name       string     `json:"name"`
	Slug       string     `json:"slug"`
	IsPersonal bool       `json:"is_personal" db:",default"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
	DeletedAt  *time.Time `json:"deleted_at"`

	Members     []User           `json:"members,omitzero" model:"belongs_to_many,table=team_members,parent_column=team_id,related_column=user_id"`
	Memberships []Membership     `json:"memberships,omitzero" model:"has_many,foreign_key=team_id"`
	Invitations []TeamInvitation `json:"invitations,omitzero" model:"has_many,foreign_key=team_id"`
}

func (Team) RouteKeyName() string {
	return "slug"
}

func ActiveTeamsQuery() *model.Builder[Team] {
	return model.Query[Team]().WhereNull("teams.deleted_at")
}

func (t *Team) Creating(ctx context.Context) error {
	if strings.TrimSpace(t.Slug) != "" {
		return nil
	}

	slug, err := GenerateUniqueTeamSlug(ctx, t.Name, nil)
	if err != nil {
		return err
	}
	t.Slug = slug

	return nil
}

func (t *Team) Updating(ctx context.Context, values db.Values) error {
	rawName, ok := values["name"]
	if !ok {
		return nil
	}
	newName, ok := rawName.(string)
	if !ok {
		return nil
	}

	// Read the stored name because model.Save passes the modified receiver...
	storedName, err := db.Table("teams").WhereEq("id", t.ID).Value[string](ctx, "name")
	if err != nil {
		return fmt.Errorf("reading current name for team %d: %w", t.ID, err)
	}
	if newName == storedName {
		return nil
	}

	slug, err := GenerateUniqueTeamSlug(ctx, newName, &t.ID)
	if err != nil {
		return err
	}
	values["slug"] = slug

	return nil
}

func (t *Team) Owner(ctx context.Context) (*User, error) {
	owner, err := model.Query[User]().
		Join("team_members", "team_members.user_id", "=", "users.id").
		WhereEq("team_members.team_id", t.ID).
		WhereEq("team_members.role", string(TeamRoleOwner)).
		OrderBy("team_members.id").
		First(ctx)
	if err != nil {
		if _, ok := errors.AsType[*db.NotFoundError](err); ok {
			return nil, nil
		}

		return nil, fmt.Errorf("loading owner for team %d: %w", t.ID, err)
	}

	return &owner, nil
}

// GenerateUniqueTeamSlug checks all teams including soft-deleted rows so slugs
// are never reused across deleted teams...
func GenerateUniqueTeamSlug(ctx context.Context, name string, ignoreTeamID *int64) (string, error) {
	defaultSlug := str.Slug(str.ASCII(name))

	query := db.Table("teams").
		WhereGroup(func(q *db.Query) *db.Query {
			return q.WhereEq("slug", defaultSlug).
				OrWhere("slug", "LIKE", defaultSlug+"-%")
		})
	if ignoreTeamID != nil {
		query = query.WhereNe("id", *ignoreTeamID)
	}

	existingSlugs, err := query.Pluck[string](ctx, "slug")
	if err != nil {
		return "", fmt.Errorf("querying existing team slugs: %w", err)
	}

	return pickUniqueSlug(defaultSlug, existingSlugs), nil
}

func pickUniqueSlug(defaultSlug string, existingSlugs []string) string {
	if len(existingSlugs) == 0 {
		return defaultSlug
	}

	suffixRe := regexp.MustCompile("^" + regexp.QuoteMeta(defaultSlug) + `-(\d+)$`)
	maxSuffix := 0
	for _, existing := range existingSlugs {
		if existing == defaultSlug {
			continue
		}
		if matches := suffixRe.FindStringSubmatch(existing); len(matches) == 2 {
			if n, err := strconv.Atoi(matches[1]); err == nil && n > maxSuffix {
				maxSuffix = n
			}
		}
	}

	return fmt.Sprintf("%s-%d", defaultSlug, maxSuffix+1)
}

type Membership struct {
	model.Model

	ID        int64     `json:"id"`
	TeamID    int64     `json:"team_id"`
	UserID    int64     `json:"user_id"`
	Role      TeamRole  `json:"role"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Team *Team `json:"team,omitzero" model:"belongs_to"`
	User *User `json:"user,omitzero" model:"belongs_to"`
}

func (Membership) TableName() string {
	return "team_members"
}

type TeamInvitation struct {
	model.Model

	ID         int64      `json:"id"`
	Code       string     `json:"code"`
	TeamID     int64      `json:"team_id"`
	Email      string     `json:"email"`
	Role       TeamRole   `json:"role"`
	InvitedBy  int64      `json:"invited_by"`
	ExpiresAt  *time.Time `json:"expires_at"`
	AcceptedAt *time.Time `json:"accepted_at"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`

	Team    *Team `json:"team,omitzero" model:"belongs_to"`
	Inviter *User `json:"inviter,omitzero" model:"belongs_to,foreign_key=invited_by"`
}

func (TeamInvitation) RouteKeyName() string {
	return "code"
}

func (i *TeamInvitation) Creating(_ context.Context) error {
	if i.Code != "" {
		return nil
	}

	code, err := generateInvitationCode(64)
	if err != nil {
		return err
	}
	i.Code = code

	return nil
}

func (i TeamInvitation) IsAccepted() bool {
	return i.AcceptedAt != nil
}

func (i TeamInvitation) IsExpired(now time.Time) bool {
	return i.ExpiresAt != nil && i.ExpiresAt.Before(now)
}

func (i TeamInvitation) IsPending(now time.Time) bool {
	return !i.IsAccepted() && !i.IsExpired(now)
}

const invitationAlphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"

func generateInvitationCode(length int) (string, error) {
	out := make([]byte, length)
	limit := big.NewInt(int64(len(invitationAlphabet)))
	for i := range out {
		n, err := rand.Int(rand.Reader, limit)
		if err != nil {
			return "", fmt.Errorf("generating team invitation code: %w", err)
		}
		out[i] = invitationAlphabet[n.Int64()]
	}

	return string(out), nil
}

func CanViewAnyTeam() auth.Ability[User] {
	return func(_ context.Context, _ *User) error {
		return nil
	}
}

func CanViewTeam(team *Team) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		ok, err := user.BelongsToTeam(ctx, *team)
		if err != nil {
			return err
		}

		return auth.Allow(ok)
	}
}

func CanCreateTeam() auth.Ability[User] {
	return func(_ context.Context, _ *User) error {
		return nil
	}
}

func CanUpdateTeam(team *Team) auth.Ability[User] {
	return requireTeamPermission(team, PermissionUpdateTeam)
}

func CanLeaveTeam(team *Team) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		if team.IsPersonal {
			return auth.Allow(false)
		}
		role, ok, err := user.TeamRole(ctx, *team)
		if err != nil {
			return err
		}

		return auth.Allow(ok && role != TeamRoleOwner)
	}
}

func CanAddTeamMember(team *Team) auth.Ability[User] {
	return requireTeamPermission(team, PermissionAddMember)
}

func CanUpdateTeamMember(team *Team) auth.Ability[User] {
	return requireTeamPermission(team, PermissionUpdateMember)
}

func CanRemoveTeamMember(team *Team) auth.Ability[User] {
	return requireTeamPermission(team, PermissionRemoveMember)
}

func CanInviteTeamMember(team *Team) auth.Ability[User] {
	return requireTeamPermission(team, PermissionCreateInvitation)
}

func CanCancelTeamInvitation(team *Team) auth.Ability[User] {
	return requireTeamPermission(team, PermissionCancelInvitation)
}

func CanDeleteTeam(team *Team) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		if team.IsPersonal {
			return auth.Allow(false)
		}
		ok, err := user.HasTeamPermission(ctx, *team, PermissionDeleteTeam)
		if err != nil {
			return err
		}

		return auth.Allow(ok)
	}
}

func requireTeamPermission(team *Team, permission TeamPermission) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		ok, err := user.HasTeamPermission(ctx, *team, permission)
		if err != nil {
			return err
		}

		return auth.Allow(ok)
	}
}
