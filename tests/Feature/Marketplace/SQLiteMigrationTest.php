<?php

use App\Models\Listing;
use App\Models\ListingRevision;
use App\Models\PropertyAsset;
use App\Models\Publisher;
use App\Models\Team;
use App\Models\TeamInvitation;
use App\Models\User;
use Illuminate\Support\Facades\Artisan;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\Http;

/** @return array<string, array<object>> */
function scaffoldRows(string $connection): array
{
    return collect(['users', 'teams', 'team_members', 'team_invitations'])
        ->mapWithKeys(fn (string $table) => [$table => DB::connection($connection)->table($table)->orderBy('id')->get()->all()])->all();
}

test('SQLite fresh setup and scaffold upgrade preserve records across marketplace rollback and reapply', function (bool $upgrade) {
    $this->freezeTime();
    Http::preventStrayRequests();
    $database = tempnam(sys_get_temp_dir(), 'seespace-m3-migration-');
    $connection = 'marketplace_rehearsal';
    config(['database.connections.'.$connection => array_replace(config('database.connections.sqlite'), [
        'database' => $database, 'url' => null, 'foreign_key_constraints' => true,
    ])]);
    $marketplaceMigration = 'database/migrations/2026_11_12_124017_create_marketplace_foundation_tables.php';
    $workflowMigration = 'database/migrations/2026_11_17_180647_create_publisher_name_workflow_tables.php';
    $coverMigration = 'database/migrations/2026_11_28_131606_add_cover_image_to_listing_revisions_table.php';
    $paths = $upgrade ? array_values(array_filter(glob(database_path('migrations/*.php')), fn (string $path) => basename($path) < basename($marketplaceMigration))) : [database_path('migrations')];
    $arguments = ['--database' => $connection, '--force' => true, '--no-interaction' => true];
    $originalConnection = DB::getDefaultConnection();
    DB::setDefaultConnection($connection);

    try {
        expect(Artisan::call('migrate', [...$arguments, '--path' => $paths, '--realpath' => true]))->toBe(0);
        $owner = User::factory()->connection($connection)->create(['name' => 'Disposable migration owner']);
        $member = User::factory()->connection($connection)->create();
        $team = Team::factory()->connection($connection)->create(['slug' => 'disposable-migration-team']);
        $team->members()->attach([$owner->id => ['role' => 'owner'], $member->id => ['role' => 'member']]);
        $owner->update(['current_team_id' => $team->id]);
        TeamInvitation::factory()->connection($connection)->create(['team_id' => $team->id, 'invited_by' => $owner->id, 'email' => 'migration-invite@example.test']);
        $before = scaffoldRows($connection);
        if ($upgrade) {
            expect(DB::connection($connection)->getSchemaBuilder()->hasTable('listings'))->toBeFalse();
            expect(Artisan::call('migrate', $arguments))->toBe(0);
        }
        expect(scaffoldRows($connection))->toEqual($before);
        $publisher = Publisher::factory()->connection($connection)->approved()->create(['user_id' => $owner->id]);
        $asset = PropertyAsset::factory()->connection($connection)->create(['publisher_id' => $publisher->id]);
        $listing = Listing::factory()->connection($connection)->create(['property_asset_id' => $asset->id]);
        $revision = ListingRevision::factory()->connection($connection)->create(['listing_id' => $listing->id, 'submitted_by' => $owner->id, 'currency' => 'NGN', 'rental_period' => 'month', 'approved_at' => now()]);
        $listing->forceFill(['public_revision_id' => $revision->id])->save();
        expect(ListingRevision::on($connection)->publiclyVisible()->sole()->public_id)->toBe($listing->public_id);
        expect(DB::connection($connection)->select('PRAGMA foreign_key_check'))->toBe([]);
        expect(DB::connection($connection)->selectOne('PRAGMA integrity_check')->integrity_check)->toBe('ok');

        if ($upgrade) {
            $rehearsal = DB::connection($connection);
            expect(Artisan::call('migrate:rollback', [...$arguments, '--path' => [$workflowMigration, $coverMigration], '--step' => 2]))->toBe(0);
            $priorRevision = $rehearsal->table('listing_revisions')->sole();
            $priorPublisher = $rehearsal->table('publishers')->sole();
            expect(Artisan::call('migrate', [...$arguments, '--path' => [$workflowMigration]]))->toBe(0);
            expect($rehearsal->table('listing_revisions')->sole())->toEqual($priorRevision);
            expect($rehearsal->table('publishers')->sole())->toEqual($priorPublisher);
            $requestId = $rehearsal->table('publisher_name_requests')->insertGetId([
                'publisher_id' => $publisher->id, 'proposed_name' => 'Disposable pending name', 'created_at' => now(),
            ]);
            $rehearsal->table('publisher_name_reviewers')->insert(['publisher_id' => $publisher->id, 'user_id' => $member->id]);
            $rehearsal->table('publisher_audit_events')->insert([
                'publisher_id' => $publisher->id, 'actor_id' => $owner->id, 'event' => 'name_requested', 'name_request_id' => $requestId, 'created_at' => now(),
            ]);
            $nameTables = ['publisher_name_requests', 'publisher_name_reviewers', 'publisher_audit_events'];
            $nameRows = fn () => array_map(fn (string $table) => $rehearsal->table($table)->sole(), $nameTables);
            $priorNames = $nameRows();

            expect(Artisan::call('migrate', [...$arguments, '--path' => [$coverMigration]]))->toBe(0);
            expect($rehearsal->table('listing_revisions')->first(array_keys((array) $priorRevision)))->toEqual($priorRevision);
            expect($rehearsal->table('listing_revisions')->sole()->cover_image_id)->toBeNull();
            expect($nameRows())->toEqual($priorNames);
            expect(Artisan::call('migrate:rollback', [...$arguments, '--path' => [$coverMigration], '--step' => 1]))->toBe(0);
            expect($rehearsal->table('listing_revisions')->sole())->toEqual($priorRevision);
            expect($nameRows())->toEqual($priorNames);
            expect(Artisan::call('migrate', [...$arguments, '--path' => [$coverMigration]]))->toBe(0);
        }

        expect(Artisan::call('migrate:rollback', [...$arguments, '--path' => [$marketplaceMigration, 'database/migrations/2026_11_13_030650_add_approved_display_name_to_publishers_table.php', $workflowMigration, $coverMigration], '--step' => 4]))->toBe(0);
        expect(DB::connection($connection)->getSchemaBuilder()->hasTable('listings'))->toBeFalse();
        expect(scaffoldRows($connection))->toEqual($before);
        expect(Artisan::call('migrate', $arguments))->toBe(0);
        foreach (['publishers', 'property_assets', 'agent_mandates', 'listings', 'listing_revisions', 'publisher_name_reviewers', 'publisher_name_requests', 'publisher_audit_events'] as $table) {
            expect(DB::connection($connection)->table($table)->count())->toBe(0);
        }
        expect(scaffoldRows($connection))->toEqual($before);
        expect(DB::connection($connection)->select('PRAGMA foreign_key_check'))->toBe([]);
        expect(DB::connection($connection)->selectOne('PRAGMA integrity_check')->integrity_check)->toBe('ok');
        Http::assertNothingSent();
    } finally {
        DB::setDefaultConnection($originalConnection);
        DB::purge($connection);
        unlink($database);
        foreach (['-wal', '-shm'] as $suffix) {
            if (is_file($database.$suffix)) {
                unlink($database.$suffix);
            }
        }
    }
})->with(['fresh' => false, 'scaffold upgrade' => true]);
