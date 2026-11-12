<?php

use App\Enums\TeamRole;
use App\Models\Team;
use App\Models\User;
use Illuminate\Support\Facades\DB;

test('team member roles can be updated by owners', function () {
    $owner = User::factory()->create();
    $member = User::factory()->create();
    $team = Team::factory()->create();

    $team->members()->attach($owner, ['role' => TeamRole::Owner->value]);
    $team->members()->attach($member, ['role' => TeamRole::Member->value]);

    $response = $this
        ->actingAs($owner)
        ->patch(route('teams.members.update', [$team, $member]), [
            'role' => TeamRole::Admin->value,
        ]);

    $response->assertRedirect(route('teams.edit', $team));

    expect($team->members()->where('user_id', $member->id)->first()->pivot->role->value)->toEqual(TeamRole::Admin->value);
});

test('team member roles cannot be updated by non owners', function () {
    $owner = User::factory()->create();
    $admin = User::factory()->create();
    $member = User::factory()->create();
    $team = Team::factory()->create();

    $team->members()->attach($owner, ['role' => TeamRole::Owner->value]);
    $team->members()->attach($admin, ['role' => TeamRole::Admin->value]);
    $team->members()->attach($member, ['role' => TeamRole::Member->value]);

    $response = $this
        ->actingAs($admin)
        ->patch(route('teams.members.update', [$team, $member]), [
            'role' => TeamRole::Admin->value,
        ]);

    $response->assertForbidden();
});

test('team members can be removed by owners', function () {
    $owner = User::factory()->create();
    $member = User::factory()->create();
    $team = Team::factory()->create();

    $team->members()->attach($owner, ['role' => TeamRole::Owner->value]);
    $team->members()->attach($member, ['role' => TeamRole::Member->value]);

    $response = $this
        ->actingAs($owner)
        ->delete(route('teams.members.destroy', [$team, $member]));

    $response->assertRedirect(route('teams.edit', $team));

    expect($member->fresh()->belongsToTeam($team))->toBeFalse();
});

test('team members cannot be removed by non owners', function () {
    $owner = User::factory()->create();
    $admin = User::factory()->create();
    $member = User::factory()->create();
    $team = Team::factory()->create();

    $team->members()->attach($owner, ['role' => TeamRole::Owner->value]);
    $team->members()->attach($admin, ['role' => TeamRole::Admin->value]);
    $team->members()->attach($member, ['role' => TeamRole::Member->value]);

    $response = $this
        ->actingAs($admin)
        ->delete(route('teams.members.destroy', [$team, $member]));

    $response->assertForbidden();
});

test('team owner cannot be removed', function () {
    $owner = User::factory()->create();
    $team = Team::factory()->create();

    $team->members()->attach($owner, ['role' => TeamRole::Owner->value]);

    $response = $this
        ->actingAs($owner)
        ->delete(route('teams.members.destroy', [$team, $owner]));

    $response->assertForbidden();

    expect($owner->fresh()->belongsToTeam($team))->toBeTrue();
});

test('team member role cannot be set to owner', function () {
    $owner = User::factory()->create();
    $member = User::factory()->create();
    $team = Team::factory()->create();

    $team->members()->attach($owner, ['role' => TeamRole::Owner->value]);
    $team->members()->attach($member, ['role' => TeamRole::Member->value]);

    $response = $this
        ->actingAs($owner)
        ->patch(route('teams.members.update', [$team, $member]), [
            'role' => TeamRole::Owner->value,
        ]);

    $response->assertSessionHasErrors('role');

    expect($team->members()->where('user_id', $member->id)->first()->pivot->role->value)->toEqual(TeamRole::Member->value);
});

test('removed member current team is set to personal team', function () {
    $owner = User::factory()->create();
    $member = User::factory()->create();
    $personalTeam = $member->personalTeam();
    $team = Team::factory()->create();

    $team->members()->attach($owner, ['role' => TeamRole::Owner->value]);
    $team->members()->attach($member, ['role' => TeamRole::Member->value]);

    $member->update(['current_team_id' => $team->id]);

    $this
        ->actingAs($owner)
        ->delete(route('teams.members.destroy', [$team, $member]));

    expect($member->fresh()->current_team_id)->toEqual($personalTeam->id);
});

