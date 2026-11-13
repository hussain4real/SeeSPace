<?php

use App\Http\Middleware\HandleInertiaRequests;
use App\Models\Listing;
use App\Models\ListingRevision;
use App\Models\Team;
use App\Models\User;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\Http;
use Illuminate\Support\Facades\Mail;
use Illuminate\Support\Facades\Notification;
use Illuminate\Support\Facades\Queue;
use Illuminate\Support\Facades\Route;
use Illuminate\Support\Facades\Session;
use Illuminate\Support\MessageBag;
use Illuminate\Support\ViewErrorBag;

beforeEach(function () {
    $this->withHeader('X-Inertia-Version', (new HandleInertiaRequests)->version(Request::create('/')));
});

/** @return array{listing: Listing, viewer: User, sentinels: array<string>} */
function privacyInventory(): array
{
    $listing = Listing::factory()->create();
    $listing->propertyAsset->publisher->forceFill(['approved_display_name' => 'PRIVATE-SUBMITTED-DISPLAY-NAME'])->save();
    $publisherUser = $listing->propertyAsset->publisher->user;
    $publisherUser->update(['name' => 'PRIVATE-PUBLISHER-NAME', 'email' => 'private-publisher@example.test']);
    $revision = ListingRevision::factory()->for($listing)->create([
        'submitted_by' => $publisherUser->id, 'currency' => 'NGN', 'rental_period' => 'month',
        'approved_at' => now()->subMinute(),
    ]);
    $listing->forceFill(['public_revision_id' => $revision->id])->save();
    ListingRevision::factory()->for($listing)->create(['title' => 'PRIVATE-PENDING-TITLE', 'description' => 'PRIVATE-PENDING-DESCRIPTION', 'currency' => 'NGN', 'rental_period' => 'month']);
    ListingRevision::factory()->create(['title' => 'PRIVATE-DRAFT-TITLE', 'currency' => 'NGN', 'rental_period' => 'month']);
    $viewer = User::factory()->create(['name' => 'PRIVATE-VIEWER-NAME', 'email' => 'private-viewer@example.test']);
    $team = Team::factory()->create(['name' => 'PRIVATE-TEAM-NAME']);
    $team->members()->attach($viewer, ['role' => 'owner']);
    $viewer->update(['current_team_id' => $team->id]);

    return ['listing' => $listing, 'viewer' => $viewer, 'sentinels' => [
        'PRIVATE-PUBLISHER-NAME', 'private-publisher@example.test', 'PRIVATE-ADDRESS-SENTINEL', 'PRIVATE-SUBMITTED-DISPLAY-NAME',
        'PRIVATE-PENDING-TITLE', 'PRIVATE-PENDING-DESCRIPTION', 'PRIVATE-DRAFT-TITLE',
        'PRIVATE-VIEWER-NAME', 'private-viewer@example.test', 'PRIVATE-TEAM-NAME',
        'PRIVATE-FLASH-VALUE', 'PRIVATE-SESSION-ERROR', 'PRIVATE-OLD-INPUT', 'PRIVATE-UNRECOGNIZED-QUERY',
    ]];
}

/** @return array<string, array<object>> */
function privacyDatabaseSnapshot(): array
{
    return collect(['users', 'teams', 'team_members', 'publishers', 'property_assets', 'agent_mandates', 'listings', 'listing_revisions'])
        ->mapWithKeys(fn (string $table) => [$table => DB::table($table)->orderBy('id')->get()->all()])->all();
}

