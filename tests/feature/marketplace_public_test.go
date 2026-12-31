package feature_test

import (
	"encoding/base64"
	"encoding/json/v2"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"slices"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"
	"uuid"

	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/vite"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

var scriptPageRe = regexp.MustCompile(`<script data-page="app" type="application/json">(.*?)</script>`)

type inertiaEnvelope struct {
	Component string         `json:"component"`
	Props     map[string]any `json:"props"`
	URL       string         `json:"url"`
	Version   string         `json:"version"`
	Flash     any            `json:"flash,omitempty"`
}

func inertiaVersion(client *laraveltest.Client) string {
	hash, _ := vite.From(client.Context()).ManifestHash()
	return hash
}

func extractInertiaPage(t *testing.T, res *webtest.Response, isJSON bool) map[string]any {
	t.Helper()
	raw := res.Body
	if !isJSON {
		match := scriptPageRe.FindStringSubmatch(raw)
		if len(match) < 2 {
			t.Fatalf("expected embedded Inertia page JSON in HTML, got:\n%s", raw[:min(len(raw), 500)])
		}
		raw = match[1]
	}

	var page map[string]any
	if err := json.Unmarshal([]byte(raw), &page); err != nil {
		t.Fatalf("failed decoding Inertia page JSON: %v\nbody: %s", err, raw)
	}
	return page
}

func assertExactPropKeys(t *testing.T, page map[string]any, want []string) {
	t.Helper()
	props, ok := page["props"].(map[string]any)
	if !ok {
		t.Fatalf("expected props object, got %T", page["props"])
	}
	got := make([]string, 0, len(props))
	for k := range props {
		got = append(got, k)
	}
	sort.Strings(got)
	wantSorted := slices.Clone(want)
	sort.Strings(wantSorted)
	if !slices.Equal(got, wantSorted) {
		t.Fatalf("prop keys mismatch: got %v, want %v", got, wantSorted)
	}
}

func publicFixture(client *laraveltest.Client, overrides ...func(*models.ListingRevision)) (models.Listing, models.ListingRevision) {
	listing := client.Create(factories.Listing)
	now := date.Now(client.Context())
	rev := client.Create(factories.ListingRevision.For(listing), func(r *models.ListingRevision) {
		r.ApprovedAt = &now
		for _, fn := range overrides {
			fn(r)
		}
	})
	if err := model.Update(client.Context(), &listing, db.Values{"public_revision_id": rev.ID}); err != nil {
		panic(err)
	}
	return listing, rev
}

func TestPublicResponsesExposeOnlyPublicContractWithPrivateState(t *testing.T) {
	client := tests.New(t)
	client.Freeze()
	ver := inertiaVersion(client)

	listing, _ := publicFixture(client)
	var asset models.PropertyAsset
	asset, err := model.Find[models.PropertyAsset](client.Context(), listing.PropertyAssetID)
	if err != nil {
		t.Fatal(err)
	}
	publisher, err := model.Find[models.Publisher](client.Context(), asset.PublisherID)
	if err != nil {
		t.Fatal(err)
	}
	if err := model.Update(client.Context(), &publisher, db.Values{"approved_display_name": "PRIVATE-SUBMITTED-DISPLAY-NAME"}); err != nil {
		t.Fatal(err)
	}
	pubUser, err := model.Find[models.User](client.Context(), *publisher.UserID)
	if err != nil {
		t.Fatal(err)
	}
	if err := model.Update(client.Context(), &pubUser, db.Values{"name": "PRIVATE-PUBLISHER-NAME", "email": "private-publisher@example.test"}); err != nil {
		t.Fatal(err)
	}
	client.Create(factories.ListingRevision.For(listing), func(r *models.ListingRevision) {
		r.Title = "PRIVATE-PENDING-TITLE"
		r.Description = "PRIVATE-PENDING-DESCRIPTION"
	})
	client.Create(factories.ListingRevision, func(r *models.ListingRevision) {
		r.Title = "PRIVATE-DRAFT-TITLE"
	})
	viewer := client.Create(factories.User, func(u *models.User) {
		u.Name = "PRIVATE-VIEWER-NAME"
		u.Email = "private-viewer@example.test"
	})
	team := client.Create(factories.Team, func(tm *models.Team) { tm.Name = "PRIVATE-TEAM-NAME" })
	if err := model.Create(client.Context(), &models.Membership{TeamID: team.ID, UserID: viewer.ID, Role: models.TeamRoleOwner}); err != nil {
		t.Fatal(err)
	}
	if err := model.Update(client.Context(), &viewer, db.Values{"current_team_id": team.ID}); err != nil {
		t.Fatal(err)
	}

	sentinels := []string{
		"PRIVATE-PUBLISHER-NAME", "private-publisher@example.test", "PRIVATE-ADDRESS-SENTINEL",
		"PRIVATE-SUBMITTED-DISPLAY-NAME", "PRIVATE-PENDING-TITLE", "PRIVATE-PENDING-DESCRIPTION",
		"PRIVATE-DRAFT-TITLE", "PRIVATE-VIEWER-NAME", "private-viewer@example.test",
		"PRIVATE-TEAM-NAME", "PRIVATE-FLASH-VALUE", "PRIVATE-SESSION-ERROR",
		"PRIVATE-OLD-INPUT", "PRIVATE-UNRECOGNIZED-QUERY",
	}

	surfaces := []struct {
		name      string
		path      string
		status    int
		component string
		keys      []string
		wantURL   string
	}{
		{"home", "/?private=PRIVATE-UNRECOGNIZED-QUERY", http.StatusOK, "marketplace/Home", []string{"listings", "metadata"}, "/"},
		{"results", "/listings?private=PRIVATE-UNRECOGNIZED-QUERY", http.StatusOK, "marketplace/Index", []string{"listings", "pagination", "filters", "options", "metadata"}, "/listings"},
		{"detail", "/listings/" + listing.PublicID.String() + "?private=PRIVATE-UNRECOGNIZED-QUERY", http.StatusOK, "marketplace/Show", []string{"listing", "metadata"}, "/listings/" + listing.PublicID.String()},
		{"not-found", "/listings/unknown?private=PRIVATE-UNRECOGNIZED-QUERY", http.StatusNotFound, "marketplace/NotFound", []string{}, "/listings/unavailable"},
		{"invalid", "/listings?purpose=invalid&private=PRIVATE-UNRECOGNIZED-QUERY", http.StatusUnprocessableEntity, "marketplace/InvalidFilters", []string{"filterErrors"}, "/listings"},
	}

	for _, signedIn := range []bool{false, true} {
		for _, tc := range surfaces {
			for _, asInertia := range []bool{false, true} {
				name := fmt.Sprintf("signedIn=%v/%s/inertia=%v", signedIn, tc.name, asInertia)
				t.Run(name, func(t *testing.T) {
					req := client.WithSession(map[string]any{
						"inertia.flash_data": map[string]string{"toast": `{"message":"PRIVATE-FLASH-VALUE"}`},
						"status":             "PRIVATE-FLASH-VALUE",
						"errors":             map[string]any{"private": "PRIVATE-SESSION-ERROR"},
						"_old_input":         map[string]any{"private": "PRIVATE-OLD-INPUT"},
					})
					if signedIn {
						req = req.ActingAs(&viewer)
					}
					if asInertia {
						req = req.WithHeader("X-Inertia", "true").WithHeader("X-Inertia-Version", ver)
					}

					res := req.Get(tc.path)
					res.AssertStatus(tc.status).
						AssertHeader("Cache-Control", "no-store, private").
						AssertHeader("Vary", "X-Inertia")
					if asInertia {
						res.AssertHeader("X-Inertia", "true")
					}
					for _, sentinel := range sentinels {
						res.AssertDontSee(sentinel)
					}

					page := extractInertiaPage(t, res, asInertia)
					if _, hasFlash := page["flash"]; hasFlash {
						t.Fatalf("unexpected flash key in public page payload: %v", page)
					}
					if page["component"] != tc.component {
						t.Fatalf("component mismatch: got %v, want %s", page["component"], tc.component)
					}
					if page["url"] != tc.wantURL {
						t.Fatalf("url mismatch: got %v, want %s", page["url"], tc.wantURL)
					}
					assertExactPropKeys(t, page, tc.keys)

					props := page["props"].(map[string]any)
					for _, forbidden := range []string{"auth", "user", "teams", "currentTeam", "name", "sidebarOpen", "status", "errors", "head"} {
						if _, exists := props[forbidden]; exists {
							t.Fatalf("forbidden prop %q leaked on %s", forbidden, tc.name)
						}
					}
					if tc.name == "detail" {
						item := props["listing"].(map[string]any)
						if len(item) != 15 {
							t.Fatalf("expected 15 listing keys, got %d: %v", len(item), item)
						}
						if item["publisher_display_name"] != nil {
							t.Fatalf("expected unapproved display name to be nil, got %v", item["publisher_display_name"])
						}
					}
				})
			}
		}
	}
}

func TestHomeShowsThreeLatestApprovedListings(t *testing.T) {
	client := tests.New(t)
	client.Freeze()
	now := date.Now(client.Context())
	ver := inertiaVersion(client)

	publicFixture(client, func(r *models.ListingRevision) {
		r.Title = "Older approved"
		r.ApprovedAt = new(now.Add(-24 * time.Hour))
	})
	latest, _ := publicFixture(client, func(r *models.ListingRevision) {
		r.Title = "Latest courtyard"
		r.ApprovedAt = new(now)
	})
	publicFixture(client, func(r *models.ListingRevision) {
		r.Title = "Second courtyard"
		r.ApprovedAt = new(now.Add(-time.Minute))
	})
	publicFixture(client, func(r *models.ListingRevision) {
		r.Title = "Third courtyard"
		r.ApprovedAt = new(now.Add(-2 * time.Minute))
	})
	withdrawn, _ := publicFixture(client, func(r *models.ListingRevision) {
		r.Title = "PRIVATE-WITHDRAWN-HOME"
	})
	if err := model.Update(client.Context(), &withdrawn, db.Values{"withdrawn_at": now}); err != nil {
		t.Fatal(err)
	}
	client.Create(factories.ListingRevision.For(latest), func(r *models.ListingRevision) {
		r.Title = "PRIVATE-PENDING-HOME"
	})

	viewer := client.Create(factories.User, func(u *models.User) { u.Name = "PRIVATE-HOME-VIEWER" })
	res := client.ActingAs(&viewer).
		WithHeader("X-Inertia", "true").
		WithHeader("X-Inertia-Version", ver).
		Get("/?private=PRIVATE-HOME-QUERY").
		AssertOK().
		AssertHeader("Cache-Control", "no-store, private").
		AssertDontSee("Older approved").
		AssertDontSee("PRIVATE-").
		AssertDontSee("publisher_id").
		AssertDontSee("private_address")

	page := extractInertiaPage(t, res, true)
	assertExactPropKeys(t, page, []string{"listings", "metadata"})
	props := page["props"].(map[string]any)
	listings := props["listings"].([]any)
	if len(listings) != 3 {
		t.Fatalf("expected 3 listings on home, got %d", len(listings))
	}
	first := listings[0].(map[string]any)
	if first["title"] != "Latest courtyard" {
		t.Fatalf("expected Latest courtyard first, got %v", first["title"])
	}
	meta := props["metadata"].(map[string]any)
	wantCanon := strings.TrimRight(config.From(client.Context()).App.URL, "/") + "/"
	if wantCanon == "/" {
		if !strings.HasSuffix(meta["canonical"].(string), "/") {
			t.Fatalf("unexpected canonical URL: %v", meta["canonical"])
		}
	} else if meta["canonical"] != wantCanon {
		t.Fatalf("canonical mismatch: got %v, want %s", meta["canonical"], wantCanon)
	}
}

func TestApprovedPublisherDisplayNameVisibility(t *testing.T) {
	client := tests.New(t)
	client.Freeze()
	now := date.Now(client.Context())
	ver := inertiaVersion(client)

	cases := []struct {
		name     string
		setName  *string
		setAt    *time.Time
		wantNull bool
	}{
		{"approved", new("Public <Courtyard> & Co"), new(now.Add(-time.Minute)), false},
		{"absent", nil, nil, true},
		{"submitted", new("Public <Courtyard> & Co"), nil, true},
		{"future", new("Public <Courtyard> & Co"), new(now.Add(time.Minute)), true},
		{"blank", new("   "), new(now.Add(-time.Minute)), true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			pub := client.Create(factories.Publisher.State(factories.ApprovedPublisher), func(p *models.Publisher) {
				p.ApprovedDisplayName = tc.setName
				p.DisplayNameApprovedAt = tc.setAt
			})
			asset := client.Create(factories.PropertyAsset.For(pub))
			listing := client.Create(factories.Listing.For(asset))
			rev := client.Create(factories.ListingRevision.For(listing), func(r *models.ListingRevision) {
				r.ApprovedAt = new(now.Add(-time.Minute))
			})
			if err := model.Update(client.Context(), &listing, db.Values{"public_revision_id": rev.ID}); err != nil {
				t.Fatal(err)
			}

			res := client.WithHeader("X-Inertia", "true").
				WithHeader("X-Inertia-Version", ver).
				Get("/listings/"+listing.PublicID.String()).
				AssertOK().
				AssertHeader("Cache-Control", "no-store, private")

			page := extractInertiaPage(t, res, true)
			item := page["props"].(map[string]any)["listing"].(map[string]any)
			if tc.wantNull {
				if item["publisher_display_name"] != nil {
					t.Fatalf("expected nil display name, got %v", item["publisher_display_name"])
				}
			} else if item["publisher_display_name"] != *tc.setName {
				t.Fatalf("expected %q, got %v", *tc.setName, item["publisher_display_name"])
			}

			// Cleanup for isolation inside subtests.
			_ = model.Update(client.Context(), &listing, db.Values{"withdrawn_at": now})
		})
	}
}