test('the last owner cannot be demoted', function (bool $personal, string $role) {
    $owner = User::factory()->create();
    $team = $personal ? $owner->personalTeam() : Team::factory()->create();

    if (! $personal) {
        $team->members()->attach($owner, ['role' => TeamRole::Owner->value]);
    }

    $memberships = DB::table('team_members')->orderBy('id')->get()->toArray();
    $currentTeamId = $owner->current_team_id;

    $this->actingAs($owner)
        ->patch(route('teams.members.update', [$team, $owner]), ['role' => $role])
        ->assertForbidden();

    expect(DB::table('team_members')->orderBy('id')->get()->toArray())->toEqual($memberships);
    expect($owner->fresh()->current_team_id)->toBe($currentTeamId);
    expect($team->fresh()->owner()->id)->toBe($owner->id);
})->with(['normal team' => false, 'personal team' => true])->with(['admin', 'member']);

test('an owner can be demoted only while another owner remains', function (bool $personal, bool $self, string $role) {
    $owner = User::factory()->create();
    $otherOwner = User::factory()->create();
    $team = $personal ? $owner->personalTeam() : Team::factory()->create();

    if (! $personal) {
        $team->members()->attach($owner, ['role' => TeamRole::Owner->value]);
    }

    $team->members()->attach($otherOwner, ['role' => TeamRole::Owner->value]);
    $target = $self ? $owner : $otherOwner;
    $remainingOwner = $self ? $otherOwner : $owner;

    $this->actingAs($owner)
        ->patch(route('teams.members.update', [$team, $target]), ['role' => $role])
        ->assertRedirect(route('teams.edit', $team))
        ->assertSessionHasNoErrors();

    expect($target->fresh()->teamRole($team)->value)->toBe($role);
    expect($team->memberships()->where('role', TeamRole::Owner)->count())->toBe(1);

    $memberships = DB::table('team_members')->orderBy('id')->get()->toArray();

    $this->actingAs($remainingOwner)
        ->patch(route('teams.members.update', [$team, $remainingOwner]), ['role' => $role])
        ->assertForbidden();

    $this->actingAs($target)
        ->patch(route('teams.members.update', [$team, $remainingOwner]), ['role' => $role])
        ->assertForbidden();

    expect(DB::table('team_members')->orderBy('id')->get()->toArray())->toEqual($memberships);
})->with(['normal team' => false, 'personal team' => true])
    ->with(['another owner' => false, 'self' => true])
    ->with(['admin', 'member']);

test('unauthorized actors cannot demote an owner', function (bool $personal, string $actor) {
    $owner = User::factory()->create();
    $team = $personal ? $owner->personalTeam() : Team::factory()->create();

    if (! $personal) {
        $team->members()->attach($owner, ['role' => TeamRole::Owner->value]);
    }

    if ($actor !== 'guest') {
        $user = User::factory()->create();

        if ($actor !== 'unrelated') {
            $team->members()->attach($user, ['role' => $actor]);
        }

        $this->actingAs($user);
    }

    $memberships = DB::table('team_members')->orderBy('id')->get()->toArray();
    $response = $this->patch(route('teams.members.update', [$team, $owner]), ['role' => 'member']);

    if ($actor === 'guest') {
        $response->assertRedirect(route('login'));
    } else {
        $response->assertForbidden();
    }

    expect(DB::table('team_members')->orderBy('id')->get()->toArray())->toEqual($memberships);
})->with(['normal team' => false, 'personal team' => true])->with(['guest', 'unrelated', 'admin', 'member']);

test('no owner can be removed from a team with multiple owners', function (bool $removeFirst) {
    $firstOwner = User::factory()->create();
    $secondOwner = User::factory()->create();
    $team = Team::factory()->create();
    $team->members()->attach($firstOwner, ['role' => TeamRole::Owner->value]);
    $team->members()->attach($secondOwner, ['role' => TeamRole::Owner->value]);
    $target = $removeFirst ? $firstOwner : $secondOwner;
    $memberships = DB::table('team_members')->orderBy('id')->get()->toArray();
    $currentTeamId = $target->current_team_id;

    $this->actingAs($firstOwner)
        ->delete(route('teams.members.destroy', [$team, $target]))
        ->assertForbidden();

    expect(DB::table('team_members')->orderBy('id')->get()->toArray())->toEqual($memberships);
    expect($target->fresh()->current_team_id)->toBe($currentTeamId);
})->with(['second owner' => false, 'first owner' => true]);

test('an owner cannot change a membership belonging to another team', function () {
    $owner = User::factory()->create();
    $otherOwner = User::factory()->create();
    $memberships = DB::table('team_members')->orderBy('id')->get()->toArray();

    $this->actingAs($owner)
        ->patch(route('teams.members.update', [$owner->personalTeam(), $otherOwner]), ['role' => 'member'])
        ->assertNotFound();

    expect(DB::table('team_members')->orderBy('id')->get()->toArray())->toEqual($memberships);
});
