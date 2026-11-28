<?php

use App\Http\Middleware\HandleInertiaRequests;
use App\Models\Listing;
use App\Models\ListingRevision;
use App\Models\User;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\Http;
use Illuminate\Support\Facades\Route;
use Illuminate\Support\Facades\Session;
use Inertia\Testing\AssertableInertia as Assert;

beforeEach(function () {
    $this->withHeader('X-Inertia-Version', (new HandleInertiaRequests)->version(Request::create('/')));
    config(['marketplace.currencies' => ['XTS', 'XXX'], 'marketplace.rental_periods' => ['test-period', 'other-period']]);
});

function publicFixture(array $attributes = []): Listing
{
    $listing = Listing::factory()->create();
    $revision = ListingRevision::factory()->for($listing)->create(['approved_at' => now(), ...$attributes]);
    $listing->forceFill(['public_revision_id' => $revision->id])->save();

    return $listing;
}

test('public pages omit private data even when the viewer is signed in', function () {
    $listing = publicFixture();
    $pending = ListingRevision::factory()->for($listing)->create(['title' => 'PRIVATE-PENDING-SENTINEL']);
    $viewer = User::factory()->create(['name' => 'PRIVATE-VIEWER-SENTINEL', 'email' => 'private-viewer@example.test']);
    $this->actingAs($viewer);
    Session::put('inertia.flash_data', ['toast' => ['message' => 'PRIVATE-FLASH-SENTINEL']]);
    Http::preventStrayRequests();

    $response = $this->get(route('marketplace.show', $listing->public_id));

    $response->assertOk()->assertHeader('Cache-Control', 'no-store, private')
        ->assertDontSee('PRIVATE-ADDRESS-SENTINEL')->assertDontSee($pending->title)
        ->assertDontSee($viewer->name)->assertDontSee($viewer->email)->assertDontSee('PRIVATE-FLASH-SENTINEL')
        ->assertSee('rel="canonical"', false)->assertSee('Courtyard house');
    $response->assertInertia(fn (Assert $page) => $page->component('marketplace/Show')->missing('auth')->missing('teams')->missing('currentTeam')->missing('errors')->has('listing', 15)->where('listing.price.amount', '125.0000')->where('listing.media', []));
    $json = $this->get(route('marketplace.show', $listing->public_id), ['X-Inertia' => 'true']);
    $json->assertOk()->assertJsonMissingPath('props.auth')->assertJsonMissingPath('flash')->assertJsonMissingPath('props.listing.publisher_id');
    expect(array_keys($json->json('props.listing')))->toEqual(['reference', 'url', 'title', 'description', 'purpose', 'category', 'city', 'area', 'price', 'bedrooms', 'bathrooms', 'size', 'size_unit', 'media', 'publisher_display_name']);
    Http::assertNothingSent();
});

test('guests discover contrasting persisted records and safe metadata', function () {
    $rent = publicFixture(['title' => 'Rent courtyard', 'price_units' => 12345678901234567]);
    $sale = publicFixture(['title' => 'Land for a new chapter', 'purpose' => 'sale', 'category' => 'land', 'rental_period' => null, 'city' => 'Other City', 'price_units' => 4500000, 'bedrooms' => null, 'bathrooms' => null]);

    $this->get(route('marketplace.index'))->assertOk()->assertInertia(fn (Assert $page) => $page->has('listings', 2));
    $this->get(route('marketplace.show', $rent->public_id), ['X-Inertia' => 'true'])->assertJsonPath('props.listing.price.amount', '1234567890123.4567');
    $this->get(route('marketplace.show', $sale->public_id), ['X-Inertia' => 'true'])->assertJsonPath('props.listing.title', 'Land for a new chapter')->assertJsonPath('props.listing.price.rental_period', null)->assertJsonPath('props.listing.bedrooms', null)->assertJsonPath('props.listing.city', 'Other City');
    $this->get(route('marketplace.sitemap'))->assertOk()->assertStreamedContent('<?xml version="1.0" encoding="UTF-8"?><urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9"><url><loc>'.route('marketplace.show', $rent->public_id).'</loc></url><url><loc>'.route('marketplace.show', $sale->public_id).'</loc></url></urlset>');
});

