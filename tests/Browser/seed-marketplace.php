<?php

use App\Models\Listing;
use App\Models\ListingRevision;
use App\Models\PropertyAsset;
use App\Models\Publisher;
use Illuminate\Support\Facades\Artisan;

require __DIR__.'/bootstrap-marketplace.php';
marketplaceBrowserApp(initialize: true);
Artisan::call('migrate', ['--force' => true, '--no-interaction' => true]);
$publisher = Publisher::factory()->approved()->create();
$references = [];
for ($index = 0; $index < 17; $index++) {
    $isLand = $index === 16;
    $asset = PropertyAsset::factory()->for($publisher)->create(['category' => $isLand ? 'land' : 'house']);
    $listing = Listing::factory()->for($asset)->create();
    $revision = ListingRevision::factory()->for($listing)->create([
        'title' => $isLand ? 'Browser Land' : 'Browser House '.($index + 1),
        'purpose' => $isLand ? 'sale' : 'rent',
        'category' => $asset->category,
        'price_units' => (100 + $index) * 10000,
        'currency' => 'NGN',
        'rental_period' => $isLand ? null : 'month',
        'bedrooms' => $isLand ? null : 2,
        'bathrooms' => $isLand ? null : 1,
        'approved_at' => $isLand ? now() : now()->subMinute(),
    ]);
    $listing->forceFill(['public_revision_id' => $revision->id])->save();
    $references[] = $listing->public_id;
}
$yearListing = Listing::factory()->for(PropertyAsset::factory()->for($publisher))->create();
$yearRevision = ListingRevision::factory()->for($yearListing)->create(['title' => 'Browser Yearly House', 'currency' => 'NGN', 'rental_period' => 'year', 'price_units' => 500000, 'approved_at' => now()->subMinutes(2)]);
$yearListing->forceFill(['public_revision_id' => $yearRevision->id])->save();
$fixtures = ['year' => $yearListing->public_id, 'land' => $references[16], 'rent' => array_slice($references, 0, 16)];
file_put_contents(getenv('SEESPACE_BROWSER_DIRECTORY').'/fixtures.json', json_encode($fixtures, JSON_PRETTY_PRINT | JSON_THROW_ON_ERROR));
echo json_encode($fixtures, JSON_PRETTY_PRINT | JSON_THROW_ON_ERROR).PHP_EOL;
