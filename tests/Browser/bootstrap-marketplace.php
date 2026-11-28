<?php

use Illuminate\Contracts\Console\Kernel;
use Illuminate\Foundation\Application;
use Illuminate\Foundation\Vite;
use Illuminate\Support\Facades\Http;
use Illuminate\Support\Facades\Mail;
use Illuminate\Support\Facades\Notification;

/** Boot only an explicitly isolated, temporary browser-test database. */
function marketplaceBrowserApp(bool $initialize = false): Application
{
    $directory = realpath(getenv('SEESPACE_BROWSER_DIRECTORY') ?: '');
    if ($directory === false || ! str_starts_with($directory, realpath(sys_get_temp_dir()).'/seespace-m3-browser-')) {
        throw new RuntimeException('Set SEESPACE_BROWSER_DIRECTORY to a dedicated /tmp/seespace-m3-browser-* directory.');
    }
    $database = $directory.'/inventory.sqlite';
    if ($initialize) {
        $file = fopen($database, 'x');
        if ($file === false) {
            throw new RuntimeException('Refusing to overwrite a browser-test database.');
        }
        fclose($file);
        file_put_contents($directory.'/.env', '');
        mkdir($directory.'/sessions', 0700);
    } elseif (! is_file($database) || ! is_file($directory.'/fixtures.json')) {
        throw new RuntimeException('Seed this disposable browser database first.');
    }
    foreach ([
        'APP_ENV' => 'testing', 'APP_DEBUG' => 'false',
        'APP_KEY' => 'base64:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=',
        'APP_CONFIG_CACHE' => $directory.'/unused-config.php',
        'DB_CONNECTION' => 'sqlite', 'DB_DATABASE' => $database, 'DB_URL' => '',
        'MAIL_MAILER' => 'array', 'CACHE_STORE' => 'array', 'SESSION_DRIVER' => 'file',
        'QUEUE_CONNECTION' => 'sync', 'BROADCAST_CONNECTION' => 'null',
    ] as $key => $value) {
        putenv($key.'='.$value);
        $_ENV[$key] = $_SERVER[$key] = $value;
    }
    require dirname(__DIR__, 2).'/vendor/autoload.php';
    $app = require dirname(__DIR__, 2).'/bootstrap/app.php';
    $app->useEnvironmentPath($directory);
    $app->make(Kernel::class)->bootstrap();
    $app->make(Vite::class)->useHotFile($directory.'/unused-hot');
    config([
        'inertia.ssr.enabled' => false,
        'session.files' => $directory.'/sessions',
        'filesystems.disks.local.root' => $directory.'/storage',
    ]);
    Http::preventStrayRequests();
    Mail::fake();
    Notification::fake();

    return $app;
}
