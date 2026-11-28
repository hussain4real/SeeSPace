<?php

use App\Actions\Teams\DeleteAccount;
use App\Http\Middleware\HandleInertiaRequests;
use App\Models\Listing;
use App\Models\ListingRevision;
use App\Models\PropertyAsset;
use App\Models\Publisher;
use App\Models\Team;
use App\Models\User;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\DB;
use Illuminate\Validation\ValidationException;

function nameReviewer(Publisher $publisher): User
{
    $user = User::factory()->create();
    DB::table('publisher_name_reviewers')->insert(['publisher_id' => $publisher->id, 'user_id' => $user->id]);

    return $user;
}

function requestName($test, Publisher $publisher, string $name): int
{
    return $test->actingAs($publisher->user)->postJson(route('publisher.name-requests.store'), ['name' => $name])->assertCreated()->json('request_id');
}

test('name review approves only the exact pending request and leaves the last approved name intact until then', function () {
    $publisher = Publisher::factory()->approved()->create(['approved_display_name' => 'Old public name', 'display_name_approved_at' => now()->subDay()]);
    $reviewer = nameReviewer($publisher);
    $first = requestName($this, $publisher, 'PRIVATE FIRST');
    $second = requestName($this, $publisher, 'Approved replacement');
    expect($publisher->fresh()->approved_display_name)->toBe('Old public name');
    $this->actingAs($reviewer)->postJson(route('publisher.name-requests.review', [$publisher->id, $first]), ['decision' => 'approve'])->assertConflict();
    $this->postJson(route('publisher.name-requests.review', [$publisher->id, $second]), ['decision' => 'approve', 'name' => 'ATTACKER REPLACEMENT'])->assertOk();
    expect($publisher->fresh()->approved_display_name)->toBe('Approved replacement');
    $this->postJson(route('publisher.name-requests.review', [$publisher->id, $second]), ['decision' => 'reject'])->assertConflict();
    $this->assertDatabaseHas('publisher_audit_events', ['publisher_id' => $publisher->id, 'event' => 'name_approved', 'name_request_id' => $second]);
});

test('review authority is publisher scoped revoked fail closed and cannot self approve', function () {
    $publisher = Publisher::factory()->approved()->create();
    $foreign = Publisher::factory()->approved()->create();
    $id = requestName($this, $publisher, 'PRIVATE NAME');
    $reviewer = nameReviewer($foreign);
    $url = route('publisher.name-requests.review', [$publisher->id, $id]);
    $this->actingAs($reviewer)->postJson($url, ['decision' => 'approve'])->assertNotFound();
    $this->postJson(route('publisher.name-requests.review', [$foreign->id, $id]), ['decision' => 'approve'])->assertNotFound();
    DB::table('publisher_name_reviewers')->insert(['publisher_id' => $publisher->id, 'user_id' => $reviewer->id, 'revoked_at' => now()]);
    $this->postJson($url, ['decision' => 'approve'])->assertNotFound();
    DB::table('publisher_name_reviewers')->insert(['publisher_id' => $publisher->id, 'user_id' => $publisher->user_id]);
    $this->actingAs($publisher->user)->postJson($url, ['decision' => 'approve'])->assertNotFound();
    expect($publisher->fresh()->approved_display_name)->toBeNull();
});

test('rejection and invalid decisions never change public names', function () {
    $publisher = Publisher::factory()->approved()->create(['approved_display_name' => 'Original', 'display_name_approved_at' => now()]);
    $reviewer = nameReviewer($publisher);
    $id = requestName($this, $publisher, 'PRIVATE REJECTED');
    $url = route('publisher.name-requests.review', [$publisher->id, $id]);
    $this->actingAs($reviewer)->postJson($url, ['decision' => 'publish'])->assertUnprocessable();
    $this->postJson($url, ['decision' => 'reject'])->assertOk();
    expect($publisher->fresh()->approved_display_name)->toBe('Original');
    $this->assertDatabaseHas('publisher_name_requests', ['id' => $id, 'status' => 'rejected']);
});

