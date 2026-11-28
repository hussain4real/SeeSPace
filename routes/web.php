<?php

use App\Http\Controllers\DashboardController;
use App\Http\Controllers\Marketplace\AgentMandateController;
use App\Http\Controllers\Marketplace\ListingController;
use App\Http\Controllers\Marketplace\PropertyAssetController;
use App\Http\Controllers\Marketplace\PublicListingController;
use App\Http\Controllers\Marketplace\PublisherNameController;
use App\Http\Controllers\PrototypeController;
use App\Http\Controllers\Teams\TeamInvitationController;
use App\Http\Middleware\EnsureTeamMembership;
use Illuminate\Support\Facades\Route;

Route::get('/', [PublicListingController::class, 'home'])->name('home');

Route::get('/listings', [PublicListingController::class, 'index'])->name('marketplace.index');
Route::get('/listings/{reference}', [PublicListingController::class, 'show'])->name('marketplace.show');
Route::get('/listings/{reference}/cover/{image}', [PublicListingController::class, 'cover'])->whereUuid(['reference', 'image'])->name('marketplace.cover');
Route::get('/sitemap.xml', [PublicListingController::class, 'sitemap'])->name('marketplace.sitemap');

Route::prefix('publisher')->name('publisher.')->middleware(['auth', 'verified'])->group(function (): void {
    Route::get('display-name', [PublisherNameController::class, 'show'])->name('display-name');
    Route::get('{publisher}/display-name/review', [PublisherNameController::class, 'showReview'])->whereNumber('publisher')->name('display-name.review');
    Route::post('name-requests', [PublisherNameController::class, 'store'])->name('name-requests.store');
    Route::post('{publisher}/name-requests/{nameRequest}/review', [PublisherNameController::class, 'review'])->whereNumber(['publisher', 'nameRequest'])->name('name-requests.review');
    Route::post('assets', [PropertyAssetController::class, 'store'])->name('assets.store');
    Route::post('assets/{asset}/listings', [ListingController::class, 'store'])->name('listings.store');
    Route::get('listings/{listing}', [ListingController::class, 'show'])->name('listings.show');
    Route::post('listings/{listing}/revisions', [ListingController::class, 'update'])->name('listings.update');
    Route::delete('listings/{listing}/publication', [ListingController::class, 'destroy'])->name('listings.withdraw');
    Route::delete('assets/{asset}/mandates/{mandate}', [AgentMandateController::class, 'destroy'])->name('mandates.destroy');
});
Route::get('/design-prototype', PrototypeController::class)->name('prototype.index');

Route::prefix('{current_team}')
    ->middleware(['auth', 'verified', EnsureTeamMembership::class])
    ->group(function () {
        Route::get('dashboard', DashboardController::class)->name('dashboard');
    });

Route::middleware(['auth'])->group(function () {
    Route::post('invitations/{invitation}/accept', [TeamInvitationController::class, 'accept'])->name('invitations.accept');
    Route::delete('invitations/{invitation}', [TeamInvitationController::class, 'decline'])->name('invitations.decline');
});

require __DIR__.'/settings.php';
