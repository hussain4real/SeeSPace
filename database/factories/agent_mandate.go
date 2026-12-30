package factories

import (
	"time"

	"go.laravel.com/factory"

	"app/models"
)

var AgentMandate = factory.New(func(fake *factory.Faker) models.AgentMandate {
	now := fake.Now()

	return models.AgentMandate{
		CanEdit:     true,
		CanWithdraw: false,
		StartsAt:    now.Add(-24 * time.Hour),
		ExpiresAt:   now.Add(24 * time.Hour),
	}
}).For(PropertyAsset).For(Publisher.State(ApprovedPublisher))
