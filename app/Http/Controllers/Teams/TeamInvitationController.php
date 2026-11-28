<?php

namespace App\Http\Controllers\Teams;

use App\Enums\TeamRole;
use App\Http\Controllers\Controller;
use App\Http\Requests\Teams\CreateTeamInvitationRequest;
use App\Http\Requests\Teams\RespondToTeamInvitationRequest;
use App\Models\Team;
use App\Models\TeamInvitation;
use App\Models\User;
use App\Notifications\Teams\TeamInvitation as TeamInvitationNotification;
use App\Rules\ValidTeamInvitation;
use Illuminate\Http\RedirectResponse;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\Gate;
use Illuminate\Support\Facades\Notification;
use Illuminate\Support\Facades\Validator;
use Illuminate\Validation\ValidationException;
use Inertia\Inertia;

class TeamInvitationController extends Controller
{
    /**
     * Store a newly created invitation.
     */
    public function store(CreateTeamInvitationRequest $request, Team $team): RedirectResponse
    {
        $invitation = DB::transaction(function () use ($request, $team): TeamInvitation {
            $user = User::whereKey($request->user()->id)->lockForUpdate()->firstOrFail();
            $team = Team::whereKey($team->id)->lockForUpdate()->firstOrFail();
            $this->ensureTeamHasOwner($team, 'email');
            Gate::forUser($user)->authorize('inviteMember', $team);

            return $team->invitations()->create([
                'email' => $request->validated('email'),
                'role' => TeamRole::from($request->validated('role')),
                'invited_by' => $user->id,
                'expires_at' => now()->addDays(3),
            ]);
        });

        Notification::route('mail', $invitation->email)
            ->notify(new TeamInvitationNotification($invitation));

        Inertia::flash('toast', ['type' => 'success', 'message' => __('Invitation sent.')]);

        return to_route('teams.edit', ['team' => $team->slug]);
    }

    /**
     * Cancel the specified invitation.
     */
    public function destroy(Team $team, TeamInvitation $invitation): RedirectResponse
    {
        abort_unless($invitation->team_id === $team->id, 404);

        Gate::authorize('cancelInvitation', $team);

        $invitation->delete();

        Inertia::flash('toast', ['type' => 'success', 'message' => __('Invitation cancelled.')]);

        return to_route('teams.edit', ['team' => $team->slug]);
    }

    /**
     * Accept the invitation.
     */
    public function accept(RespondToTeamInvitationRequest $request, TeamInvitation $invitation): RedirectResponse
    {
        $user = $request->user();

        DB::transaction(function () use ($user, $invitation) {
            $user = User::whereKey($user->id)->lockForUpdate()->firstOrFail();
            $team = Team::whereKey($invitation->team_id)->lockForUpdate()->firstOrFail();
            $invitation = TeamInvitation::whereKey($invitation->id)->lockForUpdate()->firstOrFail();
            Validator::make(['invitation' => $invitation], ['invitation' => [new ValidTeamInvitation($user)]])->validate();
            $this->ensureTeamHasOwner($team, 'invitation');
            $inviter = $invitation->inviter()->first();
            if (! $inviter || ! Gate::forUser($inviter)->allows('inviteMember', $team)) {
                throw ValidationException::withMessages(['invitation' => __('This invitation is no longer authorized. Ask a current team owner to send a new invitation.')]);
            }

            $team->memberships()->firstOrCreate(
                ['user_id' => $user->id],
                ['role' => $invitation->role],
            );

            $invitation->update(['accepted_at' => now()]);

            $user->switchTeam($team);
        });

        Inertia::flash('toast', ['type' => 'success', 'message' => __('Invitation accepted.')]);

        return to_route('dashboard');
    }

    /**
     * The caller holds the team lock shared by deletion and membership writers.
     */
    private function ensureTeamHasOwner(Team $team, string $errorField): void
    {
        if ($team->memberships()->where('role', TeamRole::Owner)->orderBy('id')->lockForUpdate()->first() === null) {
            throw ValidationException::withMessages([$errorField => __('This team has no owner and cannot accept new invitations or members.')]);
        }
    }

    /**
     * Decline the invitation.
     */
    public function decline(RespondToTeamInvitationRequest $request, TeamInvitation $invitation): RedirectResponse
    {
        $invitation->delete();

        Inertia::flash('toast', ['type' => 'success', 'message' => __('Invitation declined.')]);

        return to_route('dashboard');
    }
}
