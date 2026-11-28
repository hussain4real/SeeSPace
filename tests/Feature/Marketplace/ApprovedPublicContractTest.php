<?php

use App\Http\Middleware\HandleInertiaRequests;
use App\Models\AgentMandate;
use App\Models\Listing;
use App\Models\ListingRevision;
use App\Models\PropertyAsset;
use App\Models\Publisher;
use App\Models\User;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\Http;
use Illuminate\Support\Facades\Mail;
use Illuminate\Support\Facades\Notification;
use Illuminate\Support\Facades\Queue;

beforeEach(function () {
    $this->withHeader('X-Inertia-Version', (new HandleInertiaRequests)->version(Request::create('/')));
});

function contractListing(PropertyAsset $asset, string $purpose = 'rent', ?string $period = 'month'): Listing
{
    $listing = Listing::factory()->for($asset)->create();
    $revision = ListingRevision::factory()->for($listing)->create([
        'category' => $asset->category, 'purpose' => $purpose, 'currency' => 'NGN', 'rental_period' => $period,
        'title' => 'Approved '.$purpose.' space', 'approved_at' => now()->subMinute(),
    ]);
    $listing->forceFill(['public_revision_id' => $revision->id])->save();

    return $listing;
}

function contractInput(array $overrides = []): array
{
    return array_replace(['title' => 'PRIVATE-PENDING-TITLE', 'description' => 'PRIVATE-PENDING-DESCRIPTION', 'purpose' => 'rent', 'city' => 'Test City', 'area' => 'Test Area', 'amount' => '150000.2500', 'currency' => 'NGN', 'rental_period' => 'month'], $overrides);
}

test('only explicitly approved publisher display names reach public surfaces', function (string $state, bool $signedIn) {
    $this->freezeTime();
    $name = $state === 'blank' ? '   ' : 'Public <Courtyard> & Co';
    $publisher = Publisher::factory()->approved()->create([
        'approved_display_name' => $state === 'absent' ? null : $name,
        'display_name_approved_at' => match ($state) {
            'approved', 'blank', 'missing name' => now()->subMinute(), 'future' => now()->addMinute(), default => null,
        },
    ]);
    if ($state === 'missing name') {
        DB::table('publishers')->where('id', $publisher->id)->update(['approved_display_name' => null]);
    }
    $publisher->user->update(['name' => 'PRIVATE-ACCOUNT-NAME', 'email' => 'private-contact@example.test']);
    $listing = contractListing(PropertyAsset::factory()->for($publisher)->create());
    ListingRevision::factory()->for($listing)->create(['title' => 'PRIVATE-PENDING-TITLE']);
    if ($signedIn) {
        $this->actingAs(User::factory()->create(['name' => 'PRIVATE-VIEWER-NAME']));
    }
    Http::preventStrayRequests();
    $expected = $state === 'approved' ? $name : null;

    foreach ([route('home'), route('marketplace.index'), route('marketplace.show', $listing->public_id)] as $url) {
        foreach ([[], ['X-Inertia' => 'true']] as $headers) {
            $response = $this->get($url, $headers)->assertOk()->assertHeader('Cache-Control', 'no-store, private');
            $props = $headers === [] ? $response->viewData('page')['props'] : $response->json('props');
            $item = $props['listing'] ?? $props['listings'][0];
            expect($item['publisher_display_name'])->toBe($expected);
            expect($item)->toHaveCount(15)->not->toHaveKeys(['publisher_id', 'user', 'publisher', 'display_name_approved_at']);
            expect($props)->not->toHaveKeys(['auth', 'teams', 'errors']);
            expect(json_encode($props['metadata']))->not->toContain($name);
            foreach (['PRIVATE-ACCOUNT-NAME', 'private-contact@example.test', 'PRIVATE-VIEWER-NAME', 'PRIVATE-PENDING-TITLE', 'PRIVATE-ADDRESS-SENTINEL'] as $private) {
                $response->assertDontSee($private, false);
            }
            if ($expected === null && trim($name) !== '') {
                expect(json_encode($props))->not->toContain($name);
            }
        }
    }
    expect($this->get(route('marketplace.sitemap'))->assertOk()->streamedContent())->not->toContain($name);
    Http::assertNothingSent();
})->with(['approved', 'absent', 'submitted', 'future', 'blank', 'missing name'])->with(['guest' => false, 'signed in' => true]);

