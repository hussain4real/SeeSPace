<?php

use App\Actions\Teams\DeleteAccount;
use App\Enums\TeamRole;
use App\Http\Requests\Teams\CreateTeamInvitationRequest;
use App\Http\Requests\Teams\RespondToTeamInvitationRequest;
use App\Models\Team;
use App\Models\TeamInvitation;
use App\Models\User;
use App\Notifications\Teams\TeamInvitation as TeamInvitationNotification;
use Illuminate\Support\Facades\Notification;

test('team invitations can be created', function () {
    Notification::fake();

    $owner = User::factory()->create();
    $team = Team::factory()->create();

    $team->members()->attach($owner, ['role' => TeamRole::Owner->value]);

    $response = $this
        ->actingAs($owner)
        ->post(route('teams.invitations.store', $team), [
            'email' => 'invited@example.com',
            'role' => TeamRole::Member->value,
        ]);

    $response->assertRedirect(route('teams.edit', $team));

    $this->assertDatabaseHas('team_invitations', [
        'team_id' => $team->id,
        'email' => 'invited@example.com',
        'role' => TeamRole::Member->value,
    ]);
});

test('invitation email for existing users uses login route', function () {
    $owner = User::factory()->create();
    $invitedUser = User::factory()->create(['email' => 'invited@example.com']);
    $team = Team::factory()->create();

    $team->members()->attach($owner, ['role' => TeamRole::Owner->value]);

    $invitation = TeamInvitation::factory()->create([
        'team_id' => $team->id,
        'email' => $invitedUser->email,
        'invited_by' => $owner->id,
    ]);

    $mail = (new TeamInvitationNotification($invitation))->toMail($invitedUser);

    expect($mail->actionUrl)->toBe(route('login', ['invitation' => $invitation->code]));
    $this->assertStringContainsString('dashboard', implode(' ', $mail->introLines));
});

test('invitation email for unknown users uses login route', function () {
    $owner = User::factory()->create();
    $team = Team::factory()->create();

    $team->members()->attach($owner, ['role' => TeamRole::Owner->value]);

    $invitation = TeamInvitation::factory()->create([
        'team_id' => $team->id,
        'email' => 'unknown@example.com',
        'invited_by' => $owner->id,
    ]);

    $mail = (new TeamInvitationNotification($invitation))->toMail((object) []);

    expect($mail->actionUrl)->toBe(route('login', ['invitation' => $invitation->code]));
    $this->assertStringContainsString('log in', strtolower(implode(' ', $mail->introLines)));
});

test('team invitations can be created by admins', function () {
    Notification::fake();

    $owner = User::factory()->create();
    $admin = User::factory()->create();
    $team = Team::factory()->create();

    $team->members()->attach($owner, ['role' => TeamRole::Owner->value]);
    $team->members()->attach($admin, ['role' => TeamRole::Admin->value]);

    $response = $this
        ->actingAs($admin)
        ->post(route('teams.invitations.store', $team), [
            'email' => 'invited@example.com',
            'role' => TeamRole::Member->value,
        ]);

    $response->assertRedirect(route('teams.edit', $team));
});

test('existing team members cannot be invited', function () {
    Notification::fake();

    $owner = User::factory()->create();
    $member = User::factory()->create(['email' => 'member@example.com']);
    $team = Team::factory()->create();

    $team->members()->attach($owner, ['role' => TeamRole::Owner->value]);
    $team->members()->attach($member, ['role' => TeamRole::Member->value]);

    $response = $this
        ->actingAs($owner)
        ->post(route('teams.invitations.store', $team), [
            'email' => 'member@example.com',
            'role' => TeamRole::Member->value,
        ]);

    $response->assertSessionHasErrors('email');
});

test('duplicate invitations cannot be created', function () {
    Notification::fake();

    $owner = User::factory()->create();
    $team = Team::factory()->create();
    $team->members()->attach($owner, ['role' => TeamRole::Owner->value]);

    TeamInvitation::factory()->create([
        'team_id' => $team->id,
        'email' => 'invited@example.com',
        'invited_by' => $owner->id,
    ]);

    $response = $this
        ->actingAs($owner)
        ->post(route('teams.invitations.store', $team), [
            'email' => 'invited@example.com',
            'role' => TeamRole::Member->value,
        ]);

    $response->assertSessionHasErrors('email');
});

