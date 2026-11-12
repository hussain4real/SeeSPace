<?php

namespace App\Http\Controllers\Marketplace;

use App\Http\Controllers\Controller;
use App\Models\AgentMandate;
use App\Models\PropertyAsset;
use Illuminate\Http\JsonResponse;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\Gate;

class AgentMandateController extends Controller
{
    public function destroy(PropertyAsset $asset, AgentMandate $mandate): JsonResponse
    {
        DB::transaction(function () use ($asset, $mandate): void {
            $asset = PropertyAsset::query()->whereKey($asset->id)->lockForUpdate()->firstOrFail();
            Gate::authorize('revokeMandate', $asset);
            $mandate = $asset->mandates()->whereKey($mandate->id)->firstOrFail();
            $mandate->forceFill(['revoked_at' => now()])->save();
        });

        return response()->json(null, 204);
    }
}