func TestProtectedStatesAndCrossRevisionSubstitutionReturnNeutral404(t *testing.T) {
	client := tests.New(t)
	client.Freeze()
	now := date.Now(client.Context())
	ver := inertiaVersion(client)

	states := []string{"draft", "pending", "withdrawn", "suspended", "revoked", "cross-revision"}
	for _, state := range states {
		t.Run(state, func(t *testing.T) {
			listing, _ := publicFixture(client)
			pending := client.Create(factories.ListingRevision.For(listing), func(r *models.ListingRevision) {
				r.Title = "PRIVATE-PENDING-TITLE"
			})
			otherListing, otherRev := publicFixture(client, func(r *models.ListingRevision) {
				r.Title = "Other listing"
			})
			_ = model.Update(client.Context(), &otherListing, db.Values{"withdrawn_at": now})

			switch state {
			case "draft":
				_, _ = db.Table("listings").WhereEq("id", listing.ID).Update(client.Context(), db.Values{"public_revision_id": nil})
			case "pending":
				_ = model.Update(client.Context(), &listing, db.Values{"public_revision_id": pending.ID})
			case "withdrawn":
				_ = model.Update(client.Context(), &listing, db.Values{"withdrawn_at": now})
			case "suspended":
				_ = model.Update(client.Context(), &listing, db.Values{"suspended_at": now})
			case "revoked":
				asset, _ := model.Find[models.PropertyAsset](client.Context(), listing.PropertyAssetID)
				_, _ = db.Table("publishers").WhereEq("id", asset.PublisherID).Update(client.Context(), db.Values{"revoked_at": now})
			case "cross-revision":
				_ = model.Update(client.Context(), &listing, db.Values{"public_revision_id": otherRev.ID})
			}

			missing := client.WithHeader("X-Inertia", "true").
				WithHeader("X-Inertia-Version", ver).
				Get("/listings/unknown").
				AssertNotFound().
				AssertHeader("Cache-Control", "no-store, private")

			res := client.WithHeader("X-Inertia", "true").
				WithHeader("X-Inertia-Version", ver).
				Get("/listings/"+listing.PublicID.String()).
				AssertNotFound().
				AssertHeader("Cache-Control", "no-store, private").
				AssertDontSee("Courtyard house").
				AssertDontSee("PRIVATE-PENDING-TITLE").
				AssertDontSee("Other listing")

			if res.Body != missing.Body {
				t.Fatalf("expected identical neutral 404 body:\ngot:  %s\nwant: %s", res.Body, missing.Body)
			}

			htmlRes := client.Get("/listings/" + listing.PublicID.String()).AssertNotFound()
			htmlRes.AssertSee(`<meta data-inertia="robots" name="robots" content="noindex">`)

			sitemap := client.Get("/sitemap.xml").AssertOK().AssertHeader("Cache-Control", "no-store, private")
			sitemap.AssertDontSee(listing.PublicID.String())
		})
	}
}

