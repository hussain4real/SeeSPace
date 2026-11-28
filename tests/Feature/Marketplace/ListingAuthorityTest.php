<?php

use App\Enums\TeamRole;
use App\Http\Middleware\HandleInertiaRequests;
use App\Models\AgentMandate;
use App\Models\Listing;
use App\Models\ListingRevision;
use App\Models\PropertyAsset;
use App\Models\Publisher;
use App\Models\User;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\Gate;
use Illuminate\Support\Facades\Http;
use Illuminate\Support\Facades\Mail;
use Illuminate\Support\Facades\Notification;
use Illuminate\Support\Facades\Queue;

beforeEach(function () {
    $this->withHeader('X-Inertia-Version', (new HandleInertiaRequests)->version(Request::create('/')));
    config(['marketplace.currencies' => ['XTS'], 'marketplace.rental_periods' => ['test-period']]);
});

function revisionInput(array $attributes = []): array
{
    return [...['title' => 'A new private draft', 'description' => 'PRIVATE-REVISION-SENTINEL', 'purpose' => 'rent', 'city' => 'Test City', 'area' => 'Test Area', 'amount' => '1234567890123.4567', 'currency' => 'XTS', 'rental_period' => 'test-period', 'bedrooms' => 2, 'bathrooms' => 1], ...$attributes];
}

test('approved publishers create their own asset and a private immutable listing revision', function () {
    $publisher = Publisher::factory()->approved()->create();
    Http::preventStrayRequests();
    $asset = $this->actingAs($publisher->user)->postJson(route('publisher.assets.store'), ['category' => 'house', 'private_address' => 'PRIVATE-ASSET'])->assertCreated();

    $response = $this->postJson(route('publisher.listings.store', $asset->json('id')), revisionInput());

    $response->assertCreated();
    $this->assertDatabaseHas('property_assets', ['id' => $asset->json('id'), 'publisher_id' => $publisher->id, 'private_address' => 'PRIVATE-ASSET']);
    $this->assertDatabaseHas('listing_revisions', ['listing_id' => $response->json('id'), 'price_units' => 12345678901234567, 'submitted_by' => $publisher->user_id, 'approved_at' => null]);
    $this->assertDatabaseHas('listings', ['id' => $response->json('id'), 'public_revision_id' => null]);
    $this->get(route('marketplace.show', $response->json('public_id')))->assertNotFound();
    $revision = ListingRevision::query()->firstOrFail();
    expect(fn () => $revision->forceFill(['title' => 'mutated'])->save())->toThrow(LogicException::class);
    expect(fn () => $revision->delete())->toThrow(LogicException::class);
    Http::assertNothingSent();
});

test('editing a published listing appends a revision and preserves the approved version', function () {
    $listing = Listing::factory()->published()->create();
    $owner = $listing->propertyAsset->publisher->user;
    $original = ListingRevision::query()->findOrFail($listing->public_revision_id)->getAttributes();

    $this->actingAs($owner)->postJson(route('publisher.listings.update', $listing), revisionInput())->assertCreated();

    expect(ListingRevision::query()->findOrFail($listing->public_revision_id)->getAttributes())->toBe($original);
    $this->assertDatabaseCount('listing_revisions', 2);
    $this->get(route('marketplace.show', $listing->public_id), ['X-Inertia' => 'true'])->assertJsonPath('props.listing.title', 'Courtyard house')->assertDontSee('PRIVATE-REVISION-SENTINEL');
});

test('asset policies allow only approved owners or active scoped delegates', function (string $actor, bool $edit, bool $withdraw) {
    $this->freezeTime();
    $asset = PropertyAsset::factory()->create();
    $publisher = Publisher::factory()->approved()->create();
    $user = $publisher->user;
    if ($actor === 'owner') {
        $user = $asset->publisher->user;
    } elseif ($actor === 'team-owner') {
        $asset->publisher->user->currentTeam->members()->attach($user, ['role' => TeamRole::Owner->value]);
    } elseif ($actor === 'unapproved') {
        $publisher->forceFill(['approved_at' => null])->save();
    } elseif ($actor === 'publisher-revoked') {
        $publisher->forceFill(['revoked_at' => now()])->save();
        AgentMandate::factory()->for($asset)->for($publisher)->create();
    } elseif ($actor !== 'unrelated') {
        $mandate = AgentMandate::factory()->for($asset)->for($publisher)->create(['can_withdraw' => $actor === 'full-delegate']);
        if ($actor === 'revoked') {
            $mandate->forceFill(['revoked_at' => now()])->save();
        } elseif ($actor === 'expired') {
            $mandate->forceFill(['expires_at' => now()])->save();
        } elseif ($actor === 'future') {
            $mandate->forceFill(['starts_at' => now()->addSecond()])->save();
        } elseif ($actor === 'wrong-asset') {
            $asset = PropertyAsset::factory()->create();
        }
    }

    expect(Gate::forUser($user)->allows('update', $asset))->toBe($edit);
    expect(Gate::forUser($user)->allows('withdraw', $asset))->toBe($withdraw);
    expect(Gate::forUser($user)->allows('revokeMandate', $asset))->toBe($actor === 'owner');
})->with([
    'owner' => ['owner', true, true],
    'edit delegate' => ['delegate', true, false],
    'full delegate' => ['full-delegate', true, true],
    'team powers do not apply' => ['team-owner', false, false],
    'unapproved' => ['unapproved', false, false],
    'unrelated' => ['unrelated', false, false],
    'revoked publisher' => ['publisher-revoked', false, false],
    'revoked grant' => ['revoked', false, false],
    'expired' => ['expired', false, false],
    'not started' => ['future', false, false],
    'other asset' => ['wrong-asset', false, false],
]);

