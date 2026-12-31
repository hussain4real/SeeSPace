package feature_test

import (
	"testing"

	"app/tests"
)

func TestTheWelcomePageRenders(t *testing.T) {
	client := tests.New(t)

	res := client.Get("/").
		AssertOK().
		AssertHeader("Cache-Control", "no-store, private").
		AssertInertia("marketplace/Home").
		AssertPropCount("listings", 0).
		AssertPropMissing("auth").
		AssertPropMissing("teams").
		AssertPropMissing("currentTeam").
		AssertPropMissing("errors").
		AssertPropMissing("name").
		AssertPropMissing("sidebarOpen")

	page := extractInertiaPage(t, res, false)
	assertExactPropKeys(t, page, []string{"listings", "metadata"})
}
