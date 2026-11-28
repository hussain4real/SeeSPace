<?php

use App\Actions\Teams\CreateTeam;
use App\Enums\TeamRole;
use App\Models\Team;
use App\Models\TeamInvitation;
use App\Models\User;
use Illuminate\Support\Facades\Mail;
use Illuminate\Support\Facades\Notification;
use Illuminate\Support\Facades\Queue;

test('profile page is displayed', function () {
    $user = User::factory()->create();

    $response = $this
        ->actingAs($user)
        ->get(route('profile.edit'));

    $response->assertOk();
});

test('profile information can be updated', function () {
    $user = User::factory()->create();

    $response = $this
        ->actingAs($user)
        ->patch(route('profile.update'), [
            'name' => 'Test User',
            'email' => 'test@example.com',
        ]);

    $response
        ->assertSessionHasNoErrors()
        ->assertRedirect(route('profile.edit'));

    $user->refresh();

    expect($user->name)->toBe('Test User');
    expect($user->email)->toBe('test@example.com');
    expect($user->email_verified_at)->toBeNull();
});

test('email is stored in lowercase so the user can still log in', function () {
    $user = User::factory()->create();

    $this
        ->actingAs($user)
        ->patch(route('profile.update'), [
            'name' => 'Test User',
            'email' => 'Test@Example.com',
        ])
        ->assertSessionHasNoErrors();

    expect($user->refresh()->email)->toBe('test@example.com');

    $this->post(route('logout'));

    $this->post(route('login.store'), [
        'email' => 'Test@Example.com',
        'password' => 'password',
    ]);

    $this->assertAuthenticatedAs($user);
});

test('email must be unique regardless of case', function () {
    User::factory()->create(['email' => 'taken@example.com']);

    $user = User::factory()->create();

    $response = $this
        ->actingAs($user)
        ->from(route('profile.edit'))
        ->patch(route('profile.update'), [
            'name' => 'Test User',
            'email' => 'Taken@Example.com',
        ]);

    $response
        ->assertSessionHasErrors('email')
        ->assertRedirect(route('profile.edit'));
});

test('email verification status is unchanged when the email address is unchanged', function () {
    $user = User::factory()->create();

    $response = $this
        ->actingAs($user)
        ->patch(route('profile.update'), [
            'name' => 'Test User',
            'email' => $user->email,
        ]);

    $response
        ->assertSessionHasNoErrors()
        ->assertRedirect(route('profile.edit'));

    expect($user->refresh()->email_verified_at)->not->toBeNull();
});

test('user can delete their account', function () {
    $user = User::factory()->create();

    $response = $this
        ->actingAs($user)
        ->delete(route('profile.destroy'), [
            'password' => 'password',
        ]);

    $response
        ->assertSessionHasNoErrors()
        ->assertRedirect(route('home'));

    $this->assertGuest();
    expect($user->fresh())->toBeNull();
});

test('correct password must be provided to delete account', function () {
    $user = User::factory()->create();

    $response = $this
        ->actingAs($user)
        ->from(route('profile.edit'))
        ->delete(route('profile.destroy'), [
            'password' => 'wrong-password',
        ]);

    $response
        ->assertSessionHasErrors('password')
        ->assertRedirect(route('profile.edit'));

    expect($user->fresh())->not->toBeNull();
});

test('sole shared team ownership rejects account deletion without state or session side effects', function () {
    $user = User::factory()->create();
    $team = Team::factory()->create(['name' => 'Shared team']);
    $team->members()->attach($user, ['role' => TeamRole::Owner]);
    $user->switchTeam($team);
    $before = $user->fresh()->getAttributes();
    $memberships = $user->teamMemberships()->get()->toArray();
    Mail::fake();
    Notification::fake();
    Queue::fake();

    $this->actingAs($user)->withSession(['deletion-marker' => 'preserved'])->from(route('profile.edit'))->delete(route('profile.destroy'), ['password' => 'password'])
        ->assertRedirect(route('profile.edit'))->assertSessionHasErrors(['account' => 'You are the only owner of "Shared team". Transfer ownership or explicitly close this team in Team settings before deleting your account. Ownership transfer is not yet available here.'])->assertSessionHas('deletion-marker', 'preserved');

    $this->assertAuthenticatedAs($user);
    expect($user->fresh()->getAttributes())->toBe($before);
    expect($user->teamMemberships()->get()->toArray())->toBe($memberships);
    $this->assertNotSoftDeleted($team);
    Mail::assertNothingSent();
    Notification::assertNothingSent();
    Queue::assertNothingPushed();
});