func TestApprovedPricingPublicFilteringAndBasisValidation(t *testing.T) {
	client := tests.New(t)
	client.Freeze()
	ver := inertiaVersion(client)

	month, _ := publicFixture(client, func(r *models.ListingRevision) {
		r.PriceUnits = 500000
		r.Currency = "NGN"
		r.RentalPeriod = new("month")
	})
	year, _ := publicFixture(client, func(r *models.ListingRevision) {
		r.PriceUnits = 100000
		r.Currency = "NGN"
		r.RentalPeriod = new("year")
	})
	sale, _ := publicFixture(client, func(r *models.ListingRevision) {
		r.Purpose = "sale"
		r.Category = "land"
		r.Currency = "NGN"
		r.RentalPeriod = nil
		r.Bedrooms = new(int32(3))
		r.Bathrooms = new(int32(2))
		r.Size = new(numeric.MustParse("650.25"))
		r.SizeUnit = new("sqm")
	})
	// Ineligible price bases.
	usd, _ := publicFixture(client, func(r *models.ListingRevision) { r.Currency = "USD" })
	week, _ := publicFixture(client, func(r *models.ListingRevision) { r.RentalPeriod = new("week") })
	salePeriod, _ := publicFixture(client, func(r *models.ListingRevision) {
		r.Purpose = "sale"
		r.RentalPeriod = new("month")
	})

	indexRes := client.WithHeader("X-Inertia", "true").
		WithHeader("X-Inertia-Version", ver).
		Get("/listings").
		AssertOK()
	indexPage := extractInertiaPage(t, indexRes, true)
	if len(indexPage["props"].(map[string]any)["listings"].([]any)) != 3 {
		t.Fatalf("expected 3 eligible NGN listings")
	}

	sitemap := client.Get("/sitemap.xml").AssertOK()
	for _, visible := range []models.Listing{month, year, sale} {
		client.Get("/listings/" + visible.PublicID.String()).AssertOK()
		sitemap.AssertSee(visible.PublicID.String())
	}
	for _, hidden := range []models.Listing{usd, week, salePeriod} {
		client.Get("/listings/" + hidden.PublicID.String()).AssertNotFound()
		sitemap.AssertDontSee(hidden.PublicID.String())
	}

	// Land listings always expose null bedrooms/bathrooms publicly.
	saleRes := client.WithHeader("X-Inertia", "true").
		WithHeader("X-Inertia-Version", ver).
		Get("/listings/" + sale.PublicID.String()).
		AssertOK()
	saleItem := extractInertiaPage(t, saleRes, true)["props"].(map[string]any)["listing"].(map[string]any)
	if saleItem["bedrooms"] != nil || saleItem["bathrooms"] != nil {
		t.Fatalf("expected null bedrooms/bathrooms on land, got %v / %v", saleItem["bedrooms"], saleItem["bathrooms"])
	}
	if saleItem["size"] != "650.25" || saleItem["size_unit"] != "sqm" {
		t.Fatalf("unexpected land size: %v %v", saleItem["size"], saleItem["size_unit"])
	}

	monthFiltered := client.WithHeader("X-Inertia", "true").
		WithHeader("X-Inertia-Version", ver).
		Get("/listings?purpose=rent&currency=NGN&rental_period=month&sort=price_asc").
		AssertOK()
	filteredList := extractInertiaPage(t, monthFiltered, true)["props"].(map[string]any)["listings"].([]any)
	if len(filteredList) != 1 || filteredList[0].(map[string]any)["reference"] != month.PublicID.String() {
		t.Fatalf("unexpected filtered monthly list: %v", filteredList)
	}
}

