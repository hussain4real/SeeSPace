<?php

namespace Database\Factories;

use App\Models\Listing;
use App\Models\ListingRevision;
use Illuminate\Database\Eloquent\Factories\Factory;

/** @extends Factory<ListingRevision> */
class ListingRevisionFactory extends Factory
{
    /** @return array<string, mixed> */
    public function definition(): array
    {
        return ['listing_id' => Listing::factory(), 'title' => 'Courtyard house', 'description' => 'A bright home with a shaded courtyard.', 'purpose' => 'rent', 'category' => 'house', 'city' => 'Test City', 'area' => 'Test Area', 'price_units' => 1250000, 'currency' => 'XTS', 'rental_period' => 'test-period', 'bedrooms' => 2, 'bathrooms' => 1, 'size' => null, 'size_unit' => null, 'approved_at' => null];
    }
}
