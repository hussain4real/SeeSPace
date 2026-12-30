package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var PropertyAsset = factory.New(func(_ *factory.Faker) models.PropertyAsset {
	return models.PropertyAsset{
		Category:       "house",
		PrivateAddress: new("PRIVATE-ADDRESS-SENTINEL"),
	}
}).For(Publisher.State(ApprovedPublisher))
