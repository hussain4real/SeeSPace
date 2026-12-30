package factories

import (
	"time"

	"go.laravel.com/factory"

	"app/models"
)

var TeamInvitation = factory.New(func(fake *factory.Faker) models.TeamInvitation {
	return models.TeamInvitation{
		Email: fake.Unique().Email(),
		Role:  models.TeamRoleMember,
	}
}).For(Team).For(User, "inviter")

func AcceptedInvitation(fake *factory.Faker, invitation *models.TeamInvitation) {
	invitation.AcceptedAt = new(fake.Now())
}

func ExpiredInvitation(fake *factory.Faker, invitation *models.TeamInvitation) {
	invitation.ExpiresAt = new(fake.Now().Add(-24 * time.Hour))
}

func ExpiresIn(duration time.Duration) func(*factory.Faker, *models.TeamInvitation) {
	return func(fake *factory.Faker, invitation *models.TeamInvitation) {
		invitation.ExpiresAt = new(fake.Now().Add(duration))
	}
}