test('mandate revocation denies the next read edit and withdrawal without side effects', function () {
    $this->freezeTime();
    $listing = Listing::factory()->published()->create();
    $asset = $listing->propertyAsset;
    $agent = Publisher::factory()->approved()->create();
    $mandate = AgentMandate::factory()->for($asset)->for($agent, 'publisher')->create(['can_withdraw' => true]);
    $this->actingAs($agent->user)->postJson(route('publisher.listings.update', $listing), revisionInput())->assertCreated();
    $this->actingAs($asset->publisher->user)->deleteJson(route('publisher.mandates.destroy', [$asset, $mandate]))->assertNoContent();
    $before = $listing->fresh()->getAttributes();
    Mail::fake();
    Notification::fake();
    Queue::fake();
    Http::preventStrayRequests();

    $this->actingAs($agent->user)->getJson(route('publisher.listings.show', $listing))->assertNotFound();
    $this->postJson(route('publisher.listings.update', $listing), revisionInput())->assertNotFound();
    $this->deleteJson(route('publisher.listings.withdraw', $listing))->assertNotFound();

    expect($listing->fresh()->getAttributes())->toBe($before);
    $this->assertDatabaseCount('listing_revisions', 2);
    $this->assertDatabaseHas('agent_mandates', ['id' => $mandate->id, 'revoked_at' => now()]);
    Mail::assertNothingSent();
    Notification::assertNothingSent();
    Queue::assertNothingPushed();
    Http::assertNothingSent();
});

test('unrelated publishers cannot enumerate private records or mutate them', function () {
    $listing = Listing::factory()->published()->create();
    $stranger = Publisher::factory()->approved()->create();
    $before = $listing->fresh()->getAttributes();

    $this->actingAs($stranger->user)->getJson(route('publisher.listings.show', $listing))->assertNotFound();
    $this->postJson(route('publisher.listings.update', $listing), revisionInput())->assertNotFound();
    $this->postJson(route('publisher.listings.store', $listing->propertyAsset), revisionInput())->assertNotFound();
    $this->deleteJson(route('publisher.listings.withdraw', $listing))->assertNotFound();

    expect($listing->fresh()->getAttributes())->toBe($before);
    $this->assertDatabaseCount('listing_revisions', 1);
    $this->assertDatabaseCount('listings', 1);
});

test('guests cannot read or change private listings', function () {
    $listing = Listing::factory()->create();

    $this->get(route('publisher.listings.show', $listing))->assertRedirect(route('login'));
    $this->postJson(route('publisher.listings.update', $listing), revisionInput())->assertUnauthorized();
    $this->deleteJson(route('publisher.listings.withdraw', $listing))->assertUnauthorized();

    $this->assertDatabaseCount('listing_revisions', 0);
});

test('ordinary accounts cannot create assets or approve themselves', function () {
    $user = User::factory()->create();

    $this->actingAs($user)->postJson(route('publisher.assets.store'), ['category' => 'house', 'approved_at' => now()])->assertForbidden();

    $this->assertDatabaseCount('property_assets', 0);
    $this->assertDatabaseCount('publishers', 0);
});

test('withdrawal immediately removes all public surfaces and edits cannot restore it', function () {
    $listing = Listing::factory()->published()->create();

    $this->actingAs($listing->propertyAsset->publisher->user)->deleteJson(route('publisher.listings.withdraw', $listing))->assertNoContent();
    $this->postJson(route('publisher.listings.update', $listing), revisionInput())->assertCreated();

    $this->assertDatabaseMissing('listings', ['id' => $listing->id, 'withdrawn_at' => null]);
    $this->get(route('marketplace.show', $listing->public_id))->assertNotFound();
    $this->get(route('marketplace.index'), ['X-Inertia' => 'true'])->assertJsonCount(0, 'props.listings');
    expect($this->get(route('marketplace.sitemap'))->streamedContent())->not->toContain($listing->public_id);
});

