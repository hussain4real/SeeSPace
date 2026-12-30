package mails

import (
	"context"
	"fmt"
	"net/url"

	"go.laravel.com/mail"
	"go.laravel.com/urls"
)

type TeamInvitationMail struct {
	Code        string
	TeamName    string
	InviterName string
}

type teamInvitationData struct {
	TeamName    string
	InviterName string
	ActionURL   string
}

func (m TeamInvitationMail) Build(ctx context.Context) mail.Message {
	actionURL, err := urls.Route(ctx, "login", "invitation", m.Code)
	if err != nil {
		actionURL = urls.To(ctx, "/login?invitation="+url.QueryEscape(m.Code))
	}

	return mail.Message{
		Subject: fmt.Sprintf("You've been invited to join %s", m.TeamName),
		View:    "mails.team-invitation",
		Data: teamInvitationData{
			TeamName:    m.TeamName,
			InviterName: m.InviterName,
			ActionURL:   actionURL,
		},
	}
}