test('approved name changes remain blocked without inventing a change workflow', function (string $field) {
    $publisher = Publisher::factory()->approved()->create(['approved_display_name' => 'Approved name', 'display_name_approved_at' => now()]);
    $before = $publisher->refresh()->getAttributes();

    expect(fn () => $publisher->forceFill([$field => $field === 'approved_display_name' ? 'Changed name' : null])->save())
        ->toThrow(LogicException::class, 'Approved display-name changes require a separately defined approval workflow.');

    expect($publisher->fresh()->getAttributes())->toBe($before);
})->with(['approved_display_name', 'display_name_approved_at']);

test('publisher input cannot set a public identity through asset or listing submissions', function () {
    $publisher = Publisher::factory()->approved()->create(['approved_display_name' => 'PRIVATE-SUBMITTED-NAME']);
    $asset = PropertyAsset::factory()->for($publisher)->create();
    $before = $publisher->refresh()->getAttributes();
    $forged = ['approved_display_name' => 'Forged public identity', 'display_name_approved_at' => now()->toDateTimeString(), 'publisher_display_name' => 'Forged public identity'];

    $this->actingAs($publisher->user)->postJson(route('publisher.assets.store'), ['category' => 'house', ...$forged])->assertCreated();
    $this->postJson(route('publisher.listings.store', $asset), contractInput($forged))->assertCreated();

    expect($publisher->fresh()->getAttributes())->toBe($before);
    $this->assertDatabaseCount('publishers', 1);
    $this->assertDatabaseHas('listing_revisions', ['title' => 'PRIVATE-PENDING-TITLE', 'approved_at' => null]);
    $this->get(route('marketplace.index'), ['X-Inertia' => 'true'])->assertJsonCount(0, 'props.listings');
});

test('unknown protected and formerly public references share a neutral unavailable response', function (string $state, bool $signedIn) {
    $this->freezeTime();
    $publisher = Publisher::factory()->approved()->create(['approved_display_name' => 'Former public name', 'display_name_approved_at' => now()->subMinute()]);
    $listing = contractListing(PropertyAsset::factory()->for($publisher)->create());
    $pending = ListingRevision::factory()->for($listing)->create(['title' => 'PRIVATE-PENDING-TITLE']);
    match ($state) {
        'draft' => $listing->forceFill(['public_revision_id' => null])->save(),
        'pending' => $listing->forceFill(['public_revision_id' => $pending->id])->save(),
        'withdrawn' => $listing->forceFill(['withdrawn_at' => now()])->save(),
        'suspended' => $listing->forceFill(['suspended_at' => now()])->save(),
        'revoked' => $publisher->forceFill(['revoked_at' => now()])->save(),
        'deleted account' => $publisher->user->delete(),
        'cross revision' => $listing->forceFill(['public_revision_id' => ListingRevision::factory()->create(['approved_at' => now()])->id])->save(),
    };
    if ($signedIn) {
        $this->actingAs(User::factory()->create());
    }
    Http::preventStrayRequests();
    $unknown = $this->get(route('marketplace.show', 'unknown'), ['X-Inertia' => 'true'])->assertNotFound()->json();

    foreach ([$listing->public_id, (string) $listing->id, (string) $pending->id] as $reference) {
        $this->get(route('marketplace.show', $reference), ['X-Inertia' => 'true'])->assertNotFound()->assertExactJson($unknown)->assertHeader('Cache-Control', 'no-store, private');
        $html = $this->get(route('marketplace.show', $reference))->assertNotFound();
        $html->assertSee('Listing unavailable')->assertSee('name="robots" content="noindex"', false);
        foreach (['Approved rent space', 'Former public name', '125.0000', 'PRIVATE-PENDING-TITLE', 'PRIVATE-ADDRESS-SENTINEL', 'rel="canonical"', 'property="og:', 'private-contact@example.test'] as $value) {
            $html->assertDontSee($value, false);
        }
    }
    expect($unknown['props'])->toBe([]);
    expect($unknown['url'])->toBe('/listings/unavailable');
    $this->get($unknown['url'], ['X-Inertia' => 'true'])->assertNotFound()->assertExactJson($unknown);
    Http::assertNothingSent();
})->with(['draft', 'pending', 'withdrawn', 'suspended', 'revoked', 'deleted account', 'cross revision'])->with(['guest' => false, 'signed in' => true]);