test('a stale browser review returns to the current request with a decision error', function () {
    $publisher = Publisher::factory()->approved()->create();
    $reviewer = nameReviewer($publisher);
    $original = requestName($this, $publisher, 'Superseded proposal');
    $current = requestName($this, $publisher, 'Current proposal');
    $reviewPage = route('publisher.display-name.review', $publisher->id);

    $this->actingAs($reviewer)
        ->from($reviewPage)
        ->post(route('publisher.name-requests.review', [$publisher->id, $original]), ['decision' => 'approve'])
        ->assertRedirect($reviewPage)
        ->assertSessionHasErrors(['decision' => 'This request has changed. Review the current proposal before deciding.']);

    $this->get($reviewPage)->assertOk()->assertSee('Current proposal')->assertDontSee('Superseded proposal');
    $this->assertDatabaseHas('publisher_name_requests', ['id' => $current, 'status' => 'pending']);
    expect($publisher->refresh()->approved_display_name)->toBeNull();
});

test('unapproved publishers and invalid names cannot create requests', function () {
    $publisher = Publisher::factory()->create();
    $this->actingAs($publisher->user)->postJson(route('publisher.name-requests.store'), ['name' => 'New name'])->assertNotFound();
    $publisher->forceFill(['approved_at' => now()])->save();
    foreach (['', str_repeat('x', 161), "Name\nInjected"] as $name) {
        $this->postJson(route('publisher.name-requests.store'), ['name' => $name])->assertUnprocessable();
    }
    $this->assertDatabaseCount('publisher_name_requests', 0);
});

test('account closure preserves earlier withdrawal and revocation dates', function () {
    $this->freezeSecond();
    $revokedAt = now()->subDays(2);
    $withdrawnAt = now()->subDay();
    $publisher = Publisher::factory()->approved()->create(['revoked_at' => $revokedAt]);
    $asset = PropertyAsset::factory()->for($publisher)->create();
    $withdrawn = Listing::factory()->for($asset)->create(['withdrawn_at' => $withdrawnAt]);
    $active = Listing::factory()->for($asset)->create();

    app(DeleteAccount::class)->handle($publisher->user);

    expect($publisher->refresh()->revoked_at->equalTo($revokedAt))->toBeTrue();
    expect($withdrawn->refresh()->withdrawn_at->equalTo($withdrawnAt))->toBeTrue();
    expect($active->refresh()->withdrawn_at->equalTo(now()))->toBeTrue();
    $this->assertDatabaseHas('publisher_audit_events', ['publisher_id' => $publisher->id, 'event' => 'account_closed']);
});

test('account closure withdraws only owned inventory cancels pending names and retains private audit', function () {
    $publisher = Publisher::factory()->approved()->create();
    $other = Publisher::factory()->approved()->create();
    $listing = Listing::factory()->for(PropertyAsset::factory()->for($publisher))->create();
    $untouched = Listing::factory()->for(PropertyAsset::factory()->for($other))->create();
    $id = requestName($this, $publisher, 'PRIVATE CLOSED NAME');
    $actorId = $publisher->user_id;
    app(DeleteAccount::class)->handle($publisher->user);
    expect($listing->fresh()->withdrawn_at)->not->toBeNull();
    expect($untouched->fresh()->withdrawn_at)->toBeNull();
    expect($publisher->fresh()->user_id)->toBeNull();
    $this->assertDatabaseHas('publisher_name_requests', ['id' => $id, 'status' => 'cancelled']);
    $this->assertDatabaseHas('publisher_audit_events', ['publisher_id' => $publisher->id, 'actor_id' => $actorId, 'event' => 'account_closed']);
    $this->get(route('marketplace.show', $listing->public_id))->assertNotFound()->assertDontSee('PRIVATE CLOSED NAME');
});

