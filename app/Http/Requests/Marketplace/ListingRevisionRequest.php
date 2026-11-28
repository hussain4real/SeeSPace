<?php

namespace App\Http\Requests\Marketplace;

use App\Data\ListingPrice;
use App\Models\Listing;
use App\Models\PropertyAsset;
use Illuminate\Foundation\Http\FormRequest;
use Illuminate\Support\Facades\Gate;
use Illuminate\Validation\Rule;

class ListingRevisionRequest extends FormRequest
{
    public function authorize(): bool
    {
        $target = $this->route('listing') ?? $this->route('asset');
        abort_unless($target instanceof Listing || $target instanceof PropertyAsset, 404);
        Gate::authorize('update', $target);

        return true;
    }

    /** @return array<string, mixed> */
    public function rules(): array
    {
        return [
            'title' => ['required', 'string', 'max:160'],
            'description' => ['required', 'string', 'max:5000'],
            'purpose' => ['required', Rule::in(['rent', 'sale'])],
            'city' => ['required', 'string', 'max:100'],
            'area' => ['required', 'string', 'max:100'],
            'amount' => ['required', 'string', 'regex:/^(0|[1-9][0-9]{0,12})(\.[0-9]{1,4})?$/D', function (string $attribute, mixed $value, \Closure $fail): void {
                if (is_string($value) && preg_match('/^(0|[1-9][0-9]{0,12})(\.[0-9]{1,4})?$/D', $value) && ListingPrice::units($value) === 0) {
                    $fail('The amount must be greater than zero.');
                }
            }],
            'currency' => ['required', 'string', Rule::in(config('marketplace.currencies', []))],
            'rental_period' => ['required_if:purpose,rent', 'prohibited_if:purpose,sale', 'nullable', 'string', Rule::in(config('marketplace.rental_periods', []))],
            'bedrooms' => ['nullable', 'integer', 'min:0', 'max:65535'],
            'bathrooms' => ['nullable', 'integer', 'min:0', 'max:65535'],
            'size' => ['nullable', 'required_with:size_unit', 'numeric', 'gt:0', 'decimal:0,2', 'max:9999999999.99'],
            'size_unit' => ['nullable', 'required_with:size', 'string', 'max:32'],
            'publisher_id' => ['prohibited'], 'property_asset_id' => ['prohibited'],
            'approved_at' => ['prohibited'], 'public_revision_id' => ['prohibited'],
            'category' => ['prohibited'], 'media' => ['prohibited'],
            'cover_image_id' => ['prohibited'], 'cover_image_alt' => ['prohibited'],
        ];
    }

    /** @return array<string, mixed> */
    public function revisionAttributes(PropertyAsset $asset): array
    {
        $data = $this->safe()->only(['title', 'description', 'purpose', 'city', 'area', 'currency', 'rental_period', 'bedrooms', 'bathrooms', 'size', 'size_unit']);
        abort_if($asset->category === 'land' && ($this->filled('bedrooms') || $this->filled('bathrooms')), 422, 'Bedroom and bathroom counts apply only to houses.');

        return [...$data, 'price_units' => ListingPrice::units($this->string('amount')->toString()), 'category' => $asset->category, 'submitted_by' => $this->user()?->id];
    }
}