test('team invitations cannot be created by members', function () {
    $owner = User::factory()->create();
    $member = User::factory()->create();
    $team = Team::factory()->create();

    $team->members()->attach($owner, ['role' => TeamRole::Owner->value]);
    $team->members()->attach($member, ['role' => TeamRole::Member->value]);

    $response = $this
        ->actingAs($member)
        ->post(route('teams.invitations.store', $team), [
            'email' => 'invited@example.com',
            'role' => TeamRole::Member->value,
        ]);

    $response->assertForbidden();
});

test('team invitations can be cancelled by owners', function () {
    $owner = User::factory()->create();
    $team = Team::factory()->create();

    $team->members()->attach($owner, ['role' => TeamRole::Owner->value]);

    $invitation = TeamInvitation::factory()->create([
        'team_id' => $team->id,
        'invited_by' => $owner->id,
    ]);

    $response = $this
        ->actingAs($owner)
        ->delete(route('teams.invitations.destroy', [$team, $invitation]));

    $response->assertRedirect(route('teams.edit', $team));

    $this->assertDatabaseMissing('team_invitations', [
        'id' => $invitation->id,
    ]);
});

test('team invitations can be accepted', function () {
    $owner = User::factory()->create();
    $invitedUser = User::factory()->create(['email' => 'invited@example.com']);
    $team = Team::factory()->create();

    $team->members()->attach($owner, ['role' => TeamRole::Owner->value]);

    $invitation = TeamInvitation::factory()->create([
        'team_id' => $team->id,
        'email' => 'invited@example.com',
        'role' => TeamRole::Member,
        'invited_by' => $owner->id,
    ]);

    $response = $this
        ->actingAs($invitedUser)
        ->post(route('invitations.accept', $invitation));

    $response->assertRedirect(route('dashboard'));
    $response->assertInertiaFlash('toast', ['type' => 'success', 'message' => 'Invitation accepted.']);

    expect($invitedUser->fresh()->belongsToTeam($team))->toBeTrue();
    expect($invitation->fresh()->accepted_at)->not->toBeNull();
});

test('team invitations can be declined by the invited user', function () {
    $owner = User::factory()->create();
    $invitedUser = User::factory()->create(['email' => 'invited@example.com']);
    $team = Team::factory()->create();

    $team->members()->attach($owner, ['role' => TeamRole::Owner->value]);

    $invitation = TeamInvitation::factory()->create([
        'team_id' => $team->id,
        'email' => 'invited@example.com',
        'invited_by' => $owner->id,
    ]);

    $response = $this
        ->actingAs($invitedUser)
        ->delete(route('invitations.decline', $invitation));

    $response->assertRedirect(route('dashboard'));

    $this->assertDatabaseMissing('team_invitations', [
        'id' => $invitation->id,
    ]);
});

test('team invitations cannot be declined by uninvited user', function () {
    $owner = User::factory()->create();
    $uninvitedUser = User::factory()->create(['email' => 'uninvited@example.com']);
    $team = Team::factory()->create();

    $team->members()->attach($owner, ['role' => TeamRole::Owner->value]);

    $invitation = TeamInvitation::factory()->create([
        'team_id' => $team->id,
        'email' => 'invited@example.com',
        'invited_by' => $owner->id,
    ]);

    $response = $this
        ->actingAs($uninvitedUser)
        ->delete(route('invitations.decline', $invitation));

    $response->assertSessionHasErrors('invitation');

    $this->assertDatabaseHas('team_invitations', [
        'id' => $invitation->id,
    ]);
});

