<?php

use App\Models\Listing;

require __DIR__.'/bootstrap-marketplace.php';
marketplaceBrowserApp();
$fixtures = json_decode(file_get_contents(getenv('SEESPACE_BROWSER_DIRECTORY').'/fixtures.json'), true, flags: JSON_THROW_ON_ERROR);
$reference = $argv[1] ?? '';
$state = $argv[2] ?? '';
if (! in_array($reference, [$fixtures['year'], ...array_column($fixtures['matrix'], 'reference')], true) || ! in_array($state, ['withdrawn_at', 'suspended_at'], true)) {
    throw new RuntimeException('Only known disposable matrix fixtures and unavailable states are allowed.');
}
Listing::query()->where('public_id', $reference)->sole()->forceFill([$state => now()])->save();
