<?php

use App\Http\Middleware\HandleInertiaRequests;
use App\Models\Listing;
use App\Models\ListingRevision;
use App\Models\PropertyAsset;
use App\Models\Publisher;
use App\Models\User;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\Http;
use Inertia\Testing\AssertableInertia as Assert;

beforeEach(function () {
    $this->withHeader('X-Inertia-Version', (new HandleInertiaRequests)->version(Request::create('/')));
});

test('empty migrated inventory renders public discovery without external services', function (bool $signedIn) {
    if ($signedIn) {
        $this->actingAs(User::factory()->create());
    }
    Http::preventStrayRequests();

    foreach ([route('home'), route('marketplace.index')] as $url) {
        $this->get($url)->assertOk()->assertInertia(fn (Assert $page) => $page
            ->component('marketplace/Index')
            ->has('listings', 0)
            ->where('pagination.next', null)
            ->where('pagination.previous', null)
            ->missing('auth'));
        $this->get($url, ['X-Inertia' => 'true'])->assertOk()
            ->assertJsonCount(0, 'props.listings')
            ->assertJsonMissingPath('props.auth');
    }

    $this->assertDatabaseCount('listings', 0);
    Http::assertNothingSent();
})->with(['guest' => false, 'signed in' => true]);

function approvedPriceInput(array $overrides = []): array
{
    return array_replace(['title' => 'Approved basis', 'description' => 'A courtyard.', 'purpose' => 'rent', 'city' => 'Test City', 'area' => 'Test Area', 'amount' => '150000.2500', 'currency' => 'NGN', 'rental_period' => 'month'], $overrides);
}

function approvedPriceListing(array $overrides = []): Listing
{
    $listing = Listing::factory()->create();
    $revision = ListingRevision::factory()->for($listing)->create(array_replace(['currency' => 'NGN', 'rental_period' => 'month', 'approved_at' => now()->subMinute()], $overrides));
    $listing->forceFill(['public_revision_id' => $revision->id])->save();

    return $listing;
}

test('default pricing accepts NGN rent month and year and sale totals', function (string $purpose, ?string $period) {
    $publisher = Publisher::factory()->approved()->create();
    $asset = PropertyAsset::factory()->for($publisher)->create();
    Http::preventStrayRequests();

    $response = $this->actingAs($publisher->user)->postJson(route('publisher.listings.store', $asset), approvedPriceInput(['purpose' => $purpose, 'rental_period' => $period]))->assertCreated();

    $this->assertDatabaseHas('listing_revisions', ['listing_id' => $response->json('id'), 'price_units' => 1500002500, 'currency' => 'NGN', 'rental_period' => $period, 'purpose' => $purpose, 'approved_at' => null]);
    Http::assertNothingSent();
})->with(['monthly' => ['rent', 'month'], 'yearly' => ['rent', 'year'], 'sale total' => ['sale', null]]);

test('default pricing rejects unsupported bases without creating a listing or revision', function (array $overrides, string $field) {
    $publisher = Publisher::factory()->approved()->create();
    $asset = PropertyAsset::factory()->for($publisher)->create();

    $this->actingAs($publisher->user)->postJson(route('publisher.listings.store', $asset), approvedPriceInput($overrides))->assertUnprocessable()->assertJsonValidationErrors($field);

    $this->assertDatabaseCount('listings', 0);
    $this->assertDatabaseCount('listing_revisions', 0);
})->with([
    'USD' => [['currency' => 'USD'], 'currency'], 'synthetic' => [['currency' => 'XTS'], 'currency'],
    'weekly' => [['rental_period' => 'week'], 'rental_period'], 'missing' => [['rental_period' => null], 'rental_period'],
    'sale periodic' => [['purpose' => 'sale', 'rental_period' => 'month'], 'rental_period'],
    'sale per area' => [['purpose' => 'sale', 'rental_period' => 'square-metre'], 'rental_period'],
]);

test('rejected pricing edit leaves the approved snapshot and revision count unchanged', function () {
    $listing = approvedPriceListing();
    $original = $listing->public_revision_id;

    $this->actingAs($listing->propertyAsset->publisher->user)->postJson(route('publisher.listings.update', $listing), approvedPriceInput(['currency' => 'USD']))->assertUnprocessable()->assertJsonValidationErrors('currency');

    expect($listing->fresh()->public_revision_id)->toBe($original);
    $this->assertDatabaseCount('listing_revisions', 1);
});

test('default public discovery detail and sitemap include only approved NGN price bases', function () {
    $month = approvedPriceListing(['price_units' => 500000]);
    $year = approvedPriceListing(['rental_period' => 'year', 'price_units' => 100000]);
    $sale = approvedPriceListing(['purpose' => 'sale', 'rental_period' => null]);
    $hidden = [approvedPriceListing(['currency' => 'USD']), approvedPriceListing(['rental_period' => 'week']), approvedPriceListing(['purpose' => 'sale'])];

    $this->get(route('marketplace.index'), ['X-Inertia' => 'true'])->assertOk()->assertJsonCount(3, 'props.listings');
    foreach ([$month, $year, $sale] as $listing) {
        $this->get(route('marketplace.show', $listing->public_id), ['X-Inertia' => 'true'])->assertOk()->assertJsonPath('props.listing.price.currency', 'NGN');
        expect($this->get('/sitemap.xml')->assertOk()->streamedContent())->toContain($listing->public_id);
    }
    foreach ($hidden as $listing) {
        $this->get(route('marketplace.show', $listing->public_id))->assertNotFound();
        expect($this->get('/sitemap.xml')->assertOk()->streamedContent())->not->toContain($listing->public_id);
    }
    $this->get(route('marketplace.index', ['purpose' => 'rent', 'currency' => 'NGN', 'rental_period' => 'month', 'sort' => 'price_asc']), ['X-Inertia' => 'true'])->assertOk()->assertJsonCount(1, 'props.listings')->assertJsonPath('props.listings.0.reference', $month->public_id);
    $this->getJson(route('marketplace.index', ['purpose' => 'rent', 'currency' => 'NGN', 'sort' => 'price_asc']))->assertUnprocessable()->assertJsonValidationErrors('rental_period');
    $this->getJson(route('marketplace.index', ['purpose' => 'sale', 'currency' => 'NGN', 'rental_period' => 'month']))->assertUnprocessable()->assertJsonValidationErrors('rental_period');
    $this->getJson(route('marketplace.index', ['currency' => 'USD']))->assertUnprocessable()->assertJsonValidationErrors('currency');
});

test('deliberately empty pricing configuration remains fail closed', function () {
    $listing = approvedPriceListing();
    config(['marketplace.currencies' => [], 'marketplace.rental_periods' => []]);

    $this->get(route('marketplace.show', $listing->public_id))->assertNotFound();
    $this->actingAs($listing->propertyAsset->publisher->user)->postJson(route('publisher.listings.update', $listing), approvedPriceInput())->assertUnprocessable()->assertJsonValidationErrors(['currency', 'rental_period']);
    $this->assertDatabaseCount('listing_revisions', 1);
});