test('protected identifiers and unavailable records have the same safe 404', function (string $state) {
    $listing = publicFixture();
    match ($state) {
        'draft' => $listing->forceFill(['public_revision_id' => null])->save(),
        'withdrawn' => $listing->forceFill(['withdrawn_at' => now()])->save(),
        'suspended' => $listing->forceFill(['suspended_at' => now()])->save(),
        'publisher-revoked' => $listing->propertyAsset->publisher->forceFill(['revoked_at' => now()])->save(),
        'account-missing' => $listing->propertyAsset->publisher->user->delete(),
        'wrong-revision' => $listing->forceFill(['public_revision_id' => ListingRevision::factory()->create(['approved_at' => now()])->id])->save(),
    };

    $response = $this->get(route('marketplace.show', $listing->public_id));

    $response->assertNotFound()->assertDontSee('Courtyard house')->assertDontSee('125.0000')->assertDontSee('PRIVATE-ADDRESS-SENTINEL');
    $this->get(route('marketplace.index'), ['X-Inertia' => 'true'])->assertJsonCount(0, 'props.listings');
    $this->get(route('marketplace.sitemap'))->assertStreamedContent('<?xml version="1.0" encoding="UTF-8"?><urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9"></urlset>');
    $missing = $this->get(route('marketplace.show', $listing->id), ['X-Inertia' => 'true'])->assertNotFound()->assertJsonPath('component', 'marketplace/NotFound')->assertJsonPath('props', []);
    $this->get(route('marketplace.show', 'unknown'), ['X-Inertia' => 'true'])->assertNotFound()->assertExactJson($missing->json());
})->with(['draft', 'withdrawn', 'suspended', 'publisher-revoked', 'account-missing', 'wrong-revision']);

test('public eligibility fails closed without approved currency and period configuration', function () {
    $listing = publicFixture();
    config(['marketplace.currencies' => [], 'marketplace.rental_periods' => []]);

    $this->get(route('marketplace.show', $listing->public_id))->assertNotFound();
    $this->get(route('marketplace.index'), ['X-Inertia' => 'true'])->assertJsonCount(0, 'props.listings');
});

test('all filters use the approved snapshot and compare compatible prices only', function () {
    $match = publicFixture(['price_units' => 2500000, 'bedrooms' => 3]);
    publicFixture(['currency' => 'XXX', 'price_units' => 2500000]);
    publicFixture(['rental_period' => 'other-period', 'price_units' => 2500000]);
    publicFixture(['city' => 'Other City', 'price_units' => 2500000]);
    publicFixture(['price_units' => 4000000]);
    ListingRevision::factory()->for($match)->create(['city' => 'Pending City']);
    $filters = ['purpose' => 'rent', 'category' => 'house', 'city' => 'Test City', 'area' => 'Test Area', 'currency' => 'XTS', 'rental_period' => 'test-period', 'min_price' => '200', 'max_price' => '300', 'bedrooms' => '3', 'bathrooms' => '1', 'sort' => 'price_asc'];

    $this->get(route('marketplace.index', $filters), ['X-Inertia' => 'true'])->assertOk()->assertJsonCount(1, 'props.listings')->assertJsonPath('props.listings.0.reference', $match->public_id)->assertJsonPath('props.filters', $filters);
});

test('invalid and incompatible discovery filters return safe 422 errors', function (array $filters, string $field) {
    $this->getJson(route('marketplace.index', $filters))->assertUnprocessable()->assertJsonValidationErrors($field)->assertJsonPath('message', 'Invalid search filters.');
})->with([
    'unknown purpose' => [['purpose' => 'both'], 'purpose'],
    'unsupported currency' => [['currency' => 'NGN'], 'currency'],
    'mixed price sorting' => [['sort' => 'price_asc'], 'purpose'],
    'rent without period' => [['purpose' => 'rent', 'currency' => 'XTS', 'min_price' => '1'], 'rental_period'],
    'sale with period' => [['purpose' => 'sale', 'rental_period' => 'test-period'], 'rental_period'],
    'land bedrooms' => [['category' => 'land', 'bedrooms' => '2'], 'category'],
    'inverted range' => [['purpose' => 'sale', 'currency' => 'XTS', 'min_price' => '5', 'max_price' => '2'], 'max_price'],
    'fraction precision' => [['min_price' => '1.12345'], 'min_price'],
    'query injection' => [['sort' => 'price desc; DROP TABLE users'], 'sort'],
    'malformed cursor' => [['cursor' => 'invalid'], 'cursor'],
    'invalid date cursor' => [['cursor' => base64_encode('{"published_at":"not-a-date","public_id":"00000000-0000-4000-8000-000000000001","_pointsToNextItems":true}')], 'cursor'],
    'array cursor direction' => [['cursor' => base64_encode('{"_pointsToNextItems":[]}')], 'cursor'],
]);