test('nonowners and owners with another owner can delete their account', function (TeamRole $role) {
    $user = User::factory()->create();
    $other = User::factory()->create();
    $team = Team::factory()->create();
    $team->members()->attach($user, ['role' => $role]);
    $team->members()->attach($other, ['role' => TeamRole::Owner]);

    $this->actingAs($user)->delete(route('profile.destroy'), ['password' => 'password'])->assertSessionHasNoErrors()->assertRedirect(route('home'));

    $this->assertGuest();
    $this->assertModelMissing($user);
    $this->assertDatabaseHas('team_members', ['team_id' => $team->id, 'user_id' => $other->id, 'role' => 'owner']);
    $this->assertNotSoftDeleted($team);
})->with(TeamRole::cases());

test('a blocking team among multiple teams rolls back all account deletion', function () {
    $user = User::factory()->create();
    $other = User::factory()->create();
    $safe = Team::factory()->create();
    $unsafe = Team::factory()->create();
    $safe->members()->attach($user, ['role' => 'owner']);
    $safe->members()->attach($other, ['role' => 'owner']);
    $unsafe->members()->attach($user, ['role' => 'owner']);

    $this->actingAs($user)->delete(route('profile.destroy'), ['password' => 'password'])->assertSessionHasErrors('account');

    $this->assertAuthenticatedAs($user);
    $this->assertDatabaseCount('team_members', 5);
    $this->assertModelExists($user);
});

test('personal teams with other members are not exempt from the last owner guard', function () {
    $user = User::factory()->create();
    $member = User::factory()->create();
    $team = $user->personalTeam();
    $team->members()->attach($member, ['role' => 'member']);

    $this->actingAs($user)->delete(route('profile.destroy'), ['password' => 'password'])->assertSessionHasErrors('account');

    $this->assertAuthenticatedAs($user);
    $this->assertDatabaseHas('team_members', ['team_id' => $team->id, 'user_id' => $user->id, 'role' => 'owner']);
    $this->assertNotSoftDeleted($team);
});

test('personal teams with another owner permit account deletion without deleting the team', function () {
    $user = User::factory()->create();
    $other = User::factory()->create();
    $team = $user->personalTeam();
    $team->members()->attach($other, ['role' => 'owner']);

    $this->actingAs($user)->delete(route('profile.destroy'), ['password' => 'password'])->assertSessionHasNoErrors();

    $this->assertModelMissing($user);
    $this->assertNotSoftDeleted($team);
    $this->assertDatabaseHas('team_members', ['team_id' => $team->id, 'user_id' => $other->id, 'role' => 'owner']);
});

test('one owner deleting prevents the remaining owner from deleting or demoting themselves', function () {
    $first = User::factory()->create();
    $last = User::factory()->create();
    $team = Team::factory()->create();
    $team->members()->attach($first, ['role' => 'owner']);
    $team->members()->attach($last, ['role' => 'owner']);
    $this->actingAs($first)->delete(route('profile.destroy'), ['password' => 'password'])->assertSessionHasNoErrors();

    $this->actingAs($last)->delete(route('profile.destroy'), ['password' => 'password'])->assertSessionHasErrors('account');
    $this->patch(route('teams.members.update', [$team, $last]), ['role' => 'member'])->assertForbidden();

    $this->assertAuthenticatedAs($last);
    $this->assertDatabaseHas('team_members', ['team_id' => $team->id, 'user_id' => $last->id, 'role' => 'owner']);
});

