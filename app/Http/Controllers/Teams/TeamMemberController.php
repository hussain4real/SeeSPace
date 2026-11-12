<?php

namespace App\Http\Controllers\Teams;

use App\Enums\TeamRole;
use App\Http\Controllers\Controller;
use App\Http\Requests\Teams\UpdateTeamMemberRequest;
use App\Models\Team;
use App\Models\User;
use Illuminate\Http\RedirectResponse;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\Gate;
use Inertia\Inertia;

class TeamMemberController extends Controller
{
    /**
     * Update the specified team member's role.
     */
    public function update(UpdateTeamMemberRequest $request, Team $team, User $user): RedirectResponse
    {
        $newRole = TeamRole::from($request->validated('role'));

        DB::transaction(function () use ($team, $user, $newRole): void {
            $user = User::whereKey($user->id)->lockForUpdate()->firstOrFail();
            $team = Team::whereKey($team->id)->lockForUpdate()->firstOrFail();
            $team->memberships()->orderBy('id')->lockForUpdate()->get();

            Gate::authorize('updateMember', $team);

            $membership = $team->memberships()
                ->where('user_id', $user->id)
                ->firstOrFail();

            abort_if(
                $membership->role === TeamRole::Owner
                    && ! $team->memberships()
                        ->where('role', TeamRole::Owner)
                        ->where('user_id', '!=', $user->id)
                        ->exists(),
                403,
                __('The last team owner cannot be demoted.'),
            );

            $membership->update(['role' => $newRole]);
        });

        Inertia::flash('toast', ['type' => 'success', 'message' => __('Member role updated.')]);

        return to_route('teams.edit', ['team' => $team->slug]);
    }

    /**
     * Remove the specified team member.
     */
    public function destroy(Team $team, User $user): RedirectResponse
    {
        DB::transaction(function () use ($team, $user): void {
            $user = User::whereKey($user->id)->lockForUpdate()->firstOrFail();
            $team = Team::whereKey($team->id)->lockForUpdate()->firstOrFail();
            $team->memberships()->orderBy('id')->lockForUpdate()->get();

            Gate::authorize('removeMember', $team);

            abort_if($user->ownsTeam($team), 403, __('The team owner cannot be removed.'));

            $team->memberships()
                ->where('user_id', $user->id)
                ->delete();

            if ($user->isCurrentTeam($team)) {
                $user->switchTeam($user->personalTeam());
            }
        });

        Inertia::flash('toast', ['type' => 'success', 'message' => __('Member removed.')]);

        return to_route('teams.edit', ['team' => $team->slug]);
    }
}
