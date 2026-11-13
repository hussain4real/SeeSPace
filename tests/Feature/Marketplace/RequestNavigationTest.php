<?php

use App\Http\Middleware\HandleInertiaRequests;
use App\Models\User;
use Illuminate\Http\Request;

beforeEach(function () {
    $this->withHeader('X-Inertia-Version', (new HandleInertiaRequests)->version(Request::create('/')));
});

test('request URLs and private props restore after public navigation in one application instance', function (string $surface, string $destination) {
    $user = User::factory()->create(['name' => 'PRIVATE-NAVIGATION-USER']);
    $this->actingAs($user);
    $publicUrl = match ($surface) {
        'home' => '/', 'results' => '/listings?city=Test%20City', 'unavailable' => '/listings/unknown',
    };
    $expectedPublicUrl = $surface === 'unavailable' ? '/listings/unavailable' : $publicUrl;
    $privateUrl = match ($destination) {
        'profile' => '/settings/profile', 'teams' => '/settings/teams', 'appearance' => '/settings/appearance',
    };
    $component = match ($destination) {
        'profile' => 'settings/Profile', 'teams' => 'teams/Index', 'appearance' => 'settings/Appearance',
    };
    foreach ([[], ['X-Inertia' => 'true']] as $headers) {
        $first = $this->get($privateUrl, $headers)->assertOk();
        $firstPage = $headers === [] ? $first->viewData('page') : $first->json();
        expect($firstPage['url'])->toBe($privateUrl);

        $public = $this->get($publicUrl, $headers);
        $surface === 'unavailable' ? $public->assertNotFound() : $public->assertOk();
        $publicPage = $headers === [] ? $public->viewData('page') : $public->json();
        expect($publicPage['url'])->toBe($expectedPublicUrl);
        expect($publicPage['props'])->not->toHaveKeys(['auth', 'teams', 'currentTeam']);
        $public->assertDontSee('PRIVATE-NAVIGATION-USER', false);

        $last = $this->get($privateUrl, $headers)->assertOk();
        $lastPage = $headers === [] ? $last->viewData('page') : $last->json();
        expect($lastPage['url'])->toBe($privateUrl);
        expect($lastPage['component'])->toBe($component);
        expect($lastPage['props']['auth']['user']['id'])->toBe($user->id);
        expect(data_get($lastPage, 'props.currentTeam.id'))->toBe($user->current_team_id);
    }
})->with(['home', 'results', 'unavailable'])->with(['profile', 'teams', 'appearance']);

test('guest auth and public URLs remain request scoped in both directions', function () {
    foreach ([[], ['X-Inertia' => 'true']] as $headers) {
        foreach (['/login', '/', '/login', '/listings/unknown', '/register', '/listings', '/login'] as $url) {
            $response = $this->get($url, $headers);
            $url === '/listings/unknown' ? $response->assertNotFound() : $response->assertOk();
            $page = $headers === [] ? $response->viewData('page') : $response->json();
            expect($page['url'])->toBe($url === '/listings/unknown' ? '/listings/unavailable' : $url);
            if (in_array($url, ['/login', '/register'], true)) {
                expect($page['component'])->toBe($url === '/login' ? 'auth/Login' : 'auth/Register');
                expect($page['props']['auth']['user'])->toBeNull();
            } else {
                expect($page['props'])->not->toHaveKeys(['auth', 'teams', 'currentTeam']);
            }
        }
    }
});
