package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Publisher = factory.New(func(_ *factory.Faker) models.Publisher {
	return models.Publisher{}
}).For(User)

func ApprovedPublisher(fake *factory.Faker, publisher *models.Publisher) {
	publisher.ApprovedAt = new(fake.Now())
}

func RevokedPublisher(fake *factory.Faker, publisher *models.Publisher) {
	publisher.RevokedAt = new(fake.Now())
}
