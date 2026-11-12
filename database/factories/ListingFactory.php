<?php

namespace Database\Factories;

use App\Models\Listing;
use App\Models\ListingRevision;
use App\Models\PropertyAsset;
use Illuminate\Database\Eloquent\Factories\Factory;

/** @extends Factory<Listing> */
class ListingFactory extends Factory
{
    /** @return array<string, mixed> */
    public function definition(): array
    {
        return ['property_asset_id' => PropertyAsset::factory()];
    }

    public function published(): static
    {
        return $this->afterCreating(function (Listing $listing): void {
            $revision = ListingRevision::factory()->for($listing)->create([
                'category' => $listing->propertyAsset->category,
                'approved_at' => now(),
            ]);
            $listing->forceFill(['public_revision_id' => $revision->id])->save();
        });
    }
}
