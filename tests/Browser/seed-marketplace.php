<?php

use App\Actions\Marketplace\PublisherNames;
use App\Models\Listing;
use App\Models\ListingRevision;
use App\Models\PropertyAsset;
use App\Models\Publisher;
use App\Models\User;
use Illuminate\Support\Facades\Artisan;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\Storage;
use Illuminate\Support\Str;

require __DIR__.'/bootstrap-marketplace.php';
marketplaceBrowserApp(initialize: true);
Artisan::call('migrate', ['--force' => true, '--no-interaction' => true]);
$publisher = Publisher::factory()->approved()->create(['approved_display_name' => 'Fixture <Courtyard> & Co', 'display_name_approved_at' => now()->subMinute()]);
$publisher->user->update(['name' => 'PRIVATE-BROWSER-ACCOUNT', 'email' => 'private-browser@example.test']);
$assets = [];
$references = [];
for ($index = 0; $index < 17; $index++) {
    $isLand = $index === 16;
    $asset = PropertyAsset::factory()->for($publisher)->create(['category' => $isLand ? 'land' : 'house']);
    $listing = Listing::factory()->for($asset)->create();
    $revision = ListingRevision::factory()->for($listing)->create([
        'title' => $isLand ? 'Browser Land' : 'Browser House '.($index + 1),
        'description' => $isLand ? 'Disposable sale land description.' : 'Disposable monthly house description.',
        'purpose' => $isLand ? 'sale' : 'rent',
        'category' => $asset->category,
        'price_units' => (100 + $index) * 10000,
        'currency' => 'NGN',
        'rental_period' => $isLand ? null : 'month',
        'bedrooms' => $isLand ? null : 2,
        'bathrooms' => $isLand ? null : 1,
        'size' => $isLand ? '650.75' : '180.50',
        'size_unit' => 'square metres',
        'approved_at' => $isLand ? now() : now()->subMinute(),
    ]);
    $listing->forceFill(['public_revision_id' => $revision->id])->save();
    $references[] = $listing->public_id;
    $assets[] = $asset;
}
$unapprovedNamePublisher = Publisher::factory()->approved()->create(['approved_display_name' => 'PRIVATE-SUBMITTED-NAME']);
$yearListing = Listing::factory()->for(PropertyAsset::factory()->for($unapprovedNamePublisher))->create();
$yearRevision = ListingRevision::factory()->for($yearListing)->create(['title' => 'Browser Yearly House', 'currency' => 'NGN', 'rental_period' => 'year', 'price_units' => 500000, 'approved_at' => now()->subMinutes(2)]);
$yearListing->forceFill(['public_revision_id' => $yearRevision->id])->save();
$fixtures = ['year' => $yearListing->public_id, 'land' => $references[16], 'rent' => array_slice($references, 0, 16)];
$fixtures['matrix'] = [
    ['reference' => $references[0], 'title' => 'Browser House 1', 'description' => 'Disposable monthly house description.', 'category' => 'house', 'purpose' => 'rent', 'city' => 'Test City', 'area' => 'Test Area', 'amount' => '100.0000', 'period' => 'month', 'size' => '180.50', 'bedrooms' => 2, 'bathrooms' => 1],
    ['reference' => $references[16], 'title' => 'Browser Land', 'description' => 'Disposable sale land description.', 'category' => 'land', 'purpose' => 'sale', 'city' => 'Test City', 'area' => 'Test Area', 'amount' => '116.0000', 'period' => null, 'size' => '650.75', 'bedrooms' => null, 'bathrooms' => null],
];
foreach ([
    ['title' => 'Browser Sale House', 'description' => 'Disposable sale house description.', 'category' => 'house', 'purpose' => 'sale', 'city' => 'Fixture Sale City', 'area' => 'Fixture Garden Area', 'amount' => '8750000.2500', 'price_units' => 87500002500, 'period' => null, 'size' => '240.25', 'bedrooms' => 4, 'bathrooms' => 3],
    ['title' => 'Browser Rental Land', 'description' => 'Disposable rental land description.', 'category' => 'land', 'purpose' => 'rent', 'city' => 'Fixture Rent City', 'area' => 'Fixture Meadow Area', 'amount' => '65000.5000', 'price_units' => 650005000, 'period' => 'month', 'size' => '1250.75', 'bedrooms' => null, 'bathrooms' => null],
] as $fixture) {
    $asset = $fixture['category'] === 'house' ? $assets[0] : $assets[16];
    $listing = Listing::factory()->for($asset)->create();
    $cover = (string) Str::uuid();
    [$filename, $alt] = $fixture['category'] === 'house'
        ? ['family-house.png', 'Illustrative house with a landscaped entrance']
        : ['land-plot.png', 'Illustrative open plot bordered by trees'];
    Storage::disk('local')->put('listing-covers/'.$cover, file_get_contents(resource_path('js/assets/prototype/'.$filename)));
    $revision = ListingRevision::factory()->for($listing)->create([
        ...array_intersect_key($fixture, array_flip(['title', 'description', 'category', 'purpose', 'city', 'area', 'price_units', 'size', 'bedrooms', 'bathrooms'])),
        'currency' => 'NGN', 'rental_period' => $fixture['period'], 'size_unit' => 'square metres', 'approved_at' => now()->subMinutes(3),
        'cover_image_id' => $cover, 'cover_image_alt' => $alt,
    ]);
    $listing->forceFill(['public_revision_id' => $revision->id])->save();
    unset($fixture['price_units']);
    $fixtures['matrix'][] = ['reference' => $listing->public_id, 'cover' => route('marketplace.cover', [$listing->public_id, $cover], false), 'cover_alt' => $alt, ...$fixture];
}
$fixtures['dual_assets'] = ['house' => $assets[0]->id, 'land' => $assets[16]->id];
$reviewer = User::factory()->create(['email' => 'reviewer-workflow@example.test']);
$publisherUser = $unapprovedNamePublisher->user;
$publisherUser->update(['email' => 'publisher-workflow@example.test']);
DB::table('publisher_name_reviewers')->insert(['publisher_id' => $unapprovedNamePublisher->id, 'user_id' => $reviewer->id]);
$original = 'PRIVATE ORIGINAL BROWSER PROPOSAL';
app(PublisherNames::class)->request($publisherUser, $original);
$fixtures['name_review'] = ['publisher' => $unapprovedNamePublisher->id, 'reviewer' => $reviewer->id, 'email' => $reviewer->email, 'original' => $original, 'replacement' => 'PRIVATE UPDATED BROWSER PROPOSAL'];
file_put_contents(getenv('SEESPACE_BROWSER_DIRECTORY').'/fixtures.json', json_encode($fixtures, JSON_PRETTY_PRINT | JSON_THROW_ON_ERROR));
echo json_encode($fixtures, JSON_PRETTY_PRINT | JSON_THROW_ON_ERROR).PHP_EOL;
