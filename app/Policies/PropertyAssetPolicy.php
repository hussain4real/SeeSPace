<?php

namespace App\Policies;

use App\Models\PropertyAsset;
use App\Models\Publisher;
use App\Models\User;
use Illuminate\Auth\Access\Response;

class PropertyAssetPolicy
{
    public function create(User $user): bool
    {
        return Publisher::query()->approved()->where('user_id', $user->id)->exists();
    }

    public function update(User $user, PropertyAsset $asset): Response
    {
        return $this->allowed($user, $asset, 'can_edit') ? Response::allow() : Response::denyAsNotFound();
    }

    public function withdraw(User $user, PropertyAsset $asset): Response
    {
        return $this->allowed($user, $asset, 'can_withdraw') ? Response::allow() : Response::denyAsNotFound();
    }

    public function revokeMandate(User $user, PropertyAsset $asset): Response
    {
        return Publisher::query()->approved()->whereKey($asset->publisher_id)->where('user_id', $user->id)->exists()
            ? Response::allow() : Response::denyAsNotFound();
    }

    private function allowed(User $user, PropertyAsset $asset, string $capability): bool
    {
        if (! $asset->publisher()->approved()->exists()) {
            return false;
        }
        $publisher = Publisher::query()->approved()->where('user_id', $user->id)->first();
        if (! $publisher) {
            return false;
        }
        if ($publisher->id === $asset->publisher_id) {
            return true;
        }

        return $asset->mandates()->active()->where('publisher_id', $publisher->id)->where($capability, true)->exists();
    }
}
