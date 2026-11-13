<?php

use App\Models\Listing;
use Illuminate\Contracts\Http\Kernel;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\Auth;
use Illuminate\Support\Facades\Http;

require __DIR__.'/bootstrap-marketplace.php';
$app = marketplaceBrowserApp();
$port = filter_var($argv[1] ?? null, FILTER_VALIDATE_INT, ['options' => ['min_range' => 1024, 'max_range' => 65535]]);
if ($port === false) {
    throw new RuntimeException('Supply the ephemeral loopback SSR port.');
}
$ssrUrl = 'http://127.0.0.1:'.$port;
config(['inertia.ssr.enabled' => true, 'inertia.ssr.url' => $ssrUrl, 'inertia.ssr.throw_on_error' => true]);
Http::allowStrayRequests([$ssrUrl.'/render']);
$fixtures = json_decode(file_get_contents(getenv('SEESPACE_BROWSER_DIRECTORY').'/fixtures.json'), true, flags: JSON_THROW_ON_ERROR);
$reference = $fixtures['matrix'][0]['reference'];
$kernel = $app->make(Kernel::class);
$responses = [];
foreach (['home' => '/', 'results' => '/listings', 'detail' => '/listings/'.$reference, 'unavailable' => '/listings/unknown', 'login' => '/login', 'profile' => '/settings/profile', 'teams' => '/settings/teams', 'appearance' => '/settings/appearance'] as $surface => $path) {
    if ($surface === 'profile') {
        Auth::guard()->setUser(Listing::query()->where('public_id', $reference)->sole()->propertyAsset->publisher->user);
    }
    $request = Request::create($path);
    $response = $kernel->handle($request);
    $responses[] = ['surface' => $surface, 'status' => $response->getStatusCode(), 'body' => $response->getContent()];
    $kernel->terminate($request, $response);
}
echo json_encode($responses, JSON_THROW_ON_ERROR);
