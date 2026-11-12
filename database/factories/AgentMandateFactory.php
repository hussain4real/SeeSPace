<?php

namespace Database\Factories;

use App\Models\AgentMandate;
use App\Models\PropertyAsset;
use App\Models\Publisher;
use Illuminate\Database\Eloquent\Factories\Factory;

/** @extends Factory<AgentMandate> */
class AgentMandateFactory extends Factory
{
    /** @return array<string, mixed> */
    public function definition(): array
    {
        return ['property_asset_id' => PropertyAsset::factory(), 'publisher_id' => Publisher::factory()->approved(), 'starts_at' => now()->subDay(), 'expires_at' => now()->addDay(), 'can_edit' => true, 'can_withdraw' => false];
    }
}
