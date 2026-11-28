<?php

use App\Models\AgentMandate;
use App\Models\Listing;
use App\Models\ListingRevision;
use App\Models\PropertyAsset;
use App\Models\Publisher;
use Illuminate\Support\Facades\Artisan;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\Http;

test('SQLite display-name upgrade and rollback preserve existing marketplace and ownership records', function () {
    $this->freezeTime();
    Http::preventStrayRequests();
    $database = tempnam(sys_get_temp_dir(), 'seespace-display-migration-');
    $connection = 'publisher_display_rehearsal';
    config(['database.connections.'.$connection => array_replace(config('database.connections.sqlite'), [
        'database' => $database, 'url' => null, 'foreign_key_constraints' => true,
    ])]);
    $migration = 'database/migrations/2026_11_13_030650_add_approved_display_name_to_publishers_table.php';
    $paths = array_values(array_filter(glob(database_path('migrations/*.php')), fn (string $path) => basename($path) !== basename($migration)));
    $arguments = ['--database' => $connection, '--force' => true, '--no-interaction' => true];
    $originalConnection = DB::getDefaultConnection();
    DB::setDefaultConnection($connection);

    try {
        expect(Artisan::call('migrate', [...$arguments, '--path' => $paths, '--realpath' => true]))->toBe(0);
        $publisher = Publisher::factory()->approved()->create();
        $asset = PropertyAsset::factory()->for($publisher)->create();
        $rent = Listing::factory()->for($asset)->create();
        $sale = Listing::factory()->for($asset)->create();
        foreach (['rent' => $rent, 'sale' => $sale] as $purpose => $listing) {
            $revision = ListingRevision::factory()->for($listing)->create(['purpose' => $purpose, 'rental_period' => $purpose === 'rent' ? 'month' : null, 'currency' => 'NGN', 'approved_at' => now()]);
            $listing->forceFill(['public_revision_id' => $revision->id])->save();
            ListingRevision::factory()->for($listing)->create(['title' => 'PRIVATE-PENDING']);
        }
        AgentMandate::factory()->for($asset)->create(['revoked_at' => now()]);
        $tables = ['users', 'teams', 'team_members', 'property_assets', 'agent_mandates', 'listings', 'listing_revisions'];
        $snapshot = fn () => collect($tables)->mapWithKeys(fn (string $table) => [$table => DB::table($table)->orderBy('id')->get()->all()])->all();
        $before = $snapshot();
        $publishersBefore = DB::table('publishers')->orderBy('id')->get()->all();

        expect(Artisan::call('migrate', $arguments))->toBe(0);

        expect($snapshot())->toEqual($before);
        foreach (Publisher::all() as $existing) {
            expect($existing->approved_display_name)->toBeNull();
            expect($existing->display_name_approved_at)->toBeNull();
        }
        expect(ListingRevision::query()->publiclyVisible()->count())->toBe(2);
        $publisher->forceFill(['approved_display_name' => 'Synthetic approved identity', 'display_name_approved_at' => now()])->save();
        expect(ListingRevision::query()->publiclyVisible()->pluck('publisher_display_name')->all())->toBe(['Synthetic approved identity', 'Synthetic approved identity']);
        expect(DB::select('PRAGMA foreign_key_check'))->toBe([]);
        expect(DB::selectOne('PRAGMA integrity_check')->integrity_check)->toBe('ok');

        expect(Artisan::call('migrate:rollback', [...$arguments, '--path' => [$migration], '--step' => 1]))->toBe(0);

        expect($snapshot())->toEqual($before);
        expect(DB::table('publishers')->orderBy('id')->get()->all())->toEqual($publishersBefore);
        expect(Artisan::call('migrate', $arguments))->toBe(0);
        expect($snapshot())->toEqual($before);
        expect(Publisher::findOrFail($publisher->id)->approved_display_name)->toBeNull();
        expect(ListingRevision::query()->publiclyVisible()->count())->toBe(2);
        expect(DB::select('PRAGMA foreign_key_check'))->toBe([]);
        expect(DB::selectOne('PRAGMA integrity_check')->integrity_check)->toBe('ok');
        Http::assertNothingSent();
    } finally {
        DB::setDefaultConnection($originalConnection);
        DB::purge($connection);
        unlink($database);
    }
});
