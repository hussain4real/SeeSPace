package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Team = factory.New(func(fake *factory.Faker) models.Team {
	return models.Team{
		Name:       fake.Unique().Company(),
		IsPersonal: false,
	}
})

func Personal(_ *factory.Faker, team *models.Team) {
	team.IsPersonal = true
}

func Trashed(fake *factory.Faker, team *models.Team) {
	team.DeletedAt = new(fake.Now())
}