test('private workflow pages enforce scope and public surfaces never expose pending requests or audit', function () {
    $this->withHeader('X-Inertia-Version', (new HandleInertiaRequests)->version(Request::create('/')));
    $publisher = Publisher::factory()->approved()->create(['approved_display_name' => 'Approved Public', 'display_name_approved_at' => now()->subDay()]);
    $reviewer = nameReviewer($publisher);
    $listing = Listing::factory()->for(PropertyAsset::factory()->for($publisher))->create();
    $revision = ListingRevision::factory()->for($listing)->create(['approved_at' => now()->subMinute(), 'currency' => 'NGN', 'rental_period' => 'month']);
    $listing->forceFill(['public_revision_id' => $revision->id])->save();
    $id = requestName($this, $publisher, 'PRIVATE REQUEST SENTINEL');
    $this->get(route('publisher.display-name'))->assertOk()->assertHeader('Cache-Control', 'no-store, private');
    foreach ([route('home'), route('marketplace.index'), route('marketplace.show', $listing->public_id), route('marketplace.sitemap')] as $url) {
        $this->get($url)->assertOk()->assertDontSee('PRIVATE REQUEST SENTINEL')->assertDontSee('name_requested');
    }
    $this->actingAs(User::factory()->create())->get(route('publisher.display-name.review', $publisher->id))->assertNotFound();
    $this->actingAs($reviewer)->get(route('publisher.display-name.review', $publisher->id))->assertOk()->assertHeader('Cache-Control', 'no-store, private');
    $this->postJson(route('publisher.name-requests.review', [$publisher->id, $id]), ['decision' => 'approve'])->assertOk();
    $this->get(route('marketplace.show', $listing->public_id), ['X-Inertia' => 'true'])->assertOk()->assertJsonPath('props.listing.publisher_display_name', 'PRIVATE REQUEST SENTINEL');
    app(DeleteAccount::class)->handle($publisher->user);
    $this->get(route('marketplace.show', $listing->public_id))->assertNotFound()->assertDontSee('PRIVATE REQUEST SENTINEL')->assertDontSee('Approved Public');
    foreach ([route('home'), route('marketplace.index'), route('marketplace.sitemap')] as $url) {
        $this->get($url)->assertOk()->assertDontSee($listing->public_id)->assertDontSee('PRIVATE REQUEST SENTINEL')->assertDontSee('Approved Public');
    }
    $this->postJson(route('publisher.name-requests.review', [$publisher->id, $id]), ['decision' => 'approve'])->assertNotFound();
});

test('sole owner safeguard rolls back closure without changing inventory name requests or audit', function () {
    $publisher = Publisher::factory()->approved()->create();
    $team = Team::factory()->create(['is_personal' => false]);
    $team->members()->attach($publisher->user_id, ['role' => 'owner']);
    $listing = Listing::factory()->for(PropertyAsset::factory()->for($publisher))->create();
    $id = requestName($this, $publisher, 'Still pending');
    expect(fn () => app(DeleteAccount::class)->handle($publisher->user))->toThrow(ValidationException::class);
    expect($listing->fresh()->withdrawn_at)->toBeNull();
    expect($publisher->fresh()->revoked_at)->toBeNull();
    $this->assertDatabaseHas('publisher_name_requests', ['id' => $id, 'status' => 'pending']);
    $this->assertDatabaseMissing('publisher_audit_events', ['event' => 'account_closed']);
});

test('guests and unverified users cannot access name workflows and team ownership grants no review authority', function () {
    $publisher = Publisher::factory()->approved()->create();
    $this->postJson(route('publisher.name-requests.store'), ['name' => 'Guest'])->assertUnauthorized();
    $this->get(route('publisher.display-name'))->assertRedirect(route('login'));
    $publisher->user->forceFill(['email_verified_at' => null])->save();
    $this->actingAs($publisher->user)->postJson(route('publisher.name-requests.store'), ['name' => 'Unverified'])->assertForbidden();
    $publisher->user->forceFill(['email_verified_at' => now()])->save();
    $id = requestName($this, $publisher, 'Requested');
    $teamOwner = User::factory()->create();
    $team = Team::factory()->create();
    $team->members()->attach([$teamOwner->id => ['role' => 'owner'], $publisher->user_id => ['role' => 'member']]);
    $this->actingAs($teamOwner)->postJson(route('publisher.name-requests.review', [$publisher->id, $id]), ['decision' => 'approve'])->assertNotFound();
});

test('profile settings only advertise publisher name management to approved publishers', function () {
    $user = User::factory()->create();
    $this->actingAs($user)->get(route('profile.edit'))->assertInertia(fn ($page) => $page->where('canManagePublisherName', false));
    $publisher = Publisher::factory()->approved()->create(['user_id' => $user->id]);
    $this->get(route('profile.edit'))->assertInertia(fn ($page) => $page->where('canManagePublisherName', true));
    $user->forceFill(['email_verified_at' => null])->save();
    $this->get(route('profile.edit'))->assertInertia(fn ($page) => $page->where('canManagePublisherName', false));
    $user->forceFill(['email_verified_at' => now()])->save();
    $publisher->forceFill(['revoked_at' => now()])->save();
    $this->get(route('profile.edit'))->assertInertia(fn ($page) => $page->where('canManagePublisherName', false));
});