func TestInvalidDiscoveryFiltersReturn422(t *testing.T) {
	client := tests.New(t)
	ver := inertiaVersion(client)

	invalidCases := []struct {
		name  string
		query string
		field string
	}{
		{"unknown purpose", "purpose=both", "purpose"},
		{"unsupported currency", "currency=USD", "currency"},
		{"mixed price sorting", "sort=price_asc", "purpose"},
		{"rent without period", "purpose=rent&currency=NGN&min_price=1", "rental_period"},
		{"sale with period", "purpose=sale&rental_period=month", "rental_period"},
		{"land bedrooms", "category=land&bedrooms=2", "category"},
		{"inverted range", "purpose=sale&currency=NGN&min_price=5&max_price=2", "max_price"},
		{"large inverted range", "purpose=sale&currency=NGN&min_price=9999999999999.9999&max_price=9999999999999.9998", "max_price"},
		{"fraction precision", "min_price=1.12345", "min_price"},
		{"query injection", "sort=price+desc%3B+DROP+TABLE+users", "sort"},
		{"malformed cursor", "cursor=invalid", "cursor"},
		{"invalid date cursor", "cursor=" + base64.StdEncoding.EncodeToString([]byte(`{"published_at":"not-a-date","public_id":"00000000-0000-4000-8000-000000000001","_pointsToNextItems":true}`)), "cursor"},
		{"array cursor direction", "cursor=" + base64.StdEncoding.EncodeToString([]byte(`{"published_at":"2026-11-12 12:00:00","public_id":"00000000-0000-4000-8000-000000000001","_pointsToNextItems":[]}`)), "cursor"},
		{"string cursor direction", "cursor=" + base64.StdEncoding.EncodeToString([]byte(`{"published_at":"2026-11-12 12:00:00","public_id":"00000000-0000-4000-8000-000000000001","_pointsToNextItems":"true"}`)), "cursor"},
		{"null cursor direction", "cursor=" + base64.StdEncoding.EncodeToString([]byte(`{"published_at":"2026-11-12 12:00:00","public_id":"00000000-0000-4000-8000-000000000001","_pointsToNextItems":null}`)), "cursor"},
		{"numeric cursor direction", "cursor=" + base64.StdEncoding.EncodeToString([]byte(`{"published_at":"2026-11-12 12:00:00","public_id":"00000000-0000-4000-8000-000000000001","_pointsToNextItems":1}`)), "cursor"},
	}

	for _, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			res := client.GetJSON("/listings?"+tc.query).
				AssertStatus(http.StatusUnprocessableEntity).
				AssertHeader("Cache-Control", "no-store, private")

			var body map[string]any
			if err := json.Unmarshal([]byte(res.Body), &body); err != nil {
				t.Fatalf("failed decoding 422 JSON: %v", err)
			}
			if body["message"] != "Invalid search filters." {
				t.Fatalf("unexpected message: %v", body["message"])
			}
			errs, ok := body["errors"].(map[string]any)
			if !ok || errs[tc.field] == nil {
				t.Fatalf("expected error on field %q, got %v", tc.field, body["errors"])
			}
		})
	}

	// Inertia invalid filter visit returns 422 marketplace/InvalidFilters without private props.
	inertiaRes := client.WithHeader("X-Inertia", "true").
		WithHeader("X-Inertia-Version", ver).
		Get("/listings?purpose=invalid").
		AssertStatus(http.StatusUnprocessableEntity).
		AssertHeader("Cache-Control", "no-store, private")
	page := extractInertiaPage(t, inertiaRes, true)
	if page["component"] != "marketplace/InvalidFilters" || page["url"] != "/listings" {
		t.Fatalf("unexpected InvalidFilters page: %v", page)
	}
	assertExactPropKeys(t, page, []string{"filterErrors"})

	htmlRes := client.Get("/listings?purpose=invalid").AssertStatus(http.StatusUnprocessableEntity)
	htmlRes.AssertSee(`<meta data-inertia="robots" name="robots" content="noindex">`)
}