test('authorized publishers and delegates create independent rent and sale listings on one asset', function (string $category, string $period, bool $delegate) {
    $asset = PropertyAsset::factory()->create(['category' => $category]);
    $actor = $asset->publisher;
    if ($delegate) {
        $actor = Publisher::factory()->approved()->create();
        AgentMandate::factory()->for($asset)->for($actor)->create();
    }
    $this->actingAs($actor->user);
    Http::preventStrayRequests();

    $rent = $this->postJson(route('publisher.listings.store', $asset), contractInput(['rental_period' => $period]))->assertCreated();
    $sale = $this->postJson(route('publisher.listings.store', $asset), contractInput(['purpose' => 'sale', 'rental_period' => null, 'amount' => '9876543.2100']))->assertCreated();

    expect($sale->json('public_id'))->not->toBe($rent->json('public_id'));
    $this->assertDatabaseCount('property_assets', 1);
    $this->assertDatabaseCount('listings', 2);
    $this->assertDatabaseCount('listing_revisions', 2);
    foreach ([$rent, $sale] as $response) {
        $this->assertDatabaseHas('listings', ['id' => $response->json('id'), 'property_asset_id' => $asset->id, 'public_revision_id' => null]);
        $this->get(route('marketplace.show', $response->json('public_id')))->assertNotFound();
    }
    $this->assertDatabaseHas('listing_revisions', ['listing_id' => $rent->json('id'), 'purpose' => 'rent', 'rental_period' => $period, 'category' => $category, 'price_units' => 1500002500, 'approved_at' => null, 'submitted_by' => $actor->user_id]);
    $this->assertDatabaseHas('listing_revisions', ['listing_id' => $sale->json('id'), 'purpose' => 'sale', 'rental_period' => null, 'category' => $category, 'price_units' => 98765432100, 'approved_at' => null, 'submitted_by' => $actor->user_id]);
    Http::assertNothingSent();
})->with(['house', 'land'])->with(['month', 'year'])->with(['owner' => false, 'mandated agent' => true]);

test('same asset snapshots filters and withdrawal remain listing scoped', function (string $category) {
    $publisher = Publisher::factory()->approved()->create(['approved_display_name' => 'Approved owner', 'display_name_approved_at' => now()->subMinute()]);
    $asset = PropertyAsset::factory()->for($publisher)->create(['category' => $category]);
    $rent = contractListing($asset);
    $sale = contractListing($asset, 'sale', null);
    $saleBefore = $sale->refresh()->getAttributes();
    $approvedBefore = ListingRevision::query()->whereIn('id', [$rent->public_revision_id, $sale->public_revision_id])->get()->toArray();
    $this->actingAs($publisher->user);
    $this->postJson(route('publisher.listings.update', $rent), contractInput())->assertCreated();
    $this->postJson(route('publisher.listings.update', $sale), contractInput(['purpose' => 'sale', 'rental_period' => null]))->assertCreated();

    foreach (['rent' => $rent, 'sale' => $sale] as $purpose => $listing) {
        $filters = ['category' => $category, 'purpose' => $purpose, 'currency' => 'NGN', 'sort' => 'price_asc', ...($purpose === 'rent' ? ['rental_period' => 'month'] : [])];
        $this->get(route('marketplace.index', $filters), ['X-Inertia' => 'true'])->assertOk()->assertJsonCount(1, 'props.listings')->assertJsonPath('props.listings.0.reference', $listing->public_id)->assertDontSee('PRIVATE-PENDING');
        $this->get(route('marketplace.show', $listing->public_id), ['X-Inertia' => 'true'])->assertOk()->assertJsonPath('props.listing.title', 'Approved '.$purpose.' space')->assertJsonPath('props.listing.publisher_display_name', 'Approved owner')->assertDontSee('PRIVATE-PENDING');
    }
    $this->deleteJson(route('publisher.listings.withdraw', $rent))->assertNoContent();
    $this->postJson(route('publisher.listings.update', $rent), contractInput())->assertCreated();

    $this->get(route('marketplace.show', $rent->public_id))->assertNotFound();
    $this->get(route('marketplace.show', $sale->public_id))->assertOk();
    $this->get(route('home'), ['X-Inertia' => 'true'])->assertJsonCount(1, 'props.listings')->assertJsonPath('props.listings.0.reference', $sale->public_id);
    $this->get(route('marketplace.index'), ['X-Inertia' => 'true'])->assertJsonCount(1, 'props.listings')->assertJsonPath('props.listings.0.reference', $sale->public_id);
    $xml = $this->get(route('marketplace.sitemap'))->streamedContent();
    expect($xml)->toContain($sale->public_id)->not->toContain($rent->public_id);
    expect($sale->fresh()->getAttributes())->toBe($saleBefore);
    expect(ListingRevision::query()->whereIn('id', [$rent->public_revision_id, $sale->public_revision_id])->get()->toArray())->toBe($approvedBefore);
})->with(['house', 'land']);