test('public responses expose only the public contract with private inventory and session state', function (bool $signedIn, string $surface) {
    $this->freezeTime();
    ['listing' => $listing, 'viewer' => $viewer, 'sentinels' => $sentinels] = privacyInventory();
    if ($signedIn) {
        $this->actingAs($viewer);
    }
    $before = privacyDatabaseSnapshot();
    Http::preventStrayRequests();
    Mail::fake();
    Notification::fake();
    Queue::fake();
    $path = match ($surface) {
        'home' => route('home'), 'results' => route('marketplace.index'),
        'detail' => route('marketplace.show', $listing->public_id),
        'not-found' => route('marketplace.show', 'unknown'),
        'invalid' => route('marketplace.index', ['purpose' => 'invalid']),
    };
    $path .= (str_contains($path, '?') ? '&' : '?').'private=PRIVATE-UNRECOGNIZED-QUERY';

    foreach ([[], ['X-Inertia' => 'true']] as $headers) {
        Session::put('inertia.flash_data', ['toast' => ['message' => 'PRIVATE-FLASH-VALUE']]);
        Session::put('errors', (new ViewErrorBag)->put('default', new MessageBag(['private' => 'PRIVATE-SESSION-ERROR'])));
        Session::put('_old_input', ['private' => 'PRIVATE-OLD-INPUT']);
        $response = $this->get($path, $headers);

        match ($surface) {
            'not-found' => $response->assertNotFound(), 'invalid' => $response->assertUnprocessable(),
            default => $response->assertOk(),
        };
        $response->assertHeader('Cache-Control', 'no-store, private');
        foreach ($sentinels as $sentinel) {
            $response->assertDontSee($sentinel, false);
        }
        $page = $headers === [] ? $response->viewData('page') : $response->json();
        expect($page)->not->toHaveKey('flash');
        $props = $page['props'];
        expect(array_keys($props))->toBe(match ($surface) {
            'home' => ['listings', 'metadata'],
            'results' => ['listings', 'pagination', 'filters', 'options', 'metadata'],
            'detail' => ['listing', 'metadata'], 'invalid' => ['filterErrors'], 'not-found' => [],
        });
        expect($page['component'])->toBe(match ($surface) {
            'home' => 'marketplace/Home', 'results' => 'marketplace/Index', 'detail' => 'marketplace/Show',
            'invalid' => 'marketplace/InvalidFilters', 'not-found' => 'marketplace/NotFound',
        });
        if (isset($props['metadata'])) {
            expect(array_keys($props['metadata']))->toBe(['title', 'description', 'canonical']);
        }
        if (isset($props['listings'])) {
            expect($props['listings'])->toHaveCount(1);
        }
        if ($surface === 'results') {
            expect($props['pagination'])->toBe(['next' => null, 'previous' => null]);
            expect($props['options'])->toBe(['currencies' => ['NGN'], 'rental_periods' => ['month', 'year']]);
        }
        foreach ($props['listings'] ?? (isset($props['listing']) ? [$props['listing']] : []) as $item) {
            expect($item)->toBe([
                'reference' => $listing->public_id, 'url' => '/listings/'.$listing->public_id,
                'title' => 'Courtyard house', 'description' => 'A bright home with a shaded courtyard.',
                'purpose' => 'rent', 'category' => 'house', 'city' => 'Test City', 'area' => 'Test Area',
                'price' => ['amount' => '125.0000', 'currency' => 'NGN', 'rental_period' => 'month'],
                'bedrooms' => 2, 'bathrooms' => 1, 'size' => null, 'size_unit' => null, 'media' => [], 'publisher_display_name' => null,
            ]);
        }
    }

    expect(privacyDatabaseSnapshot())->toEqual($before);
    Http::assertNothingSent();
    Mail::assertNothingSent();
    Notification::assertNothingSent();
    Queue::assertNothingPushed();
})->with(['guest' => false, 'signed in' => true])->with(['home', 'results', 'detail', 'not-found', 'invalid']);

test('public sitemap and failure representations omit private values without database changes', function (bool $signedIn) {
    ['listing' => $listing, 'viewer' => $viewer, 'sentinels' => $sentinels] = privacyInventory();
    if ($signedIn) {
        $this->actingAs($viewer);
    }
    $before = privacyDatabaseSnapshot();
    Http::preventStrayRequests();
    config(['app.debug' => true]);
    Route::get('/marketplace-privacy-error', fn () => throw new RuntimeException('PRIVATE-EXCEPTION-SENTINEL'))
        ->middleware('web')->name('marketplace.privacy-error');

    $xml = $this->get(route('marketplace.sitemap'))->assertOk()->assertHeader('Cache-Control', 'no-store, private')->streamedContent();
    expect($xml)->toBe('<?xml version="1.0" encoding="UTF-8"?><urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9"><url><loc>'.route('marketplace.show', $listing->public_id).'</loc></url></urlset>');
    foreach ([[], ['X-Inertia' => 'true'], ['Accept' => 'application/json']] as $headers) {
        $response = $this->get('/marketplace-privacy-error', $headers)->assertInternalServerError()
            ->assertExactJson(['message' => 'Unable to load listings.'])->assertHeader('Cache-Control', 'no-store, private');
        foreach ([...$sentinels, 'PRIVATE-EXCEPTION-SENTINEL'] as $sentinel) {
            $response->assertDontSee($sentinel, false);
        }
    }
    $this->getJson(route('marketplace.index', ['purpose' => 'PRIVATE-INVALID-VALUE']))->assertUnprocessable()
        ->assertExactJson(['message' => 'Invalid search filters.', 'errors' => ['purpose' => ['The selected purpose is invalid.']]]);

    expect(privacyDatabaseSnapshot())->toEqual($before);
    Http::assertNothingSent();
})->with(['guest' => false, 'signed in' => true]);

