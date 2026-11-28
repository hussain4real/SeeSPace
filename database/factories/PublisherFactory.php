<?php

namespace Database\Factories;

use App\Models\Publisher;
use App\Models\User;
use Illuminate\Database\Eloquent\Factories\Factory;

/** @extends Factory<Publisher> */
class PublisherFactory extends Factory
{
    /** @return array<string, mixed> */
    public function definition(): array
    {
        return ['user_id' => User::factory(), 'approved_at' => null, 'revoked_at' => null];
    }

    public function approved(): static
    {
        return $this->state(fn () => ['approved_at' => now()]);
    }
}
