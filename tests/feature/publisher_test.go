package feature_test

import (
	"encoding/json/v2"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func intToStr(id int64) string {
	return strconv.FormatInt(id, 10)
}

func revisionPayload(overrides map[string]any) map[string]any {
	payload := map[string]any{
		"title":         "A new private draft",
		"description":   "PRIVATE-REVISION-SENTINEL",
		"purpose":       "rent",
		"city":          "Test City",
		"area":          "Test Area",
		"amount":        "1234567890123.4567",
		"currency":      "NGN",
		"rental_period": "month",
		"bedrooms":      2,
		"bathrooms":     1,
	}
	for k, v := range overrides {
		payload[k] = v
	}
	return payload
}

func publisherUser(t *testing.T, client *laraveltest.Client, pub models.Publisher) models.User {
	t.Helper()
	u, err := model.Find[models.User](client.Context(), *pub.UserID)
	if err != nil {
		t.Fatal(err)
	}
	return u
}

func nameReviewer(t *testing.T, client *laraveltest.Client, pub models.Publisher) models.User {
	t.Helper()
	reviewer := client.Create(factories.User)
	if err := db.Table("publisher_name_reviewers").Insert(client.Context(), db.Values{
		"publisher_id": pub.ID,
		"user_id":      reviewer.ID,
	}); err != nil {
		t.Fatal(err)
	}
	return reviewer
}

func requestPublisherName(t *testing.T, client *laraveltest.Client, owner *models.User, proposed string) int64 {
	t.Helper()
	res := client.ActingAs(owner).
		PostJSON("/publisher/name-requests", map[string]any{"proposed_name": proposed}).
		AssertStatus(http.StatusCreated).
		AssertHeader("Cache-Control", "no-store, private")
	var body map[string]any
	if err := json.Unmarshal([]byte(res.Body), &body); err != nil {
		t.Fatal(err)
	}
	return int64(body["request_id"].(float64))
}

func TestApprovedPublishersCreateAssetAndImmutableRevision(t *testing.T) {
	client := tests.New(t)
	pub := client.Create(factories.Publisher.State(factories.ApprovedPublisher))
	owner := publisherUser(t, client, pub)

	assetRes := client.ActingAs(&owner).
		PostJSON("/publisher/assets", map[string]any{
			"category":        "house",
			"private_address": "PRIVATE-ASSET",
		}).
		AssertStatus(http.StatusCreated).
		AssertHeader("Cache-Control", "no-store, private")
	var assetBody map[string]any
	if err := json.Unmarshal([]byte(assetRes.Body), &assetBody); err != nil {
		t.Fatal(err)
	}
	assetID := int64(assetBody["id"].(float64))

	listRes := client.ActingAs(&owner).
		PostJSON("/publisher/assets/"+intToStr(assetID)+"/listings", revisionPayload(nil)).
		AssertStatus(http.StatusCreated).
		AssertHeader("Cache-Control", "no-store, private")
	var listBody map[string]any
	if err := json.Unmarshal([]byte(listRes.Body), &listBody); err != nil {
		t.Fatal(err)
	}
	listingID := int64(listBody["id"].(float64))
	publicID := listBody["public_id"].(string)

	client.AssertDatabaseHas("property_assets", db.Values{
		"id":              assetID,
		"publisher_id":    pub.ID,
		"private_address": "PRIVATE-ASSET",
	})
	client.AssertDatabaseHas("listing_revisions", db.Values{
		"listing_id":   listingID,
		"price_units":  int64(12345678901234567),
		"submitted_by": owner.ID,
		"approved_at":  nil,
	})
	client.AssertDatabaseHas("listings", db.Values{
		"id":                 listingID,
		"public_revision_id": nil,
	})

	client.Get("/listings/" + publicID).AssertNotFound()

	// Show returns pending revision ID.
	showRes := client.ActingAs(&owner).GetJSON("/publisher/listings/" + intToStr(listingID)).AssertOK()
	var showBody map[string]any
	if err := json.Unmarshal([]byte(showRes.Body), &showBody); err != nil {
		t.Fatal(err)
	}
	if showBody["pending_revision_id"] == nil {
		t.Fatal("expected pending_revision_id on newly created listing")
	}
}

func TestEditingPublishedListingAppendsRevisionWithoutChangingLiveSnapshot(t *testing.T) {
	client := tests.New(t)
	ver := inertiaVersion(client)
	listing := client.Create(factories.PublishedListing)
	asset, _ := model.Find[models.PropertyAsset](client.Context(), listing.PropertyAssetID)
	pub, _ := model.Find[models.Publisher](client.Context(), asset.PublisherID)
	owner := publisherUser(t, client, pub)

	client.ActingAs(&owner).
		PostJSON("/publisher/listings/"+intToStr(listing.ID)+"/revisions", revisionPayload(nil)).
		AssertStatus(http.StatusCreated)

	client.AssertDatabaseCount("listing_revisions", 2)
	res := client.WithHeader("X-Inertia", "true").
		WithHeader("X-Inertia-Version", ver).
		Get("/listings/" + listing.PublicID.String()).
		AssertOK().
		AssertDontSee("PRIVATE-REVISION-SENTINEL")
	item := extractInertiaPage(t, res, true)["props"].(map[string]any)["listing"].(map[string]any)
	if item["title"] != "Courtyard house" {
		t.Fatalf("expected live title Courtyard house, got %v", item["title"])
	}
}

func TestMandateRevocationAndUnauthorizedIsolation(t *testing.T) {
	client := tests.New(t)
	client.Freeze()
	now := date.Now(client.Context())
	listing := client.Create(factories.PublishedListing)
	asset, _ := model.Find[models.PropertyAsset](client.Context(), listing.PropertyAssetID)
	ownerPub, _ := model.Find[models.Publisher](client.Context(), asset.PublisherID)
	owner := publisherUser(t, client, ownerPub)

	agentPub := client.Create(factories.Publisher.State(factories.ApprovedPublisher))
	agent := publisherUser(t, client, agentPub)
	mandate := client.Create(factories.AgentMandate.For(asset).For(agentPub), func(m *models.AgentMandate) {
		m.CanEdit = true
		m.CanWithdraw = true
	})

	client.ActingAs(&agent).
		PostJSON("/publisher/listings/"+intToStr(listing.ID)+"/revisions", revisionPayload(nil)).
		AssertStatus(http.StatusCreated)

	// Cross-asset forged mandate revocation returns 404.
	otherAsset := client.Create(factories.PropertyAsset.For(ownerPub))
	client.ActingAs(&owner).
		DeleteJSON("/publisher/assets/" + intToStr(otherAsset.ID) + "/mandates/" + intToStr(mandate.ID)).
		AssertNotFound()

	client.ActingAs(&owner).
		DeleteJSON("/publisher/assets/" + intToStr(asset.ID) + "/mandates/" + intToStr(mandate.ID)).
		AssertNoContent()
	client.AssertDatabaseHas("agent_mandates", db.Values{"id": mandate.ID, "revoked_at": now})

	denied := client.ActingAs(&agent).
		GetJSON("/publisher/listings/"+intToStr(listing.ID)).
		AssertNotFound().
		AssertHeader("Cache-Control", "no-store, private")
	guessed := client.ActingAs(&agent).
		GetJSON("/publisher/listings/999999").
		AssertNotFound()
	if denied.Body != `{"message":"Not found."}` || guessed.Body != denied.Body {
		t.Fatalf("expected identical minimal 404 JSON, got %q and %q", denied.Body, guessed.Body)
	}

	client.ActingAs(&agent).
		PostJSON("/publisher/listings/"+intToStr(listing.ID)+"/revisions", revisionPayload(nil)).
		AssertNotFound()
	client.ActingAs(&agent).
		DeleteJSON("/publisher/listings/" + intToStr(listing.ID) + "/publication").
		AssertNotFound()
	client.AssertDatabaseCount("listing_revisions", 2)
}

func TestOrdinaryUsersGuestsAndUnverifiedCannotManagePublisherResources(t *testing.T) {
	client := tests.New(t)
	listing := client.Create(factories.Listing)
	ordinary := client.Create(factories.User)
	unverified := client.Create(factories.User.State(factories.Unverified))
	client.Create(factories.Publisher.State(factories.ApprovedPublisher).For(unverified))

	client.Get("/publisher/listings/" + intToStr(listing.ID)).AssertRedirect("/login")
	client.PostJSON("/publisher/listings/"+intToStr(listing.ID)+"/revisions", revisionPayload(nil)).AssertStatus(http.StatusUnauthorized)
	client.DeleteJSON("/publisher/listings/" + intToStr(listing.ID) + "/publication").AssertStatus(http.StatusUnauthorized)

	client.ActingAs(&ordinary).
		PostJSON("/publisher/assets", map[string]any{"category": "house", "approved_at": date.Now(client.Context())}).
		AssertStatus(http.StatusForbidden)
	client.ActingAs(&unverified).
		PostJSON("/publisher/name-requests", map[string]any{"proposed_name": "Unverified"}).
		AssertStatus(http.StatusForbidden)

	client.AssertDatabaseCount("property_assets", 1)
	client.AssertDatabaseCount("listing_revisions", 0)
}

func TestForgedAuthorityAndInvalidRevisionPayloadsAreRejected(t *testing.T) {
	client := tests.New(t)
	listing := client.Create(factories.Listing)
	asset, _ := model.Find[models.PropertyAsset](client.Context(), listing.PropertyAssetID)
	pub, _ := model.Find[models.Publisher](client.Context(), asset.PublisherID)
	owner := publisherUser(t, client, pub)

	cases := []struct {
		name      string
		overrides map[string]any
		field     string
	}{
		{"publisher_id", map[string]any{"publisher_id": 5}, "publisher_id"},
		{"property_asset_id", map[string]any{"property_asset_id": 5}, "property_asset_id"},
		{"approved_at", map[string]any{"approved_at": "2026-11-12"}, "approved_at"},
		{"public_revision_id", map[string]any{"public_revision_id": 5}, "public_revision_id"},
		{"category", map[string]any{"category": "office"}, "category"},
		{"media", map[string]any{"media": []string{"/storage/private/evidence.jpg"}}, "media"},
		{"cover_image_id", map[string]any{"cover_image_id": "00000000-0000-4000-8000-000000000001"}, "cover_image_id"},
		{"cover_image_alt", map[string]any{"cover_image_alt": "Alt"}, "cover_image_alt"},
		{"two purposes", map[string]any{"purpose": "rent,sale"}, "purpose"},
		{"unsupported currency", map[string]any{"currency": "USD"}, "currency"},
		{"unsupported period", map[string]any{"rental_period": "week"}, "rental_period"},
		{"missing rent period", map[string]any{"rental_period": nil}, "rental_period"},
		{"sale with period", map[string]any{"purpose": "sale", "rental_period": "month"}, "rental_period"},
		{"zero amount", map[string]any{"amount": "0"}, "amount"},
		{"negative amount", map[string]any{"amount": "-1"}, "amount"},
		{"float amount", map[string]any{"amount": 1.25}, "amount"},
		{"exponent amount", map[string]any{"amount": "1e5"}, "amount"},
		{"excess precision", map[string]any{"amount": "1.12345"}, "amount"},
		{"overflow amount", map[string]any{"amount": "10000000000000"}, "amount"},
		{"size without unit", map[string]any{"size": "120.50"}, "size_unit"},
		{"unit without size", map[string]any{"size_unit": "sqm"}, "size"},
		{"bedrooms overflow", map[string]any{"bedrooms": 65536}, "bedrooms"},
		{"bathrooms overflow", map[string]any{"bathrooms": 65536}, "bathrooms"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res := client.ActingAs(&owner).
				PostJSON("/publisher/listings/"+intToStr(listing.ID)+"/revisions", revisionPayload(tc.overrides)).
				AssertStatus(http.StatusUnprocessableEntity)
			var body map[string]any
			if err := json.Unmarshal([]byte(res.Body), &body); err != nil {
				t.Fatalf("failed decoding 422 JSON: %v", err)
			}
			errs, ok := body["errors"].(map[string]any)
			if !ok || errs[tc.field] == nil {
				t.Fatalf("expected error on %q, got %s", tc.field, res.Body)
			}
		})
	}
	client.AssertDatabaseCount("listing_revisions", 0)

	// Zero counts remain valid for houses; null prohibited fields pass.
	client.ActingAs(&owner).
		PostJSON("/publisher/listings/"+intToStr(listing.ID)+"/revisions", revisionPayload(map[string]any{
			"bedrooms":           0,
			"bathrooms":          0,
			"public_revision_id": nil,
			"media":              []string{},
		})).
		AssertStatus(http.StatusCreated)
	client.AssertDatabaseHas("listing_revisions", db.Values{
		"listing_id": listing.ID,
		"bedrooms":   int32(0),
		"bathrooms":  int32(0),
	})

	// High representable room counts (32768..65535) persist without narrowing negative.
	client.ActingAs(&owner).
		PostJSON("/publisher/assets/"+intToStr(asset.ID)+"/listings", revisionPayload(map[string]any{
			"bedrooms":  65535,
			"bathrooms": 32768,
		})).
		AssertStatus(http.StatusCreated)
	client.AssertDatabaseHas("listing_revisions", db.Values{
		"bedrooms":  int32(65535),
		"bathrooms": int32(32768),
	})

	client.ActingAs(&owner).
		PostJSON("/publisher/listings/"+intToStr(listing.ID)+"/revisions", revisionPayload(map[string]any{
			"bedrooms":  32768,
			"bathrooms": 65535,
		})).
		AssertStatus(http.StatusCreated)
	client.AssertDatabaseHas("listing_revisions", db.Values{
		"listing_id": listing.ID,
		"bedrooms":   int32(32768),
		"bathrooms":  int32(65535),
	})

	// Land submissions reject house counts and accept sale with explicit size/unit.
	landAsset := client.Create(factories.PropertyAsset.For(pub), func(a *models.PropertyAsset) { a.Category = "land" })
	client.ActingAs(&owner).
		PostJSON("/publisher/assets/"+intToStr(landAsset.ID)+"/listings", revisionPayload(nil)).
		AssertStatus(http.StatusUnprocessableEntity).
		AssertSee("Bedroom and bathroom counts apply only to houses.")

	landRes := client.ActingAs(&owner).
		PostJSON("/publisher/assets/"+intToStr(landAsset.ID)+"/listings", revisionPayload(map[string]any{
			"purpose":       "sale",
			"rental_period": nil,
			"bedrooms":      nil,
			"bathrooms":     nil,
			"size":          "650.25",
			"size_unit":     "sqm",
		})).
		AssertStatus(http.StatusCreated)
	var landBody map[string]any
	_ = json.Unmarshal([]byte(landRes.Body), &landBody)
	client.AssertDatabaseHas("listing_revisions", db.Values{
		"listing_id":    int64(landBody["id"].(float64)),
		"purpose":       "sale",
		"category":      "land",
		"rental_period": nil,
		"size_unit":     "sqm",
		"bedrooms":      nil,
	})
}