test('accepted team invitations cannot be declined', function () {
    $owner = User::factory()->create();
    $invitedUser = User::factory()->create(['email' => 'invited@example.com']);
    $team = Team::factory()->create();

    $team->members()->attach($owner, ['role' => TeamRole::Owner->value]);

    $invitation = TeamInvitation::factory()->accepted()->create([
        'team_id' => $team->id,
        'email' => 'invited@example.com',
        'invited_by' => $owner->id,
    ]);

    $response = $this
        ->actingAs($invitedUser)
        ->delete(route('invitations.decline', $invitation));

    $response->assertSessionHasErrors('invitation');

    $this->assertDatabaseHas('team_invitations', [
        'id' => $invitation->id,
    ]);
});

test('team invitations cannot be accepted by uninvited user', function () {
    $owner = User::factory()->create();
    $uninvitedUser = User::factory()->create(['email' => 'uninvited@example.com']);
    $team = Team::factory()->create();

    $team->members()->attach($owner, ['role' => TeamRole::Owner->value]);

    $invitation = TeamInvitation::factory()->create([
        'team_id' => $team->id,
        'email' => 'invited@example.com',
        'invited_by' => $owner->id,
    ]);

    $response = $this
        ->actingAs($uninvitedUser)
        ->post(route('invitations.accept', $invitation));

    $response->assertSessionHasErrors('invitation');

    expect($uninvitedUser->fresh()->belongsToTeam($team))->toBeFalse();
});

test('expired invitations cannot be accepted', function () {
    $owner = User::factory()->create();
    $invitedUser = User::factory()->create(['email' => 'invited@example.com']);
    $team = Team::factory()->create();

    $team->members()->attach($owner, ['role' => TeamRole::Owner->value]);

    $invitation = TeamInvitation::factory()->expired()->create([
        'team_id' => $team->id,
        'email' => 'invited@example.com',
        'invited_by' => $owner->id,
    ]);

    $response = $this
        ->actingAs($invitedUser)
        ->post(route('invitations.accept', $invitation));

    $response->assertSessionHasErrors('invitation');

    expect($invitedUser->fresh()->belongsToTeam($team))->toBeFalse();
});

test('invitation acceptance rechecks accepted state after request validation', function () {
    $owner = User::factory()->create();
    $user = User::factory()->create();
    $team = $owner->personalTeam();
    $invitation = TeamInvitation::factory()->create(['team_id' => $team->id, 'invited_by' => $owner->id, 'email' => $user->email, 'role' => 'member']);
    $this->app->afterResolving(RespondToTeamInvitationRequest::class, function () use ($invitation) {
        $invitation->update(['accepted_at' => now()]);
    });

    $this->actingAs($user)->post(route('invitations.accept', $invitation))->assertSessionHasErrors('invitation');

    $this->assertDatabaseMissing('team_members', ['team_id' => $team->id, 'user_id' => $user->id]);
});

test('R3 a departed admins invitation cannot repopulate a personal team after owner deletion', function () {
    Notification::fake();
    $owner = User::factory()->create();
    $admin = User::factory()->create();
    $invitee = User::factory()->create();
    $team = $owner->personalTeam();
    $team->members()->attach($admin, ['role' => TeamRole::Admin]);
    $this->actingAs($admin)->post(route('teams.invitations.store', $team), ['email' => $invitee->email, 'role' => 'member'])->assertSessionHasNoErrors();
    $invitation = $team->invitations()->sole();
    $this->actingAs($owner)->delete(route('teams.members.destroy', [$team, $admin]))->assertSessionHasNoErrors();
    $this->delete(route('profile.destroy'), ['password' => 'password'])->assertSessionHasNoErrors();
    $this->assertModelMissing($owner);
    $this->assertModelExists($invitation);
    $currentTeam = $invitee->current_team_id;
    Notification::fake();

    $this->actingAs($invitee)->postJson(route('invitations.accept', $invitation))->assertUnprocessable()->assertJsonValidationErrors('invitation');

    expect($team->memberships()->count())->toBe(0);
    expect($invitation->fresh()->accepted_at)->toBeNull();
    expect($invitee->fresh()->current_team_id)->toBe($currentTeam);
    $this->assertNotSoftDeleted($team);
    $this->assertAuthenticatedAs($invitee);
    Notification::assertNothingSent();
});

