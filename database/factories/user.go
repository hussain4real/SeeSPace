package factories

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/model"

	"app/models"
)

var User = factory.New(func(fake *factory.Faker) models.User {
	return models.User{
		Name:            fake.Name(),
		Email:           fake.Unique().Email(),
		EmailVerifiedAt: new(fake.Now()),
		Password:        fake.Password(),
	}
}).AfterCreating(func(ctx context.Context, user *models.User) error {
	_, err := models.CreateTeam(ctx, user, user.Name+"'s Team", true)

	return err
})

var UserWithTwoFactor = User.AfterCreating(func(ctx context.Context, user *models.User) error {
	creds, err := auth.GenerateTwoFactorCredentials(ctx)
	if err != nil {
		return err
	}
	encrypted := crypt.NewEncrypted(creds)

	return model.Update(ctx, user, db.Values{"two_factor": &encrypted})
})

func Unverified(_ *factory.Faker, user *models.User) {
	user.EmailVerifiedAt = nil
}
