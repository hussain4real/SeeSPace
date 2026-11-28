<?php

namespace App\Policies;

use App\Models\Listing;
use App\Models\User;
use Illuminate\Auth\Access\Response;

class ListingPolicy
{
    public function __construct(private PropertyAssetPolicy $assets) {}

    public function view(User $user, Listing $listing): Response
    {
        return $this->assets->update($user, $listing->propertyAsset()->firstOrFail());
    }

    public function update(User $user, Listing $listing): Response
    {
        return $this->view($user, $listing);
    }

    public function withdraw(User $user, Listing $listing): Response
    {
        return $this->assets->withdraw($user, $listing->propertyAsset()->firstOrFail());
    }
}