func TestCursorPaginationIsDeterministicAcrossInsertsAndPriceSorts(t *testing.T) {
	client := tests.New(t)
	client.Freeze()
	ver := inertiaVersion(client)

	expected := make([]string, 0, 15)
	for range 15 {
		l, _ := publicFixture(client)
		expected = append(expected, l.PublicID.String())
	}
	sort.Strings(expected)

	first := client.WithHeader("X-Inertia", "true").
		WithHeader("X-Inertia-Version", ver).
		Get("/listings?purpose=rent&city=Test%20City").
		AssertOK()
	firstPage := extractInertiaPage(t, first, true)
	firstProps := firstPage["props"].(map[string]any)
	firstRefs := extractReferences(firstProps["listings"].([]any))
	if !slices.Equal(firstRefs, expected[:12]) {
		t.Fatalf("page 1 mismatch:\ngot:  %v\nwant: %v", firstRefs, expected[:12])
	}

	// Newer insert must not duplicate or shift page 2.
	client.Travel(time.Second)
	publicFixture(client)

	nextURL := firstProps["pagination"].(map[string]any)["next"].(string)
	second := client.WithHeader("X-Inertia", "true").
		WithHeader("X-Inertia-Version", ver).
		Get(nextURL).
		AssertOK()
	secondProps := extractInertiaPage(t, second, true)["props"].(map[string]any)
	secondRefs := extractReferences(secondProps["listings"].([]any))
	if !slices.Equal(secondRefs, expected[12:]) {
		t.Fatalf("page 2 mismatch:\ngot:  %v\nwant: %v", secondRefs, expected[12:])
	}

	// Going backwards from page 2 returns page 1 cleanly.
	prevURL := secondProps["pagination"].(map[string]any)["previous"].(string)
	back := client.WithHeader("X-Inertia", "true").
		WithHeader("X-Inertia-Version", ver).
		Get(prevURL).
		AssertOK()
	backRefs := extractReferences(extractInertiaPage(t, back, true)["props"].(map[string]any)["listings"].([]any))
	if !slices.Equal(backRefs, expected[:12]) {
		t.Fatalf("back page mismatch:\ngot:  %v\nwant: %v", backRefs, expected[:12])
	}
}

