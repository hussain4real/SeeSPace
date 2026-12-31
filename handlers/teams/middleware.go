package teams

import (
	"errors"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/models"
)

type EnsureTeamMembership struct {
	MinimumRole models.TeamRole
}

func (m EnsureTeamMembership) Handle(r *web.Request, next web.Next) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return web.Abort(http.StatusForbidden)
	}

	currentTeamSlug := r.PathValue("current_team")
	slug := currentTeamSlug
	if slug == "" {
		slug = r.PathValue("team")
	}
	if slug == "" {
		return web.Abort(http.StatusForbidden)
	}

	team, err := models.ActiveTeamsQuery().WhereEq("slug", slug).First(r)
	if err != nil {
		if _, ok := errors.AsType[*db.NotFoundError](err); ok {
			return web.Abort(http.StatusForbidden)
		}

		return web.Fail(err)
	}

	role, ok, err := user.TeamRole(r, team)
	if err != nil {
		return web.Fail(err)
	}
	if !ok {
		return web.Abort(http.StatusForbidden)
	}

	if m.MinimumRole != "" && !role.IsAtLeast(m.MinimumRole) {
		return web.Abort(http.StatusForbidden)
	}

	if currentTeamSlug != "" && !user.IsCurrentTeam(team) {
		if _, err := user.SwitchTeam(r, team); err != nil {
			return web.Fail(err)
		}
	}

	return next(r)
}