func TestPublisherNameWorkflowReviewSupersedeAndIsolation(t *testing.T) {
	client := tests.New(t)
	client.Freeze()
	now := date.Now(client.Context())
	ver := inertiaVersion(client)

	pub := client.Create(factories.Publisher.State(factories.ApprovedPublisher), func(p *models.Publisher) {
		p.ApprovedDisplayName = new("Old public name")
		p.DisplayNameApprovedAt = new(now.Add(-24 * time.Hour))
	})
	owner := publisherUser(t, client, pub)
	reviewer := nameReviewer(t, client, pub)

	first := requestPublisherName(t, client, &owner, "PRIVATE FIRST")
	second := requestPublisherName(t, client, &owner, "Approved replacement")

	// Owner page shows review=false and current pending request.
	ownerPage := client.ActingAs(&owner).
		WithHeader("X-Inertia", "true").
		WithHeader("X-Inertia-Version", ver).
		Get("/publisher/display-name").
		AssertOK().
		AssertHeader("Cache-Control", "no-store, private")
	ownerProps := extractInertiaPage(t, ownerPage, true)["props"].(map[string]any)
	if ownerProps["review"] != false || ownerProps["approvedName"] != "Old public name" {
		t.Fatalf("unexpected owner display-name props: %v", ownerProps)
	}
	if ownerProps["pending"].(map[string]any)["proposed_name"] != "Approved replacement" {
		t.Fatalf("unexpected pending request: %v", ownerProps["pending"])
	}

	// Self-review and stranger review return 404.
	stranger := client.Create(factories.User)
	client.ActingAs(&owner).Get("/publisher/" + intToStr(pub.ID) + "/display-name/review").AssertNotFound()
	client.ActingAs(&stranger).Get("/publisher/" + intToStr(pub.ID) + "/display-name/review").AssertNotFound()
	client.ActingAs(&owner).PostJSON("/publisher/"+intToStr(pub.ID)+"/name-requests/"+intToStr(second)+"/review", map[string]any{"decision": "approve"}).AssertNotFound()

	// Team ownership grants NO review authority.
	teamOwner := client.Create(factories.User)
	team := client.Create(factories.Team)
	if err := model.Create(client.Context(), &models.Membership{TeamID: team.ID, UserID: teamOwner.ID, Role: models.TeamRoleOwner}); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &models.Membership{TeamID: team.ID, UserID: owner.ID, Role: models.TeamRoleMember}); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&teamOwner).PostJSON("/publisher/"+intToStr(pub.ID)+"/name-requests/"+intToStr(second)+"/review", map[string]any{"decision": "approve"}).AssertNotFound()

	// Reviewer page shows review=true.
	revPage := client.ActingAs(&reviewer).
		WithHeader("X-Inertia", "true").
		WithHeader("X-Inertia-Version", ver).
		Get("/publisher/"+intToStr(pub.ID)+"/display-name/review").
		AssertOK().
		AssertHeader("Cache-Control", "no-store, private")
	if extractInertiaPage(t, revPage, true)["props"].(map[string]any)["review"] != true {
		t.Fatal("expected review=true on reviewer page")
	}

	// Superseded request returns 409 JSON and 302 redirect with decision error for browser.
	client.ActingAs(&reviewer).
		PostJSON("/publisher/"+intToStr(pub.ID)+"/name-requests/"+intToStr(first)+"/review", map[string]any{"decision": "approve"}).
		AssertStatus(http.StatusConflict).
		AssertSee("This name request is no longer pending.")

	client.ActingAs(&reviewer).
		From("/publisher/"+intToStr(pub.ID)+"/display-name/review").
		Post("/publisher/"+intToStr(pub.ID)+"/name-requests/"+intToStr(first)+"/review", url.Values{"decision": {"approve"}}).
		AssertRedirect("/publisher/"+intToStr(pub.ID)+"/display-name/review").
		AssertInvalidMessage("decision", "This request has changed. Review the current proposal before deciding.")

	// Invalid decision returns 422.
	client.ActingAs(&reviewer).
		PostJSON("/publisher/"+intToStr(pub.ID)+"/name-requests/"+intToStr(second)+"/review", map[string]any{"decision": "publish"}).
		AssertStatus(http.StatusUnprocessableEntity)

	// Approve exact pending request ignores injected name field.
	client.ActingAs(&reviewer).
		PostJSON("/publisher/"+intToStr(pub.ID)+"/name-requests/"+intToStr(second)+"/review", map[string]any{"decision": "approve", "proposed_name": "ATTACKER"}).
		AssertOK().
		AssertSee(`"reviewed":true`)

	client.AssertDatabaseHas("publishers", db.Values{"id": pub.ID, "approved_display_name": "Approved replacement"})
	client.AssertDatabaseHas("publisher_audit_events", db.Values{"publisher_id": pub.ID, "event": "name_approved", "name_request_id": second})

	// Second decision on same request returns 409.
	client.ActingAs(&reviewer).
		PostJSON("/publisher/"+intToStr(pub.ID)+"/name-requests/"+intToStr(second)+"/review", map[string]any{"decision": "reject"}).
		AssertStatus(http.StatusConflict)

	// Invalid proposed_name values return 422.
	for _, bad := range []string{"", "   ", strings.Repeat("x", 161), "Name\nInjected"} {
		client.ActingAs(&owner).
			PostJSON("/publisher/name-requests", map[string]any{"proposed_name": bad}).
			AssertStatus(http.StatusUnprocessableEntity)
	}
}

