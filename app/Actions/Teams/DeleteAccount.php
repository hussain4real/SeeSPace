<?php

namespace App\Actions\Teams;

use App\Actions\Marketplace\PublisherNames;
use App\Enums\TeamRole;
use App\Models\Team;
use App\Models\User;
use Illuminate\Support\Facades\DB;
use Illuminate\Validation\ValidationException;

class DeleteAccount
{
    public function __construct(private PublisherNames $publisherNames) {}

    /**
     * Membership writers lock the affected user before the team. Holding that
     * user lock stabilizes the user's team ID set, including new memberships.
     * Lock teams in ID order, then read current roles rather than cached relations.
     */
    public function handle(User $user): void
    {
        DB::transaction(function () use ($user): void {
            $user = User::lockForWrite($user->id);
            $teamIds = $user->teamMemberships()->orderBy('team_id')->pluck('team_id');
            $teams = Team::whereKey($teamIds)->orderBy('id')->lockForUpdate()->get();

            foreach ($teams as $team) {
                $memberships = $team->memberships()->orderBy('id')->lockForUpdate()->get();
                $membership = $memberships->firstWhere('user_id', $user->id);
                $otherMembers = $memberships->where('user_id', '!=', $user->id);
                if ($membership?->role !== TeamRole::Owner || $otherMembers->contains('role', TeamRole::Owner)) {
                    continue;
                }
                if ($team->is_personal && $otherMembers->isEmpty()) {
                    continue;
                }

                throw ValidationException::withMessages([
                    'account' => $team->is_personal
                        ? __('Your personal team ":name" has other members and you are its only owner. Resolve its ownership before deleting your account. Personal teams cannot be closed here.', ['name' => $team->name])
                        : __('You are the only owner of ":name". Transfer ownership or explicitly close this team in Team settings before deleting your account. Ownership transfer is not yet available here.', ['name' => $team->name]),
                ]);
            }

            $this->publisherNames->close($user);

            $user->delete();
        });
    }
}
