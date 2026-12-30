package feature_test

import (
	"testing"

	"go.laravel.com/laraveltest"

	"app/tests"
)

func TestPrototypeIsAccessibleInLocalAndTestingEnvironments(t *testing.T) {
	for _, env := range []string{"testing", "local"} {
		t.Run(env, func(t *testing.T) {
			client := tests.New(t, laraveltest.Env(map[string]string{"APP_ENV": env}))
			client.Get("/design-prototype?screen=results").
				AssertOK().
				AssertInertia("prototype/Studio")
		})
	}
}

func TestPrototypeIsUnavailableOutsideDevelopmentEnvironments(t *testing.T) {
	for _, env := range []string{"production", "staging"} {
		t.Run(env, func(t *testing.T) {
			client := tests.New(t, laraveltest.Env(map[string]string{
				"APP_ENV": env,
				"APP_URL": "http://example.com",
			}))
			client.Get("/design-prototype").AssertNotFound()
		})
	}
}
