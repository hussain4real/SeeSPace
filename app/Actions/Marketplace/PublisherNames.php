<?php

namespace App\Actions\Marketplace;

use App\Models\Publisher;
use App\Models\User;
use Illuminate\Support\Facades\DB;

class PublisherNames
{
    public function request(User $actor, string $name): int
    {
        return DB::transaction(function () use ($actor, $name): int {
            User::lockForWrite($actor->id);
            $publisher = Publisher::approved()->where('user_id', $actor->id)->lockForUpdate()->firstOrFail();
            DB::table('publisher_name_requests')->where('publisher_id', $publisher->id)->where('status', 'pending')->update(['status' => 'superseded', 'decided_at' => now()]);
            $id = DB::table('publisher_name_requests')->insertGetId(['publisher_id' => $publisher->id, 'proposed_name' => $name, 'status' => 'pending', 'created_at' => now()]);
            $this->audit($publisher->id, $actor->id, 'name_requested', $id);

            return $id;
        });
    }

    public function review(User $actor, int $publisherId, int $requestId, string $decision): bool
    {
        abort_unless(in_array($decision, ['approve', 'reject'], true), 422);

        return DB::transaction(function () use ($actor, $publisherId, $requestId, $decision): bool {
            User::lockForWrite($actor->id);
            $publisher = Publisher::approved()->whereKey($publisherId)->lockForUpdate()->firstOrFail();
            abort_if($publisher->user_id === $actor->id, 404);
            // Fail closed: no provisioning endpoint, default grant, or team-role inheritance.
            $grant = DB::table('publisher_name_reviewers')->where('publisher_id', $publisherId)->where('user_id', $actor->id)->whereNull('revoked_at')->lockForUpdate()->first();
            abort_if($grant === null, 404);
            $request = DB::table('publisher_name_requests')->where('publisher_id', $publisherId)->where('id', $requestId)->lockForUpdate()->first();
            abort_if($request === null, 404);
            if ($request->status !== 'pending') {
                return false;
            }
            if ($decision === 'approve') {
                // Only this exact-request workflow bypasses the model's generic mutation guard.
                DB::table('publishers')->where('id', $publisherId)->update(['approved_display_name' => $request->proposed_name, 'display_name_approved_at' => now()]);
            }
            DB::table('publisher_name_requests')->where('id', $requestId)->update(['status' => $decision === 'approve' ? 'approved' : 'rejected', 'decided_at' => now()]);
            $this->audit($publisherId, $actor->id, $decision === 'approve' ? 'name_approved' : 'name_rejected', $requestId);

            return true;
        });
    }

    /** Called inside DeleteAccount's transaction, after its user lock and ownership checks. */
    public function close(User $actor): void
    {
        $publisher = Publisher::where('user_id', $actor->id)->lockForUpdate()->first();
        if (! $publisher) {
            return;
        }
        $assets = DB::table('property_assets')->where('publisher_id', $publisher->id)->orderBy('id')->lockForUpdate()->pluck('id');
        DB::table('listings')->whereIn('property_asset_id', $assets)->whereNull('withdrawn_at')->update(['withdrawn_at' => now()]);
        DB::table('publishers')->where('id', $publisher->id)->whereNull('revoked_at')->update(['revoked_at' => now()]);
        DB::table('publisher_name_requests')->where('publisher_id', $publisher->id)->where('status', 'pending')->update(['status' => 'cancelled', 'decided_at' => now()]);
        $this->audit($publisher->id, $actor->id, 'account_closed');
    }

    private function audit(int $publisherId, int $actorId, string $event, ?int $requestId = null): void
    {
        DB::table('publisher_audit_events')->insert(['publisher_id' => $publisherId, 'actor_id' => $actorId, 'event' => $event, 'name_request_id' => $requestId, 'created_at' => now()]);
    }
}
