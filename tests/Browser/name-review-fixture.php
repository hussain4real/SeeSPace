<?php

use App\Actions\Marketplace\PublisherNames;
use App\Models\Publisher;
use Illuminate\Support\Facades\DB;

require __DIR__.'/bootstrap-marketplace.php';
marketplaceBrowserApp();
$fixtures = json_decode(file_get_contents(getenv('SEESPACE_BROWSER_DIRECTORY').'/fixtures.json'), true, flags: JSON_THROW_ON_ERROR)['name_review'];

match ($argv[1] ?? '') {
    'supersede' => app(PublisherNames::class)->request(Publisher::query()->findOrFail($fixtures['publisher'])->user, $fixtures['replacement']),
    'revoke' => DB::table('publisher_name_reviewers')->where('publisher_id', $fixtures['publisher'])->where('user_id', $fixtures['reviewer'])->update(['revoked_at' => now()]),
    default => throw new RuntimeException('Only the known disposable name review fixture may be changed.'),
};