test('invitations from removed or demoted admins cannot be accepted while an owner survives', function (bool $remove) {
    Notification::fake();
    $owner = User::factory()->create();
    $admin = User::factory()->create();
    $invitee = User::factory()->create();
    $team = $owner->personalTeam();
    $team->members()->attach($admin, ['role' => 'admin']);
    $this->actingAs($admin)->post(route('teams.invitations.store', $team), ['email' => $invitee->email, 'role' => 'member'])->assertSessionHasNoErrors();
    $invitation = $team->invitations()->sole();
    $this->actingAs($owner);
    if ($remove) {
        $this->delete(route('teams.members.destroy', [$team, $admin]))->assertSessionHasNoErrors();
    } else {
        $this->patch(route('teams.members.update', [$team, $admin]), ['role' => 'member'])->assertSessionHasNoErrors();
    }
    $memberships = $team->memberships()->get()->toArray();
    $currentTeam = $invitee->current_team_id;
    Notification::fake();

    $this->actingAs($invitee)->postJson(route('invitations.accept', $invitation))->assertUnprocessable()->assertJsonPath('errors.invitation.0', 'This invitation is no longer authorized. Ask a current team owner to send a new invitation.');

    expect($team->memberships()->get()->toArray())->toBe($memberships);
    expect($invitation->fresh()->accepted_at)->toBeNull();
    expect($invitee->fresh()->current_team_id)->toBe($currentTeam);
    Notification::assertNothingSent();
})->with(['removed' => true, 'demoted' => false]);

test('a legitimate personal team acceptance before deletion makes last owner deletion unsafe', function () {
    Notification::fake();
    $owner = User::factory()->create();
    $invitee = User::factory()->create();
    $team = $owner->personalTeam();
    $this->actingAs($owner)->post(route('teams.invitations.store', $team), ['email' => $invitee->email, 'role' => 'member'])->assertSessionHasNoErrors();
    $invitation = $team->invitations()->sole();
    $this->actingAs($invitee)->post(route('invitations.accept', $invitation))->assertSessionHasNoErrors();

    $this->actingAs($owner)->delete(route('profile.destroy'), ['password' => 'password'])->assertSessionHasErrors('account');

    $this->assertModelExists($owner);
    expect($team->memberships()->count())->toBe(2);
    expect($team->memberships()->where('role', TeamRole::Owner)->count())->toBe(1);
    $this->assertNotSoftDeleted($team);
});

test('personal only deletion before acceptance keeps the existing own invitation cascade and rejects acceptance', function () {
    Notification::fake();
    $owner = User::factory()->create();
    $invitee = User::factory()->create();
    $team = $owner->personalTeam();
    $this->actingAs($owner)->post(route('teams.invitations.store', $team), ['email' => $invitee->email, 'role' => 'member'])->assertSessionHasNoErrors();
    $invitation = $team->invitations()->sole();
    $this->delete(route('profile.destroy'), ['password' => 'password'])->assertSessionHasNoErrors();

    $this->actingAs($invitee)->post(route('invitations.accept', $invitation))->assertNotFound();

    $this->assertModelMissing($owner);
    $this->assertModelMissing($invitation);
    expect($team->memberships()->count())->toBe(0);
    $this->assertNotSoftDeleted($team);
});

test('ownerless legacy teams cannot issue or accept invitations even with an admin', function (bool $personal) {
    Notification::fake();
    $admin = User::factory()->create();
    $invitee = User::factory()->create();
    $team = Team::factory()->create(['is_personal' => $personal]);
    $team->members()->attach($admin, ['role' => 'admin']);
    $invitation = TeamInvitation::factory()->create(['team_id' => $team->id, 'invited_by' => $admin->id, 'email' => $invitee->email, 'role' => 'member']);

    $this->actingAs($admin)->postJson(route('teams.invitations.store', $team), ['email' => 'new-invitation@example.test', 'role' => 'member'])->assertUnprocessable()->assertJsonValidationErrors('email');
    $this->actingAs($invitee)->postJson(route('invitations.accept', $invitation))->assertUnprocessable()->assertJsonPath('errors.invitation.0', 'This team has no owner and cannot accept new invitations or members.');

    expect($team->memberships()->count())->toBe(1);
    expect($team->invitations()->count())->toBe(1);
    expect($invitation->fresh()->accepted_at)->toBeNull();
    Notification::assertNothingSent();
})->with(['shared' => false, 'personal' => true]);

