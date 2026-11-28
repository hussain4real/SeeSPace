<?php

namespace App\Http\Resources;

use App\Data\ListingPrice;
use App\Models\ListingRevision;
use Illuminate\Http\Request;
use Illuminate\Http\Resources\Json\JsonResource;

/** @mixin ListingRevision */
class PublicListingResource extends JsonResource
{
    /** @return array<string, mixed> */
    public function toArray(Request $request): array
    {
        return [
            'reference' => $this->public_id,
            'url' => route('marketplace.show', $this->public_id, false),
            'title' => $this->title, 'description' => $this->description,
            'purpose' => $this->purpose, 'category' => $this->category,
            'city' => $this->city, 'area' => $this->area,
            'price' => ['amount' => ListingPrice::amount($this->price_units), 'currency' => $this->currency, 'rental_period' => $this->rental_period],
            'bedrooms' => $this->category === 'house' ? $this->bedrooms : null,
            'bathrooms' => $this->category === 'house' ? $this->bathrooms : null,
            'size' => $this->size, 'size_unit' => $this->size_unit,
            'media' => $this->hasCoverImage() ? [[
                'url' => route('marketplace.cover', [$this->public_id, $this->cover_image_id], false),
                'alt' => $this->cover_image_alt,
            ]] : [],
            'publisher_display_name' => $this->publisher_display_name,
        ];
    }
}