func TestPublisherAccountClosureWithdrawsInventoryAndRetainsAudit(t *testing.T) {
	client := tests.New(t)
	client.FreezeSecond()
	pub := client.Create(factories.Publisher.State(factories.ApprovedPublisher))
	owner := publisherUser(t, client, pub)
	other := client.Create(factories.Publisher.State(factories.ApprovedPublisher))

	listing := client.Create(factories.PublishedListing.For(client.Create(factories.PropertyAsset.For(pub))))
	untouched := client.Create(factories.PublishedListing.For(client.Create(factories.PropertyAsset.For(other))))
	reqID := requestPublisherName(t, client, &owner, "PRIVATE CLOSED NAME")
	actorID := owner.ID

	if err := models.DeleteAccount(client.Context(), &owner); err != nil {
		t.Fatal(err)
	}

	client.Refresh(&listing)
	client.Refresh(&untouched)
	client.Refresh(&pub)
	if listing.WithdrawnAt == nil {
		t.Fatal("expected owned listing to be withdrawn on account closure")
	}
	if untouched.WithdrawnAt != nil {
		t.Fatal("expected unrelated publisher listing to remain active")
	}
	if pub.UserID != nil {
		t.Fatal("expected publisher user_id to be cleared on account closure")
	}
	client.AssertDatabaseHas("publisher_name_requests", db.Values{"id": reqID, "status": "cancelled"})
	client.AssertDatabaseHas("publisher_audit_events", db.Values{"publisher_id": pub.ID, "actor_id": actorID, "event": "account_closed"})
	client.Get("/listings/" + listing.PublicID.String()).AssertNotFound().AssertDontSee("PRIVATE CLOSED NAME")
}
