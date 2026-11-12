<?php

namespace App\Http\Controllers\Marketplace;

use App\Http\Controllers\Controller;
use App\Models\PropertyAsset;
use App\Models\Publisher;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\Gate;
use Illuminate\Validation\Rule;

class PropertyAssetController extends Controller
{
    public function store(Request $request): JsonResponse
    {
        Gate::authorize('create', PropertyAsset::class);
        $data = $request->validate([
            'category' => ['required', Rule::in(['house', 'land'])],
            'private_address' => ['nullable', 'string', 'max:1000'],
            'publisher_id' => ['prohibited'],
        ]);
        $asset = DB::transaction(function () use ($request, $data): PropertyAsset {
            $publisher = Publisher::query()->approved()->where('user_id', $request->user()?->id)->lockForUpdate()->firstOrFail();
            $asset = new PropertyAsset;
            $asset->forceFill([...$data, 'publisher_id' => $publisher->id])->save();

            return $asset;
        });

        return response()->json(['id' => $asset->id], 201);
    }
}