test('invitation acceptance rechecks issuer authority after request validation', function () {
    $owner = User::factory()->create();
    $admin = User::factory()->create();
    $invitee = User::factory()->create();
    $team = $owner->personalTeam();
    $team->members()->attach($admin, ['role' => 'admin']);
    $invitation = TeamInvitation::factory()->create(['team_id' => $team->id, 'invited_by' => $admin->id, 'email' => $invitee->email, 'role' => 'member']);
    $this->app->afterResolving(RespondToTeamInvitationRequest::class, function () use ($team, $admin) {
        $team->memberships()->where('user_id', $admin->id)->update(['role' => 'member']);
    });

    $this->actingAs($invitee)->postJson(route('invitations.accept', $invitation))->assertUnprocessable()->assertJsonValidationErrors('invitation');

    $this->assertDatabaseMissing('team_members', ['team_id' => $team->id, 'user_id' => $invitee->id]);
    expect($invitation->fresh()->accepted_at)->toBeNull();
});

test('a current admin can still issue an invitation that is accepted with a surviving owner', function () {
    Notification::fake();
    $owner = User::factory()->create();
    $admin = User::factory()->create();
    $invitee = User::factory()->create();
    $team = $owner->personalTeam();
    $team->members()->attach($admin, ['role' => 'admin']);
    $this->actingAs($admin)->post(route('teams.invitations.store', $team), ['email' => $invitee->email, 'role' => 'member'])->assertSessionHasNoErrors();
    $invitation = $team->invitations()->sole();

    $this->actingAs($invitee)->post(route('invitations.accept', $invitation))->assertRedirect(route('dashboard'))->assertSessionHasNoErrors();

    expect($invitee->fresh()->belongsToTeam($team))->toBeTrue();
    expect($team->memberships()->where('role', TeamRole::Owner)->count())->toBe(1);
    expect($invitation->fresh()->accepted_at)->not->toBeNull();
});

test('invitation creation rejects issuer authority lost after request validation without sending', function () {
    Notification::fake();
    $owner = User::factory()->create();
    $admin = User::factory()->create();
    $team = $owner->personalTeam();
    $team->members()->attach($admin, ['role' => 'admin']);
    $this->app->afterResolving(CreateTeamInvitationRequest::class, function () use ($team, $admin) {
        $team->memberships()->where('user_id', $admin->id)->update(['role' => 'member']);
    });

    $this->actingAs($admin)->post(route('teams.invitations.store', $team), ['email' => 'invited@example.test', 'role' => 'member'])->assertForbidden();

    expect($team->invitations()->count())->toBe(0);
    Notification::assertNothingSent();
});

test('invitation acceptance rechecks ownership after deletion following request validation', function () {
    $owner = User::factory()->create();
    $formerAdmin = User::factory()->create();
    $invitee = User::factory()->create();
    $team = $owner->personalTeam();
    $invitation = TeamInvitation::factory()->create(['team_id' => $team->id, 'invited_by' => $formerAdmin->id, 'email' => $invitee->email, 'role' => 'member']);
    $this->app->afterResolving(RespondToTeamInvitationRequest::class, function () use ($owner) {
        app(DeleteAccount::class)->handle($owner);
    });

    $this->actingAs($invitee)->postJson(route('invitations.accept', $invitation))->assertUnprocessable()->assertJsonPath('errors.invitation.0', 'This team has no owner and cannot accept new invitations or members.');

    $this->assertModelMissing($owner);
    expect($team->memberships()->count())->toBe(0);
    expect($invitation->fresh()->accepted_at)->toBeNull();
    $this->assertNotSoftDeleted($team);
});
