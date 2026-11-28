<?php

use App\Actions\Marketplace\PublisherNames;
use App\Http\Middleware\HandleInertiaRequests;
use App\Models\AgentMandate;
use App\Models\Listing;
use App\Models\ListingRevision;
use App\Models\PropertyAsset;
use App\Models\Publisher;
use App\Models\Team;
use App\Models\TeamInvitation;
use App\Models\User;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\Artisan;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\Gate;
use Illuminate\Support\Facades\Http;

/** @return array<string, array<object>> */
function recoveryRows(string $connection): array
{
    return collect(['migrations', 'users', 'teams', 'team_members', 'team_invitations', 'publishers', 'property_assets', 'agent_mandates', 'listings', 'listing_revisions', 'publisher_name_reviewers', 'publisher_name_requests', 'publisher_audit_events'])
        ->mapWithKeys(fn (string $table) => [$table => DB::connection($connection)->table($table)->orderBy('id')->get()->all()])->all();
}

test('a SQLite backup restores approved snapshots and ownership without changing its later source', function (string $journalMode) {
    $this->freezeTime();
    Http::preventStrayRequests();
    $this->withHeader('X-Inertia-Version', (new HandleInertiaRequests)->version(Request::create('/')));
    $originalConnection = DB::getDefaultConnection();
    $paths = [];

    try {
        foreach (['source', 'backup', 'restored'] as $name) {
            $path = tempnam(sys_get_temp_dir(), 'seespace-recovery-'.$name.'-');
            if ($path === false) {
                throw new RuntimeException('Unable to allocate a disposable recovery database.');
            }
            $paths[$name] = $path;
        }
        foreach (['source', 'restored'] as $name) {
            config(['database.connections.recovery_'.$name => array_replace(config('database.connections.sqlite'), [
                'database' => $paths[$name], 'url' => null, 'foreign_key_constraints' => true,
            ])]);
        }
        DB::setDefaultConnection('recovery_source');
        expect(Artisan::call('migrate', ['--database' => 'recovery_source', '--force' => true, '--no-interaction' => true]))->toBe(0);
        $source = DB::connection('recovery_source');
        expect($source->selectOne('PRAGMA journal_mode='.$journalMode)->journal_mode)->toBe($journalMode);
        if ($journalMode === 'wal') {
            $source->statement('PRAGMA wal_autocheckpoint=0');
        }

        $owner = User::factory()->create(['name' => 'PRIVATE-RECOVERY-OWNER']);
        $agent = User::factory()->create(['name' => 'PRIVATE-RECOVERY-AGENT']);
        $team = Team::factory()->create();
        $team->members()->attach([$owner->id => ['role' => 'owner'], $agent->id => ['role' => 'member']]);
        $owner->update(['current_team_id' => $team->id]);
        TeamInvitation::factory()->create(['team_id' => $team->id, 'invited_by' => $owner->id, 'email' => 'recovery@example.test']);
        $publisher = Publisher::factory()->approved()->create(['user_id' => $owner->id]);
        $delegate = Publisher::factory()->approved()->create(['user_id' => $agent->id]);
        $source->table('publisher_name_reviewers')->insert(['publisher_id' => $publisher->id, 'user_id' => $agent->id]);
        app(PublisherNames::class)->request($owner, 'PRIVATE-RECOVERY-NAME');
        $asset = PropertyAsset::factory()->create(['publisher_id' => $publisher->id]);
        AgentMandate::factory()->create(['property_asset_id' => $asset->id, 'publisher_id' => $delegate->id, 'revoked_at' => now()]);
        $listing = Listing::factory()->create(['property_asset_id' => $asset->id]);
        $approved = ListingRevision::factory()->create(['listing_id' => $listing->id, 'submitted_by' => $owner->id, 'currency' => 'NGN', 'rental_period' => 'month', 'approved_at' => now()]);
        $listing->forceFill(['public_revision_id' => $approved->id])->save();
        ListingRevision::factory()->create(['listing_id' => $listing->id, 'currency' => 'NGN', 'rental_period' => 'month', 'title' => 'PRIVATE-RECOVERY-PENDING']);
        $withdrawn = Listing::factory()->create(['property_asset_id' => $asset->id, 'withdrawn_at' => now()]);
        $hiddenRevision = ListingRevision::factory()->create(['listing_id' => $withdrawn->id, 'currency' => 'NGN', 'rental_period' => 'month', 'approved_at' => now()]);
        $withdrawn->forceFill(['public_revision_id' => $hiddenRevision->id])->save();
        $atBackup = recoveryRows('recovery_source');
        if ($journalMode === 'wal') {
            clearstatcache();
            expect(filesize($paths['source'].'-wal'))->toBeGreaterThan(0);
        }

        $source->getPdo()->exec('VACUUM INTO '.$source->getPdo()->quote($paths['backup']));
        expect(recoveryRows('recovery_source'))->toEqual($atBackup);
        $backupHash = hash_file('sha256', $paths['backup']);

        $listing->forceFill(['withdrawn_at' => now()])->save();
        $afterBackup = recoveryRows('recovery_source');
        expect($afterBackup)->not->toEqual($atBackup);
        expect(ListingRevision::query()->publiclyVisible()->count())->toBe(0);
        expect(copy($paths['backup'], $paths['restored']))->toBeTrue();
        expect(hash_file('sha256', $paths['restored']))->toBe($backupHash);

        DB::setDefaultConnection('recovery_restored');
        $restored = DB::connection('recovery_restored');
        expect($restored->selectOne('PRAGMA foreign_keys')->foreign_keys)->toBe(1);
        expect($restored->select('PRAGMA foreign_key_check'))->toBe([]);
        expect($restored->selectOne('PRAGMA integrity_check')->integrity_check)->toBe('ok');
        expect(recoveryRows('recovery_restored'))->toEqual($atBackup);
        expect(ListingRevision::query()->publiclyVisible()->sole()->id)->toBe($approved->id);
        expect(Listing::findOrFail($listing->id)->public_revision_id)->toBe($approved->id);
        expect(Team::findOrFail($team->id)->members()->wherePivot('role', 'owner')->sole()->id)->toBe($owner->id);
        expect(TeamInvitation::query()->sole()->invited_by)->toBe($owner->id);
        expect(AgentMandate::query()->active()->count())->toBe(0);
        expect(Gate::forUser(User::findOrFail($agent->id))->allows('update', PropertyAsset::findOrFail($asset->id)))->toBeFalse();

        foreach ([route('home'), route('marketplace.index')] as $url) {
            $this->get($url, ['X-Inertia' => 'true'])->assertOk()->assertJsonCount(1, 'props.listings')
                ->assertJsonPath('props.listings.0.reference', $listing->public_id)->assertDontSee('PRIVATE-RECOVERY');
        }
        $this->get(route('marketplace.show', $listing->public_id), ['X-Inertia' => 'true'])->assertOk()
            ->assertJsonPath('props.listing.title', 'Courtyard house')->assertJsonPath('props.listing.price.amount', '125.0000')
            ->assertJsonPath('props.listing.price.currency', 'NGN')->assertDontSee('PRIVATE-RECOVERY')->assertDontSee('PRIVATE-ADDRESS');
        $this->get(route('marketplace.show', $withdrawn->public_id))->assertNotFound();
        expect($this->get(route('marketplace.sitemap'))->assertOk()->streamedContent())
            ->toContain($listing->public_id)->not->toContain($withdrawn->public_id);
        expect(recoveryRows('recovery_restored'))->toEqual($atBackup);
        expect(recoveryRows('recovery_source'))->toEqual($afterBackup);
        expect(hash_file('sha256', $paths['backup']))->toBe($backupHash);
        Http::assertNothingSent();
    } finally {
        DB::setDefaultConnection($originalConnection);
        DB::purge('recovery_source');
        DB::purge('recovery_restored');
        foreach ($paths as $path) {
            foreach (['', '-wal', '-shm', '-journal'] as $suffix) {
                if (is_file($path.$suffix)) {
                    unlink($path.$suffix);
                }
            }
        }
    }
})->with(['rollback journal' => 'delete', 'write-ahead log' => 'wal']);