test('forged publication authority and invalid pricing are rejected without a new revision', function (array $attributes, string $field) {
    $listing = Listing::factory()->create();

    $this->actingAs($listing->propertyAsset->publisher->user)->postJson(route('publisher.listings.update', $listing), revisionInput($attributes))->assertUnprocessable()->assertJsonValidationErrors($field);

    $this->assertDatabaseCount('listing_revisions', 0);
    $this->assertDatabaseHas('listings', ['id' => $listing->id, 'public_revision_id' => null]);
})->with([
    'publisher' => [['publisher_id' => 5], 'publisher_id'],
    'foreign asset' => [['property_asset_id' => 5], 'property_asset_id'],
    'approval' => [['approved_at' => '2026-11-12'], 'approved_at'],
    'publication pointer' => [['public_revision_id' => 5], 'public_revision_id'],
    'unsupported category' => [['category' => 'office'], 'category'],
    'private media' => [['media' => ['/storage/private/evidence.jpg']], 'media'],
    'two purposes' => [['purpose' => 'rent,sale'], 'purpose'],
    'currency' => [['currency' => 'NGN'], 'currency'],
    'period' => [['rental_period' => 'monthly'], 'rental_period'],
    'zero' => [['amount' => '0'], 'amount'],
    'negative' => [['amount' => '-1'], 'amount'],
    'float input' => [['amount' => 1.25], 'amount'],
    'exponent' => [['amount' => '1e5'], 'amount'],
    'excess precision' => [['amount' => '1.12345'], 'amount'],
    'overflow' => [['amount' => '10000000000000'], 'amount'],
    'sale period' => [['purpose' => 'sale'], 'rental_period'],
]);

test('owners cannot revoke another assets mandate through a forged nested id', function () {
    $asset = PropertyAsset::factory()->create();
    $mandate = AgentMandate::factory()->create();

    $this->actingAs($asset->publisher->user)->deleteJson(route('publisher.mandates.destroy', [$asset, $mandate]))->assertNotFound();

    $this->assertDatabaseHas('agent_mandates', ['id' => $mandate->id, 'revoked_at' => null]);
});

test('land sale submissions retain explicit size units without house or rent fields', function () {
    $asset = PropertyAsset::factory()->create(['category' => 'land']);

    $response = $this->actingAs($asset->publisher->user)->postJson(route('publisher.listings.store', $asset), revisionInput(['purpose' => 'sale', 'rental_period' => null, 'bedrooms' => null, 'bathrooms' => null, 'size' => '650.25', 'size_unit' => 'test-unit', 'public_revision_id' => null, 'media' => []]));

    $response->assertCreated();
    $this->assertDatabaseHas('listing_revisions', ['listing_id' => $response->json('id'), 'purpose' => 'sale', 'category' => 'land', 'rental_period' => null, 'size' => '650.25', 'size_unit' => 'test-unit', 'bedrooms' => null]);
});

test('land submissions reject house counts without inserting a listing', function () {
    $asset = PropertyAsset::factory()->create(['category' => 'land']);

    $this->actingAs($asset->publisher->user)->postJson(route('publisher.listings.store', $asset), revisionInput())->assertUnprocessable()->assertJsonPath('message', 'Bedroom and bathroom counts apply only to houses.');

    $this->assertDatabaseCount('listings', 0);
    $this->assertDatabaseCount('listing_revisions', 0);
});

test('zero counts remain valid for houses', function () {
    $listing = Listing::factory()->create();

    $this->actingAs($listing->propertyAsset->publisher->user)->postJson(route('publisher.listings.update', $listing), revisionInput(['bedrooms' => 0, 'bathrooms' => 0]))->assertCreated();

    $this->assertDatabaseHas('listing_revisions', ['listing_id' => $listing->id, 'bedrooms' => 0, 'bathrooms' => 0]);
});

test('guessed and inaccessible private ids produce identical minimal errors', function () {
    config(['app.debug' => true]);
    $listing = Listing::factory()->create();
    $stranger = Publisher::factory()->approved()->create();

    $denied = $this->actingAs($stranger->user)->getJson(route('publisher.listings.show', $listing))->assertNotFound()->assertExactJson(['message' => 'Not found.']);
    $this->getJson(route('publisher.listings.show', 999999))->assertNotFound()->assertContent($denied->getContent());
});