test('cursor pagination is deterministic and retains filters after a newer insert', function () {
    $this->freezeTime();
    $expected = [];
    for ($i = 0; $i < 15; $i++) {
        $expected[] = publicFixture()->public_id;
    }
    sort($expected);
    $first = $this->get(route('marketplace.index', ['purpose' => 'rent', 'city' => 'Test City']), ['X-Inertia' => 'true'])->assertOk();
    expect(array_column($first->json('props.listings'), 'reference'))->toBe(array_slice($expected, 0, 12));
    $this->travel(1)->seconds();
    publicFixture();

    $second = $this->get($first->json('props.pagination.next'), ['X-Inertia' => 'true']);

    $second->assertOk()->assertJsonPath('props.filters.purpose', 'rent')->assertJsonPath('props.filters.city', 'Test City');
    expect(array_column($second->json('props.listings'), 'reference'))->toBe(array_slice($expected, 12));
});

test('public metadata escapes text and excludes unrecognized query parameters', function () {
    $listing = publicFixture(['title' => '<script>alert("sentinel")</script>']);

    $this->get(route('marketplace.show', ['reference' => $listing->public_id, 'evidence' => 'PRIVATE-QUERY-SENTINEL']))->assertOk()->assertDontSee('<script>alert("sentinel")</script>', false)->assertDontSee('PRIVATE-QUERY-SENTINEL')->assertSee('&lt;script&gt;', false);
    $this->get(route('marketplace.index', ['private' => 'PRIVATE-QUERY-SENTINEL']))->assertOk()->assertDontSee('PRIVATE-QUERY-SENTINEL');
});

test('price sorting and cursors remain ordered within the selected basis', function (string $sort, array $expectedPrices) {
    for ($i = 1; $i <= 13; $i++) {
        publicFixture(['price_units' => $i * 10000]);
    }
    $first = $this->get(route('marketplace.index', ['sort' => $sort, 'purpose' => 'rent', 'currency' => 'XTS', 'rental_period' => 'test-period']), ['X-Inertia' => 'true'])->assertOk();

    $second = $this->get($first->json('props.pagination.next'), ['X-Inertia' => 'true'])->assertOk();

    $amounts = array_map(fn ($row) => $row['price']['amount'], [...$first->json('props.listings'), ...$second->json('props.listings')]);
    expect($amounts)->toBe(array_map(fn ($amount) => $amount.'.0000', $expectedPrices));
})->with(['ascending' => ['price_asc', range(1, 13)], 'descending' => ['price_desc', range(13, 1)]]);

test('large inverted price ranges are rejected without floating point rounding', function () {
    $this->getJson(route('marketplace.index', ['purpose' => 'sale', 'currency' => 'XTS', 'min_price' => '9999999999999.9999', 'max_price' => '9999999999999.9998']))->assertUnprocessable()->assertJsonPath('errors.max_price.0', 'The maximum price must be at least the minimum price.');
});