test('revoked or unrelated agents cannot mutate either advertisement or substitute sibling revisions', function (bool $revoked) {
    $asset = PropertyAsset::factory()->create();
    $rent = contractListing($asset);
    $sale = contractListing($asset, 'sale', null);
    $agent = Publisher::factory()->approved()->create();
    if ($revoked) {
        AgentMandate::factory()->for($asset)->for($agent)->create(['revoked_at' => now()]);
    }
    $before = DB::table('listings')->orderBy('id')->get()->all();
    Mail::fake();
    Notification::fake();
    Queue::fake();
    Http::preventStrayRequests();
    $this->actingAs($agent->user);

    $this->postJson(route('publisher.listings.store', $asset), contractInput())->assertNotFound();
    foreach ([$rent, $sale] as $listing) {
        $this->getJson(route('publisher.listings.show', $listing))->assertNotFound();
        $this->postJson(route('publisher.listings.update', $listing), contractInput(['public_revision_id' => $sale->public_revision_id]))->assertNotFound();
        $this->deleteJson(route('publisher.listings.withdraw', $listing))->assertNotFound();
    }

    expect(DB::table('listings')->orderBy('id')->get()->all())->toEqual($before);
    $this->assertDatabaseCount('listing_revisions', 2);
    Mail::assertNothingSent();
    Notification::assertNothingSent();
    Queue::assertNothingPushed();
    Http::assertNothingSent();
})->with(['unrelated' => false, 'revoked' => true]);

test('public identity follows the asset publisher and a foreign revision cannot substitute it', function () {
    $first = Publisher::factory()->approved()->create(['approved_display_name' => 'First approved identity', 'display_name_approved_at' => now()->subMinute()]);
    $second = Publisher::factory()->approved()->create(['approved_display_name' => 'Second approved identity', 'display_name_approved_at' => now()->subMinute()]);
    $rent = contractListing(PropertyAsset::factory()->for($first)->create());
    $sale = contractListing(PropertyAsset::factory()->for($second)->create(), 'sale', null);
    $this->get(route('marketplace.show', $rent->public_id), ['X-Inertia' => 'true'])->assertJsonPath('props.listing.publisher_display_name', 'First approved identity')->assertDontSee('Second approved identity');
    $this->get(route('marketplace.show', $sale->public_id), ['X-Inertia' => 'true'])->assertJsonPath('props.listing.publisher_display_name', 'Second approved identity')->assertDontSee('First approved identity');

    $this->actingAs($first->user)->postJson(route('publisher.listings.update', $rent), contractInput(['public_revision_id' => $sale->public_revision_id]))->assertUnprocessable()->assertJsonValidationErrors('public_revision_id');

    $this->assertDatabaseHas('listings', ['id' => $rent->id, 'public_revision_id' => $rent->public_revision_id]);
    $this->assertDatabaseCount('listing_revisions', 2);
    $rent->forceFill(['public_revision_id' => $sale->public_revision_id])->save();
    $this->get(route('marketplace.show', $rent->public_id), ['X-Inertia' => 'true'])->assertNotFound()->assertJsonPath('props', []);
    $this->get(route('marketplace.show', $sale->public_id), ['X-Inertia' => 'true'])->assertOk()->assertJsonPath('props.listing.publisher_display_name', 'Second approved identity');
});