func TestPriceSortingAndCursorOrdering(t *testing.T) {
	for _, tc := range []struct {
		sort string
		want []string
	}{
		{"price_asc", []string{"1.0000", "2.0000", "3.0000", "4.0000", "5.0000", "6.0000", "7.0000", "8.0000", "9.0000", "10.0000", "11.0000", "12.0000", "13.0000"}},
		{"price_desc", []string{"13.0000", "12.0000", "11.0000", "10.0000", "9.0000", "8.0000", "7.0000", "6.0000", "5.0000", "4.0000", "3.0000", "2.0000", "1.0000"}},
	} {
		t.Run(tc.sort, func(t *testing.T) {
			client := tests.New(t)
			ver := inertiaVersion(client)
			for i := 1; i <= 13; i++ {
				price := int64(i * 10000)
				publicFixture(client, func(r *models.ListingRevision) {
					r.PriceUnits = price
				})
			}

			first := client.WithHeader("X-Inertia", "true").
				WithHeader("X-Inertia-Version", ver).
				Get("/listings?sort=" + tc.sort + "&purpose=rent&currency=NGN&rental_period=month").
				AssertOK()
			firstProps := extractInertiaPage(t, first, true)["props"].(map[string]any)
			nextURL := firstProps["pagination"].(map[string]any)["next"].(string)

			second := client.WithHeader("X-Inertia", "true").
				WithHeader("X-Inertia-Version", ver).
				Get(nextURL).
				AssertOK()
			secondProps := extractInertiaPage(t, second, true)["props"].(map[string]any)

			var got []string
			for _, list := range [][]any{firstProps["listings"].([]any), secondProps["listings"].([]any)} {
				for _, item := range list {
					priceMap := item.(map[string]any)["price"].(map[string]any)
					got = append(got, priceMap["amount"].(string))
				}
			}
			if !slices.Equal(got, tc.want) {
				t.Fatalf("sorted amounts mismatch:\ngot:  %v\nwant: %v", got, tc.want)
			}
		})
	}
}

func TestMetadataEscapingAndInertiaVersionMismatch(t *testing.T) {
	client := tests.New(t)
	listing, _ := publicFixture(client, func(r *models.ListingRevision) {
		r.Title = `<script>alert("sentinel")</script>`
	})

	htmlRes := client.Get("/listings/"+listing.PublicID.String()+"?evidence=PRIVATE-QUERY-SENTINEL").
		AssertOK().
		AssertHeader("Cache-Control", "no-store, private").
		AssertDontSee("PRIVATE-QUERY-SENTINEL").
		AssertSee("&lt;script&gt;")
	if strings.Contains(htmlRes.Body, `<script>alert("sentinel")</script>`) {
		t.Fatal("unescaped script tag appeared in HTML")
	}
	for _, key := range []string{"description", "canonical", "og:title", "og:description", "og:url"} {
		htmlRes.AssertSee(`data-inertia="` + key + `"`)
	}

	// Mismatched Inertia version returns 409 Conflict with X-Inertia-Location.
	client.WithHeader("X-Inertia", "true").
		WithHeader("X-Inertia-Version", "stale-version-"+uuid.New().String()).
		Get("/listings/"+listing.PublicID.String()+"?private=PRIVATE-QUERY-SENTINEL").
		AssertStatus(http.StatusConflict).
		AssertHeader("Cache-Control", "no-store, private").
		AssertDontSee("PRIVATE-QUERY-SENTINEL")
}

