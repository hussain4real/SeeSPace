package routes

import (
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"app/handlers/teams"
)

func registerTeamRoutes(route *routing.Router, _ *config.Config) {
	authed := route.Middleware(auth.Authenticate{})
	authed.Post("/invitations/{invitation}/accept", teams.AcceptInvitation).Name("invitations.accept")
	authed.Delete("/invitations/{invitation}", teams.DeclineInvitation).Name("invitations.decline")

	verified := authed.Middleware(auth.RequireVerifiedEmail{})
	verified.Get("/settings/teams", teams.Index).Name("teams.index")
	verified.Post("/settings/teams", teams.Store).Name("teams.store")

	member := verified.Prefix("/settings/teams/{team}").Middleware(teams.EnsureTeamMembership{})
	member.Get("/", teams.Edit).Name("teams.edit")
	member.Patch("/", teams.Update).Name("teams.update")
	member.Delete("/", teams.Destroy).Name("teams.destroy")
	member.Post("/switch", teams.Switch).Name("teams.switch")
	member.Delete("/leave", teams.Leave).Name("teams.leave")
	member.Patch("/members/{user}", teams.UpdateMember).Where("user", routing.Number).Name("teams.members.update")
	member.Delete("/members/{user}", teams.RemoveMember).Where("user", routing.Number).Name("teams.members.destroy")
	member.Post("/invitations", teams.StoreInvitation).Name("teams.invitations.store")
	member.Delete("/invitations/{invitation}", teams.DestroyInvitation).Name("teams.invitations.destroy")
}
