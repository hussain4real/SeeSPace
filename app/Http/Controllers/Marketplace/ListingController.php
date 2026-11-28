<?php

namespace App\Http\Controllers\Marketplace;

use App\Http\Controllers\Controller;
use App\Http\Requests\Marketplace\ListingRevisionRequest;
use App\Models\Listing;
use App\Models\ListingRevision;
use App\Models\PropertyAsset;
use App\Models\User;
use Illuminate\Http\JsonResponse;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\Gate;

class ListingController extends Controller
{
    public function show(Listing $listing): JsonResponse
    {
        Gate::authorize('view', $listing);

        return response()->json([
            'id' => $listing->id,
            'public_id' => $listing->public_id,
            'pending_revision_id' => $listing->revisions()->whereNull('approved_at')->latest('id')->value('id'),
        ]);
    }

    public function store(ListingRevisionRequest $request, PropertyAsset $asset): JsonResponse
    {
        $listing = DB::transaction(function () use ($request, $asset): Listing {
            User::lockForWrite($request->user()->id);
            $asset = PropertyAsset::query()->whereKey($asset->id)->lockForUpdate()->firstOrFail();
            Gate::authorize('update', $asset);
            $attributes = $request->revisionAttributes($asset);
            $listing = new Listing;
            $listing->forceFill(['property_asset_id' => $asset->id])->save();
            $revision = $listing->revisions()->make();
            $revision->forceFill($attributes)->save();

            return $listing;
        });

        return response()->json(['id' => $listing->id, 'public_id' => $listing->public_id], 201);
    }

    public function update(ListingRevisionRequest $request, Listing $listing): JsonResponse
    {
        $revision = DB::transaction(function () use ($request, $listing): ListingRevision {
            User::lockForWrite($request->user()->id);
            $asset = PropertyAsset::query()->whereKey($listing->property_asset_id)->lockForUpdate()->firstOrFail();
            $listing = Listing::query()->whereKey($listing->id)->lockForUpdate()->firstOrFail();
            Gate::authorize('update', $listing);
            $revision = $listing->revisions()->make();
            $revision->forceFill($request->revisionAttributes($asset))->save();

            return $revision;
        });

        return response()->json(['revision_id' => $revision->id], 201);
    }

    public function destroy(Listing $listing): JsonResponse
    {
        DB::transaction(function () use ($listing): void {
            PropertyAsset::query()->whereKey($listing->property_asset_id)->lockForUpdate()->firstOrFail();
            $listing = Listing::query()->whereKey($listing->id)->lockForUpdate()->firstOrFail();
            Gate::authorize('withdraw', $listing);
            $listing->forceFill(['withdrawn_at' => now()])->save();
        });

        return response()->json(null, 204);
    }
}