test('default NGN public reads immediately stop returning a newly ineligible snapshot', function (string $state, bool $signedIn) {
    $this->freezeTime();
    ['listing' => $listing, 'viewer' => $viewer] = privacyInventory();
    if ($signedIn) {
        $this->actingAs($viewer);
    }
    Http::preventStrayRequests();
    $url = route('marketplace.show', $listing->public_id);
    $this->get($url, ['X-Inertia' => 'true'])->assertOk()->assertJsonPath('props.listing.title', 'Courtyard house');
    match ($state) {
        'draft' => $listing->forceFill(['public_revision_id' => null])->save(),
        'pending pointer' => $listing->forceFill(['public_revision_id' => $listing->revisions()->whereNull('approved_at')->firstOrFail()->id])->save(),
        'withdrawn' => $listing->forceFill(['withdrawn_at' => now()])->save(),
        'suspended' => $listing->forceFill(['suspended_at' => now()])->save(),
        'publisher revoked' => $listing->propertyAsset->publisher->forceFill(['revoked_at' => now()])->save(),
    };
    $before = privacyDatabaseSnapshot();

    for ($request = 0; $request < 2; $request++) {
        foreach ([route('home'), route('marketplace.index')] as $index) {
            $this->get($index, ['X-Inertia' => 'true'])->assertOk()->assertJsonCount(0, 'props.listings');
        }
        $this->get($url)->assertNotFound()->assertDontSee('Courtyard house')->assertDontSee('125.0000');
        $this->get($url, ['X-Inertia' => 'true'])->assertNotFound()->assertJsonPath('props', []);
        expect($this->get(route('marketplace.sitemap'))->assertOk()->streamedContent())->not->toContain($listing->public_id);
    }

    expect(privacyDatabaseSnapshot())->toEqual($before);
    Http::assertNothingSent();
})->with(['draft', 'pending pointer', 'withdrawn', 'suspended', 'publisher revoked'])->with(['guest' => false, 'signed in' => true]);

test('public responses clear private shared props retained by an earlier request', function (string $surface) {
    ['listing' => $listing, 'viewer' => $viewer, 'sentinels' => $sentinels] = privacyInventory();
    $this->actingAs($viewer);
    $url = match ($surface) {
        'home' => route('home'), 'results' => route('marketplace.index'),
        'detail' => route('marketplace.show', $listing->public_id),
        'unavailable' => route('marketplace.show', 'unknown'),
        'invalid' => route('marketplace.index', ['purpose' => 'invalid']),
    };

    foreach ([[], ['X-Inertia' => 'true']] as $headers) {
        $this->get(route('profile.edit'), ['X-Inertia' => 'true'])->assertOk()->assertJsonPath('props.auth.user.name', 'PRIVATE-VIEWER-NAME');
        $response = $this->get($url, $headers);

        match ($surface) {
            'unavailable' => $response->assertNotFound(), 'invalid' => $response->assertUnprocessable(), default => $response->assertOk(),
        };
        $props = $headers === [] ? $response->viewData('page')['props'] : $response->json('props');
        expect($props)->not->toHaveKeys(['auth', 'teams', 'currentTeam', 'name', 'errors', 'sidebarOpen']);
        foreach ($sentinels as $sentinel) {
            $response->assertDontSee($sentinel, false);
        }
    }
})->with(['home', 'results', 'detail', 'unavailable', 'invalid']);
