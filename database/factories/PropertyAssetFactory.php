<?php

namespace Database\Factories;

use App\Models\PropertyAsset;
use App\Models\Publisher;
use Illuminate\Database\Eloquent\Factories\Factory;

/** @extends Factory<PropertyAsset> */
class PropertyAssetFactory extends Factory
{
    /** @return array<string, mixed> */
    public function definition(): array
    {
        return ['publisher_id' => Publisher::factory()->approved(), 'category' => 'house', 'private_address' => 'PRIVATE-ADDRESS-SENTINEL'];
    }
}