test('established replacement ownership permits deletion but an invitation alone does not', function () {
    $user = User::factory()->create();
    $other = User::factory()->create();
    $team = Team::factory()->create();
    $team->members()->attach($user, ['role' => 'owner']);
    TeamInvitation::factory()->create(['team_id' => $team->id, 'invited_by' => $user->id, 'email' => $other->email, 'role' => 'owner']);
    $this->actingAs($user)->delete(route('profile.destroy'), ['password' => 'password'])->assertSessionHasErrors('account');
    $team->members()->attach($other, ['role' => 'owner']);

    $this->delete(route('profile.destroy'), ['password' => 'password'])->assertSessionHasNoErrors();

    $this->assertModelMissing($user);
    $this->assertDatabaseHas('team_members', ['team_id' => $team->id, 'user_id' => $other->id, 'role' => 'owner']);
});

test('explicit prior team closure permits deletion without automatically closing any team', function () {
    $user = User::factory()->create();
    $personal = $user->personalTeam();
    $team = Team::factory()->create();
    $team->members()->attach($user, ['role' => 'owner']);
    $this->actingAs($user)->delete(route('teams.destroy', $team), ['name' => $team->name])->assertSessionHasNoErrors();

    $this->delete(route('profile.destroy'), ['password' => 'password'])->assertSessionHasNoErrors();

    $this->assertModelMissing($user);
    $this->assertSoftDeleted($team);
    $this->assertNotSoftDeleted($personal);
});

test('guest account deletion is rejected', function () {
    $user = User::factory()->create();

    $this->delete(route('profile.destroy'), ['password' => 'password', 'user_id' => $user->id])->assertRedirect(route('login'));

    $this->assertModelExists($user);
});

test('unverified account deletion is rejected', function () {
    $user = User::factory()->unverified()->create();

    $this->actingAs($user)->delete(route('profile.destroy'), ['password' => 'password'])->assertRedirect(route('verification.notice'));

    $this->assertModelExists($user);
    $this->assertAuthenticatedAs($user);
});

test('account deletion cannot target another user through input', function () {
    $user = User::factory()->create();
    $other = User::factory()->create();

    $this->actingAs($user)->delete(route('profile.destroy'), ['password' => 'password', 'user_id' => $other->id])->assertSessionHasNoErrors();

    $this->assertModelMissing($user);
    $this->assertModelExists($other);
});

test('account deletion rereads ownership instead of cached team relations', function () {
    $user = User::factory()->create();
    $other = User::factory()->create();
    $team = Team::factory()->create();
    $team->members()->attach($user, ['role' => 'owner']);
    $team->members()->attach($other, ['role' => 'owner']);
    $user->load('ownedTeams', 'teamMemberships', 'teams');
    $team->memberships()->where('user_id', $other->id)->update(['role' => 'member']);

    $this->actingAs($user)->delete(route('profile.destroy'), ['password' => 'password'])->assertSessionHasErrors('account');

    $this->assertModelExists($user);
    $this->assertDatabaseHas('team_members', ['team_id' => $team->id, 'user_id' => $user->id, 'role' => 'owner']);
});

test('new ownership after loading the user is included in the deletion check', function () {
    $user = User::factory()->create();
    $user->load('ownedTeams', 'teamMemberships', 'teams');
    $team = app(CreateTeam::class)->handle($user, 'New team');

    $this->actingAs($user)->delete(route('profile.destroy'), ['password' => 'password'])->assertSessionHasErrors('account');

    $this->assertModelExists($user);
    $this->assertDatabaseHas('team_members', ['team_id' => $team->id, 'user_id' => $user->id, 'role' => 'owner']);
});

test('failed account deletion does not log out or partially remove memberships', function () {
    $user = User::factory()->create();
    $memberships = $user->teamMemberships()->get()->toArray();
    User::deleting(function (): never {
        throw new RuntimeException('Simulated database deletion failure.');
    });

    $this->actingAs($user)->withSession(['deletion-marker' => 'preserved'])->delete(route('profile.destroy'), ['password' => 'password'])->assertInternalServerError();

    $this->assertAuthenticatedAs($user);
    $this->assertModelExists($user);
    expect($user->teamMemberships()->get()->toArray())->toBe($memberships);
    expect(session('deletion-marker'))->toBe('preserved');
});