func TestRequestNavigationIsolatesPublicAndPrivateURLsAndProps(t *testing.T) {
	client := tests.New(t)
	ver := inertiaVersion(client)
	user := client.Create(factories.User, func(u *models.User) { u.Name = "PRIVATE-NAVIGATION-USER" })

	pairs := []struct {
		publicURL   string
		wantPubURL  string
		pubStatus   int
		privateURL  string
		privateComp string
	}{
		{"/", "/", http.StatusOK, "/settings/profile", "settings/Profile"},
		{"/listings?city=Test%20City", "/listings?city=Test%20City", http.StatusOK, "/settings/teams", "teams/Index"},
		{"/listings/unknown", "/listings/unavailable", http.StatusNotFound, "/settings/appearance", "settings/Appearance"},
	}

	for _, p := range pairs {
		for _, asInertia := range []bool{false, true} {
			req := client.ActingAs(&user)
			if asInertia {
				req = req.WithHeader("X-Inertia", "true").WithHeader("X-Inertia-Version", ver)
			}

			first := req.Get(p.privateURL).AssertOK()
			if got := extractInertiaPage(t, first, asInertia)["url"]; got != p.privateURL {
				t.Fatalf("first URL mismatch: got %v, want %s", got, p.privateURL)
			}

			pub := req.Get(p.publicURL).AssertStatus(p.pubStatus).AssertDontSee("PRIVATE-NAVIGATION-USER")
			pubPage := extractInertiaPage(t, pub, asInertia)
			if pubPage["url"] != p.wantPubURL {
				t.Fatalf("public URL mismatch: got %v, want %s", pubPage["url"], p.wantPubURL)
			}
			pubProps := pubPage["props"].(map[string]any)
			for _, k := range []string{"auth", "teams", "currentTeam", "errors"} {
				if _, ok := pubProps[k]; ok {
					t.Fatalf("private prop %q leaked on %s", k, p.publicURL)
				}
			}

			last := req.Get(p.privateURL).AssertOK()
			lastPage := extractInertiaPage(t, last, asInertia)
			if lastPage["url"] != p.privateURL || lastPage["component"] != p.privateComp {
				t.Fatalf("private restore mismatch: %v", lastPage)
			}
			authMap := lastPage["props"].(map[string]any)["auth"].(map[string]any)
			userMap := authMap["user"].(map[string]any)
			if int64(userMap["id"].(float64)) != user.ID {
				t.Fatalf("expected restored auth user ID %d, got %v", user.ID, userMap["id"])
			}
		}
	}
}

func TestEmptyPricingConfigFailsClosed(t *testing.T) {
	origCurrencies := models.MarketplaceCurrencies
	origPeriods := models.MarketplaceRentalPeriods
	t.Cleanup(func() {
		models.MarketplaceCurrencies = origCurrencies
		models.MarketplaceRentalPeriods = origPeriods
	})

	client := tests.New(t)
	listing, _ := publicFixture(client)
	models.MarketplaceCurrencies = []string{}
	models.MarketplaceRentalPeriods = []string{}

	client.Get("/listings/" + listing.PublicID.String()).AssertNotFound()
	res := client.WithHeader("X-Inertia", "true").
		WithHeader("X-Inertia-Version", inertiaVersion(client)).
		Get("/listings").
		AssertOK()
	if len(extractInertiaPage(t, res, true)["props"].(map[string]any)["listings"].([]any)) != 0 {
		t.Fatal("expected 0 listings when pricing config is empty")
	}
}

func extractReferences(items []any) []string {
	out := make([]string, 0, len(items))
	for _, item := range items {
		out = append(out, item.(map[string]any)["reference"].(string))
	}
	return out
}

func TestRoomCountFilterBoundsDoNotOverflow(t *testing.T) {
	client := tests.New(t)
	ver := inertiaVersion(client)

	publicFixture(client, func(r *models.ListingRevision) {
		r.Category = "house"
		r.Bedrooms = new(int32(2))
		r.Bathrooms = new(int32(2))
	})
	high, _ := publicFixture(client, func(r *models.ListingRevision) {
		r.Category = "house"
		r.Bedrooms = new(int32(65535))
		r.Bathrooms = new(int32(32768))
	})

	for _, query := range []string{
		"category=house&bedrooms=65535",
		"category=house&bedrooms=32768",
		"category=house&bathrooms=32768",
	} {
		res := client.WithHeader("X-Inertia", "true").
			WithHeader("X-Inertia-Version", ver).
			Get("/listings?" + query).
			AssertOK()
		refs := extractReferences(extractInertiaPage(t, res, true)["props"].(map[string]any)["listings"].([]any))
		if !slices.Equal(refs, []string{high.PublicID.String()}) {
			t.Fatalf("query %q expected only %s, got %v", query, high.PublicID.String(), refs)
		}
	}

	for _, query := range []string{
		"category=house&bedrooms=65536",
		"category=house&bathrooms=65536",
	} {
		client.GetJSON("/listings?"+query).
			AssertStatus(http.StatusUnprocessableEntity).
			AssertHeader("Cache-Control", "no-store, private")
	}
}

