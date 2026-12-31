package dashboard

import (
	"errors"
	"net/http"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
)

type PendingInvitationTeam struct {
	Name string `json:"name"`
	Slug string `json:"slug"`
}

type PendingInvitation struct {
	Code        string                `json:"code"`
	InviterName string                `json:"inviterName"`
	Team        PendingInvitationTeam `json:"team"`
}

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	slug := r.PathValue("current_team")

	team, err := models.ActiveTeamsQuery().WhereEq("teams.slug", slug).First(r)
	if err != nil {
		if _, ok := errors.AsType[*db.NotFoundError](err); ok {
			return web.Abort(http.StatusForbidden)
		}

		return web.Fail(err)
	}

	belongs, err := user.BelongsToTeam(r, team)
	if err != nil {
		return web.Fail(err)
	}
	if !belongs {
		return web.Abort(http.StatusForbidden)
	}

	switched := false
	if !user.IsCurrentTeam(team) {
		if _, err := user.SwitchTeam(r, team); err != nil {
			return web.Fail(err)
		}
		switched = true
	}

	type pendingInvitationRow struct {
		Code        string `db:"code"`
		InviterName string `db:"inviter_name"`
		TeamName    string `db:"team_name"`
		TeamSlug    string `db:"team_slug"`
	}

	var rows []pendingInvitationRow
	now := date.Now(r)
	err = db.Table("team_invitations").
		Select(
			"team_invitations.code",
			"users.name AS inviter_name",
			"teams.name AS team_name",
			"teams.slug AS team_slug",
		).
		Join("teams", "teams.id", "=", "team_invitations.team_id").
		Join("users", "users.id", "=", "team_invitations.invited_by").
		WhereRaw("LOWER(team_invitations.email) = ?", strings.ToLower(user.Email)).
		WhereNull("team_invitations.accepted_at").
		WhereNull("teams.deleted_at").
		WhereGroup(func(q *db.Query) *db.Query {
			return q.WhereNull("team_invitations.expires_at").
				OrWhere("team_invitations.expires_at", ">=", now)
		}).
		OrderByDesc("team_invitations.created_at").
		OrderByDesc("team_invitations.id").
		GetInto(r, &rows)
	if err != nil {
		return web.Fail(err)
	}

	pendingInvitations := make([]PendingInvitation, 0, len(rows))
	for _, row := range rows {
		pendingInvitations = append(pendingInvitations, PendingInvitation{
			Code:        row.Code,
			InviterName: row.InviterName,
			Team: PendingInvitationTeam{
				Name: row.TeamName,
				Slug: row.TeamSlug,
			},
		})
	}

	props := inertia.Props{
		"pendingInvitations": pendingInvitations,
	}
	// inertia.Middleware computes shared props before next(r), so override
	// team props here when visiting a different team switches current_team_id...
	if switched {
		currentTeam, err := user.ToUserTeam(r, team)
		if err != nil {
			return web.Fail(err)
		}
		teams, err := user.ToUserTeams(r, true)
		if err != nil {
			return web.Fail(err)
		}
		props["currentTeam"] = &currentTeam
		props["teams"] = teams
	}

	return inertia.Render("Dashboard", props)
}
