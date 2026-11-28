<?php

namespace App\Http\Requests\Marketplace;

use App\Data\ListingPrice;
use Illuminate\Contracts\Validation\Validator;
use Illuminate\Foundation\Http\FormRequest;
use Illuminate\Http\Exceptions\HttpResponseException;
use Illuminate\Pagination\Cursor;
use Illuminate\Support\Str;
use Illuminate\Validation\Rule;
use Inertia\Inertia;

class DiscoveryRequest extends FormRequest
{
    public function authorize(): bool
    {
        return true;
    }

    /** @return array<string, mixed> */
    public function rules(): array
    {
        $priceComparison = $this->filled('min_price') || $this->filled('max_price') || in_array($this->input('sort'), ['price_asc', 'price_desc'], true);

        return [
            'purpose' => ['nullable', Rule::requiredIf($priceComparison), Rule::in(['rent', 'sale'])],
            'category' => ['nullable', Rule::in(['house', 'land'])],
            'city' => ['nullable', 'string', 'max:100'], 'area' => ['nullable', 'string', 'max:100'],
            'currency' => [Rule::requiredIf($priceComparison), 'nullable', 'string', Rule::in(config('marketplace.currencies', []))],
            'rental_period' => [Rule::requiredIf($priceComparison && $this->input('purpose') === 'rent'), 'prohibited_if:purpose,sale', 'nullable', Rule::in(config('marketplace.rental_periods', []))],
            'min_price' => ['nullable', 'string', 'regex:/^(0|[1-9][0-9]{0,12})(\.[0-9]{1,4})?$/D'],
            'max_price' => ['nullable', 'string', 'regex:/^(0|[1-9][0-9]{0,12})(\.[0-9]{1,4})?$/D'],
            'bedrooms' => ['nullable', 'integer', 'min:1', 'max:65535'],
            'bathrooms' => ['nullable', 'integer', 'min:1', 'max:65535'],
            'sort' => ['nullable', Rule::in(['newest', 'price_asc', 'price_desc'])],
            'cursor' => ['nullable', 'string', 'max:1024'],
        ];
    }

    /** @return array<\Closure> */
    public function after(): array
    {
        return [function (\Illuminate\Validation\Validator $validator): void {
            if (($this->filled('bedrooms') || $this->filled('bathrooms')) && $this->input('category') !== 'house') {
                $validator->errors()->add('category', 'Choose houses when filtering bedrooms or bathrooms.');
            }
            if (! $validator->errors()->any() && $this->filled('min_price') && $this->filled('max_price') && ListingPrice::units($this->string('min_price')->toString()) > ListingPrice::units($this->string('max_price')->toString())) {
                $validator->errors()->add('max_price', 'The maximum price must be at least the minimum price.');
            }
            if (! $validator->errors()->any() && $this->filled('cursor')) {
                try {
                    $encoded = $this->string('cursor')->toString();
                    $parameters = json_decode(base64_decode(strtr($encoded, '-_', '+/')), true);
                    $cursor = is_array($parameters) && is_bool($parameters['_pointsToNextItems'] ?? null)
                        ? Cursor::fromEncoded($encoded)
                        : null;
                } catch (\TypeError) {
                    $cursor = null;
                }
                $sortColumn = in_array($this->input('sort'), ['price_asc', 'price_desc'], true) ? 'sort_price_units' : 'published_at';
                $values = $cursor?->toArray() ?? [];
                $value = $values[$sortColumn] ?? null;
                $validSortValue = $sortColumn === 'sort_price_units'
                    ? ((is_int($value) || is_string($value)) && preg_match('/^[0-9]{1,17}$/D', (string) $value))
                    : (is_string($value) && preg_match('/^[0-9]{4}-[0-9]{2}-[0-9]{2} [0-9]{2}:[0-9]{2}:[0-9]{2}$/D', $value));
                if (! isset($values[$sortColumn], $values['public_id']) || ! is_string($values['public_id']) || ! Str::isUuid($values['public_id']) || ! $validSortValue) {
                    $validator->errors()->add('cursor', 'Invalid pagination cursor.');
                }
            }
        }];
    }

    protected function failedValidation(Validator $validator): never
    {
        if ($this->expectsJson() && ! $this->header('X-Inertia')) {
            throw new HttpResponseException(response()->json(['message' => 'Invalid search filters.', 'errors' => $validator->errors()], 422));
        }
        Inertia::resolveUrlUsing(fn () => route('marketplace.index', absolute: false));
        throw new HttpResponseException(Inertia::render('marketplace/InvalidFilters', ['filterErrors' => $validator->errors()->all()])->toResponse($this)->setStatusCode(422));
    }
}
