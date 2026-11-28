<?php

use App\Models\Listing;
use App\Models\ListingRevision;
use App\Models\PropertyAsset;
use App\Models\Publisher;
use Illuminate\Support\Facades\Storage;
use Illuminate\Support\Str;

test('guests see only the cover attached to the eligible revision and lose access after withdrawal', function () {
    $disk = Storage::fake('local');
    $publisher = Publisher::factory()->approved()->create();
    $listing = Listing::factory()->for(PropertyAsset::factory()->for($publisher))->create();
    $cover = (string) Str::uuid();
    $privateCover = (string) Str::uuid();
    $asset = resource_path('js/assets/prototype/family-house.png');
    foreach ([$cover, $privateCover] as $image) {
        $disk->put('listing-covers/'.$image, file_get_contents($asset));
    }
    $approved = ListingRevision::factory()->for($listing)->create([
        'approved_at' => now(), 'currency' => 'NGN', 'rental_period' => 'month',
        'cover_image_id' => $cover, 'cover_image_alt' => 'A house with a front garden',
    ]);
    ListingRevision::factory()->for($listing)->create([
        'approved_at' => null, 'cover_image_id' => $privateCover, 'cover_image_alt' => 'PRIVATE COVER SENTINEL',
    ]);
    $listing->forceFill(['public_revision_id' => $approved->id])->save();
    $url = route('marketplace.cover', [$listing->public_id, $cover], false);
    $media = [['url' => $url, 'alt' => 'A house with a front garden']];

    foreach ([route('home'), route('marketplace.index')] as $page) {
        $this->get($page)->assertOk()->assertInertia(fn ($page) => $page->where('listings.0.media', $media));
    }
    $this->get(route('marketplace.show', $listing->public_id))->assertOk()
        ->assertInertia(fn ($page) => $page->where('listing.media', $media))
        ->assertDontSee('PRIVATE COVER SENTINEL');
    $response = $this->get($url)->assertOk()->assertHeader('Content-Type', 'image/png')->assertHeader('X-Content-Type-Options', 'nosniff')
        ->assertHeader('Cache-Control', 'no-store, private');
    expect($response->getFile()->getPathname())->toBe($disk->path('listing-covers/'.$cover));
    $this->get(route('marketplace.cover', [$listing->public_id, $privateCover]))->assertNotFound();
    $this->get(route('marketplace.cover', [(string) Str::uuid(), $cover]))->assertNotFound();

    $this->actingAs($publisher->user)
        ->deleteJson(route('publisher.listings.withdraw', $listing))->assertNoContent();

    $this->get($url)->assertNotFound()->assertHeader('Cache-Control', 'no-store, private');
    $this->get(route('marketplace.show', $listing->public_id))->assertNotFound();
    $disk->assertExists('listing-covers/'.$cover);
});

test('an obsolete, missing or unsupported cover cannot be retrieved', function () {
    $disk = Storage::fake('local');
    $publisher = Publisher::factory()->approved()->create();
    $listing = Listing::factory()->for(PropertyAsset::factory()->for($publisher))->create();
    $oldCover = (string) Str::uuid();
    $currentCover = (string) Str::uuid();
    $disk->put('listing-covers/'.$oldCover, file_get_contents(resource_path('js/assets/prototype/land-plot.png')));
    ListingRevision::factory()->for($listing)->create([
        'approved_at' => now()->subDay(), 'cover_image_id' => $oldCover, 'cover_image_alt' => 'Previous cover',
    ]);
    $revision = ListingRevision::factory()->for($listing)->create([
        'approved_at' => now(), 'currency' => 'NGN', 'rental_period' => 'month',
        'cover_image_id' => $currentCover, 'cover_image_alt' => 'Current cover',
    ]);
    $listing->forceFill(['public_revision_id' => $revision->id])->save();
    $currentUrl = route('marketplace.cover', [$listing->public_id, $currentCover]);

    $this->get(route('marketplace.cover', [$listing->public_id, $oldCover]))->assertNotFound();
    $this->get($currentUrl)->assertNotFound();
    $disk->put('listing-covers/'.$currentCover, 'PRIVATE INVALID FILE SENTINEL');
    $this->get($currentUrl)->assertNotFound()->assertDontSee('PRIVATE INVALID FILE SENTINEL');
});
