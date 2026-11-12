<?php

use Illuminate\Http\Request;

$public = realpath(dirname(__DIR__, 2).'/public');
$path = realpath($public.parse_url($_SERVER['REQUEST_URI'], PHP_URL_PATH));
if ($path !== false && str_starts_with($path, $public.'/') && is_file($path)) {
    return false;
}
require __DIR__.'/bootstrap-marketplace.php';
marketplaceBrowserApp()->handleRequest(Request::capture());
