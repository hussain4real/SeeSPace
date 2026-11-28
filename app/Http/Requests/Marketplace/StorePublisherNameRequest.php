<?php

namespace App\Http\Requests\Marketplace;

use Illuminate\Foundation\Http\FormRequest;

class StorePublisherNameRequest extends FormRequest
{
    public function authorize(): bool
    {
        return $this->user() !== null;
    }

    /** @return array<string, array<string>> */
    public function rules(): array
    {
        return ['name' => ['required', 'string', 'max:160', 'regex:/^(?=.*[^\s\p{Z}])[^\p{C}]+$/u']];
    }
}
