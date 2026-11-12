<?php

use Inertia\Testing\AssertableInertia as Assert;

test('a guest can review the prototype in the testing environment', function () {
    $this->get(route('prototype.index', ['screen' => 'results']))
        ->assertOk()
        ->assertInertia(fn (Assert $page) => $page->component('prototype/Studio'));
});

test('the prototype is unavailable outside development environments', function (string $environment) {
    $this->app->instance('env', $environment);

    $this->get(route('prototype.index'))->assertNotFound();
})->with(['production', 'staging']);
