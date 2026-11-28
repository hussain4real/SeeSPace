<?php

namespace App\Http\Requests\Marketplace;

use Illuminate\Foundation\Http\FormRequest;
use Illuminate\Validation\Rule;
use Illuminate\Validation\Rules\In;

class ReviewPublisherNameRequest extends FormRequest
{
    public function authorize(): bool
    {
        return $this->user() !== null;
    }

    /** @return array<string, array<string|In>> */
    public function rules(): array
    {
        return ['decision' => ['required', Rule::in(['approve', 'reject'])]];
    }
}