test('home discovery and public error responses expose no private shared state', function () {
    $viewer = User::factory()->create(['name' => 'PRIVATE-HOME-SENTINEL']);
    $this->actingAs($viewer);
    config(['app.debug' => true]);
    Route::get('/marketplace-error-test', fn () => throw new RuntimeException('PRIVATE-EXCEPTION-SENTINEL'))->middleware('web')->name('marketplace.error-test');

    $this->get(route('home'))->assertOk()->assertDontSee($viewer->name)->assertInertia(fn (Assert $page) => $page->component('marketplace/Home')->missing('auth')->missing('teams'));
    $this->get('/marketplace-error-test')->assertInternalServerError()->assertExactJson(['message' => 'Unable to load listings.'])->assertDontSee('PRIVATE-EXCEPTION-SENTINEL');
    $this->get(route('marketplace.index', ['purpose' => 'invalid']), ['X-Inertia' => 'true'])->assertUnprocessable()->assertJsonPath('component', 'marketplace/InvalidFilters')->assertJsonMissingPath('props.auth');
});

test('initial marketplace HTML marks fallback metadata for Inertia adoption', function () {
    $listing = publicFixture();

    foreach ([route('marketplace.index'), route('marketplace.show', $listing->public_id)] as $url) {
        $response = $this->get($url)->assertOk();
        foreach (['description', 'canonical', 'og:title', 'og:description', 'og:url'] as $key) {
            $response->assertSee('data-inertia="'.$key.'"', false);
        }
    }
    $this->get(route('marketplace.show', 'unknown'))->assertNotFound()->assertSee('<meta data-inertia="robots" name="robots" content="noindex">', false);
});

test('otherwise valid cursors reject nonboolean directions with 422', function (mixed $direction) {
    $cursor = base64_encode(json_encode(['published_at' => '2026-11-12 12:00:00', 'public_id' => '00000000-0000-4000-8000-000000000001', '_pointsToNextItems' => $direction]));

    $this->getJson(route('marketplace.index', ['cursor' => $cursor]))->assertUnprocessable()->assertJsonPath('errors.cursor.0', 'Invalid pagination cursor.');
})->with(['array' => [[]], 'null' => [null], 'string' => ['true'], 'zero' => [0], 'one' => [1], 'float' => [1.5]]);

test('home is a distinct private-safe page with only three latest approved listings', function () {
    publicFixture(['title' => 'Older approved', 'approved_at' => now()->subDay()]);
    $latest = publicFixture(['title' => 'Latest courtyard', 'approved_at' => now()]);
    publicFixture(['title' => 'Second courtyard', 'approved_at' => now()->subMinute()]);
    publicFixture(['title' => 'Third courtyard', 'approved_at' => now()->subMinutes(2)]);
    $withdrawn = publicFixture(['title' => 'PRIVATE-WITHDRAWN-HOME']);
    $withdrawn->forceFill(['withdrawn_at' => now()])->save();
    ListingRevision::factory()->for($latest)->create(['title' => 'PRIVATE-PENDING-HOME']);
    $this->actingAs(User::factory()->create(['name' => 'PRIVATE-HOME-VIEWER']));
    Session::put('inertia.flash_data', ['secret' => 'PRIVATE-HOME-FLASH']);
    Http::preventStrayRequests();

    $response = $this->get(route('home', ['private' => 'PRIVATE-HOME-QUERY']), ['X-Inertia' => 'true'])
        ->assertOk()->assertHeader('Cache-Control', 'no-store, private')
        ->assertJsonPath('component', 'marketplace/Home')->assertJsonPath('url', '/')
        ->assertJsonPath('props.metadata.canonical', rtrim(config('app.url'), '/').'/')
        ->assertJsonCount(3, 'props.listings')
        ->assertJsonPath('props.listings.0.title', 'Latest courtyard');
    expect(array_keys($response->json('props')))->toEqual(['listings', 'metadata']);
    expect(array_keys($response->json('props.listings.0')))->toEqual(['reference', 'url', 'title', 'description', 'purpose', 'category', 'city', 'area', 'price', 'bedrooms', 'bathrooms', 'size', 'size_unit', 'media', 'publisher_display_name']);
    foreach (['PRIVATE-', 'Older approved', 'publisher_id', 'private_address'] as $private) {
        $response->assertDontSee($private);
        $this->get(route('home'))->assertOk()->assertDontSee($private);
    }
    $this->get(route('marketplace.index'), ['X-Inertia' => 'true'])->assertJsonPath('component', 'marketplace/Index');
    Http::assertNothingSent();
});