func TestPublicMarketplaceSSRPreservesPrivacyAndHeadTags(t *testing.T) {
	var (
		mu       sync.Mutex
		requests []map[string]any
		mode     = "ok"
	)
	ssrServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/render" || r.Method != http.MethodPost {
			http.Error(w, "unexpected route", http.StatusNotFound)
			return
		}
		raw, _ := io.ReadAll(r.Body)
		var envelope map[string]any
		if err := json.Unmarshal(raw, &envelope); err != nil {
			http.Error(w, "bad json", http.StatusBadRequest)
			return
		}

		mu.Lock()
		requests = append(requests, envelope)
		currentMode := mode
		mu.Unlock()

		w.Header().Set("Content-Type", "application/json")
		switch currentMode {
		case "error":
			http.Error(w, "ssr failure", http.StatusInternalServerError)
		case "null":
			_, _ = w.Write([]byte("null"))
		default:
			component := envelope["component"].(string)
			resp := map[string]any{
				"head": []string{
					`<title data-inertia="">SSR Title Should Be Ignored</title>`,
					`<title>Plain SSR Title Should Be Ignored</title>`,
					`<meta inertia="description" name="description" content="SSR desc ignored">`,
					`<meta data-inertia="canonical" name="canonical" content="https://ignored.example">`,
					`<meta data-inertia="robots" name="robots" content="index,follow">`,
					`<meta data-inertia="ssr-extra" name="theme-color" content="#126447">`,
				},
				"body": `<div id="app" data-ssr-component="` + component + `"><h1>SSR ` + component + `</h1></div>`,
			}
			encoded, _ := json.Marshal(resp)
			_, _ = w.Write(encoded)
		}
	}))
	defer ssrServer.Close()

	client := tests.New(t, laraveltest.Env(map[string]string{
		"INERTIA_SSR":     "true",
		"INERTIA_SSR_URL": ssrServer.URL,
	}))
	listing, _ := publicFixture(client)
	ver := inertiaVersion(client)

	cases := []struct {
		name      string
		path      string
		status    int
		component string
		noIndex   bool
		propKeys  []string
	}{
		{"home", "/", http.StatusOK, "marketplace/Home", false, []string{"listings", "metadata"}},
		{"index", "/listings", http.StatusOK, "marketplace/Index", false, []string{"listings", "pagination", "filters", "options", "metadata"}},
		{"show", "/listings/" + listing.PublicID.String(), http.StatusOK, "marketplace/Show", false, []string{"listing", "metadata"}},
		{"not found", "/listings/unknown", http.StatusNotFound, "marketplace/NotFound", true, []string{}},
		{"invalid filters", "/listings?purpose=invalid", http.StatusUnprocessableEntity, "marketplace/InvalidFilters", true, []string{"filterErrors"}},
	}

	forbiddenTop := []string{"errors", "flash", "head", "auth", "teams"}
	forbiddenProps := []string{"auth", "user", "teams", "currentTeam", "name", "sidebarOpen", "status", "errors", "flash", "head"}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mu.Lock()
			before := len(requests)
			mu.Unlock()

			res := client.Get(tc.path).
				AssertStatus(tc.status).
				AssertHeader("Cache-Control", "no-store, private").
				AssertHeader("Vary", "X-Inertia").
				AssertSee(`data-ssr-component="` + tc.component + `"`).
				AssertSee(`<h1>SSR ` + tc.component + `</h1>`).
				AssertSee(`<meta data-inertia="ssr-extra" name="theme-color" content="#126447">`).
				AssertDontSee("SSR Title Should Be Ignored").
				AssertDontSee("Plain SSR Title Should Be Ignored").
				AssertDontSee(`<script data-page="app" type="application/json">`)

			if tc.noIndex {
				res.AssertSee(`<meta data-inertia="robots" name="robots" content="noindex">`).
					AssertDontSee("index,follow")
			} else {
				res.AssertDontSee("SSR desc ignored").
					AssertDontSee("https://ignored.example")
			}

			mu.Lock()
			if len(requests) != before+1 {
				mu.Unlock()
				t.Fatalf("expected 1 SSR request for %s, got %d", tc.path, len(requests)-before)
			}
			sent := requests[len(requests)-1]
			mu.Unlock()

			if sent["component"] != tc.component {
				t.Fatalf("SSR component mismatch: got %v want %s", sent["component"], tc.component)
			}
			for _, key := range forbiddenTop {
				if _, exists := sent[key]; exists {
					t.Fatalf("SSR envelope leaked top-level key %q: %v", key, sent)
				}
			}
			props, _ := sent["props"].(map[string]any)
			for _, key := range forbiddenProps {
				if _, exists := props[key]; exists {
					t.Fatalf("SSR props leaked key %q: %v", key, props)
				}
			}
			if len(props) != len(tc.propKeys) {
				t.Fatalf("SSR props mismatch: got %v want keys %v", props, tc.propKeys)
			}
			for _, key := range tc.propKeys {
				if _, exists := props[key]; !exists {
					t.Fatalf("SSR props missing key %q: %v", key, props)
				}
			}
		})
	}

	// X-Inertia visits must skip the SSR server.
	mu.Lock()
	beforeInertia := len(requests)
	mu.Unlock()
	client.WithHeader("X-Inertia", "true").
		WithHeader("X-Inertia-Version", ver).
		Get("/listings").
		AssertOK().
		AssertHeader("Cache-Control", "no-store, private")
	mu.Lock()
	afterInertia := len(requests)
	mu.Unlock()
	if afterInertia != beforeInertia {
		t.Fatalf("expected X-Inertia visit to skip SSR, got %d calls", afterInertia-beforeInertia)
	}

	// SSR 500 error and null body gracefully fall back to client mount.
	for _, fallbackMode := range []string{"error", "null"} {
		t.Run("fallback_"+fallbackMode, func(t *testing.T) {
			mu.Lock()
			mode = fallbackMode
			mu.Unlock()

			res := client.Get("/").
				AssertOK().
				AssertHeader("Cache-Control", "no-store, private").
				AssertHeader("Vary", "X-Inertia").
				AssertSee(`<div id="app"></div>`)
			page := extractInertiaPage(t, res, false)
			assertExactPropKeys(t, page, []string{"listings", "metadata"})
		})
	}
}
