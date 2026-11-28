<?php

namespace App\Http\Controllers\Marketplace;

use App\Data\ListingPrice;
use App\Http\Controllers\Controller;
use App\Http\Requests\Marketplace\DiscoveryRequest;
use App\Http\Resources\PublicListingResource;
use App\Models\ListingRevision;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\Storage;
use Inertia\Inertia;
use Inertia\Response as InertiaResponse;
use Symfony\Component\HttpFoundation\BinaryFileResponse;
use Symfony\Component\HttpFoundation\Response;
use Symfony\Component\HttpFoundation\StreamedResponse;

class PublicListingController extends Controller
{
    public function home(Request $request): InertiaResponse
    {
        $revisions = ListingRevision::query()->publiclyVisible()
            ->orderByDesc('listing_revisions.approved_at')->orderBy('public_id')->limit(3)->get();
        $metadata = ['title' => 'Find a space. Make it yours.', 'description' => 'Houses to call home. Land to build on. Explore houses and land for rent or sale with SeeSpace.', 'canonical' => $this->canonical('/')];
        Inertia::resolveUrlUsing(fn () => route('home', absolute: false));

        return Inertia::render('marketplace/Home', [
            'listings' => $revisions->map(fn (ListingRevision $revision) => (new PublicListingResource($revision))->resolve($request))->all(),
            'metadata' => $metadata,
        ])->withViewData('marketplaceMetadata', $metadata);
    }

    public function index(DiscoveryRequest $request): InertiaResponse
    {
        $filters = array_filter($request->validated(), fn ($value) => $value !== null && $value !== '');
        $query = ListingRevision::query()->publiclyVisible()
            ->addSelect('listing_revisions.approved_at as published_at', 'listing_revisions.price_units as sort_price_units');
        foreach (['purpose', 'category', 'city', 'area', 'currency', 'rental_period'] as $field) {
            if (isset($filters[$field])) {
                $query->where('listing_revisions.'.$field, $filters[$field]);
            }
        }
        foreach (['bedrooms', 'bathrooms'] as $field) {
            if (isset($filters[$field])) {
                $query->where('listing_revisions.'.$field, '>=', $filters[$field]);
            }
        }
        foreach (['min_price' => '>=', 'max_price' => '<='] as $field => $operator) {
            if (isset($filters[$field])) {
                $query->where('listing_revisions.price_units', $operator, ListingPrice::units($filters[$field]));
            }
        }
        $sort = $filters['sort'] ?? 'newest';
        $query->orderBy($sort === 'newest' ? 'published_at' : 'sort_price_units', $sort === 'price_asc' ? 'asc' : 'desc')->orderBy('public_id');
        $results = $query->cursorPaginate(12)->withPath(route('marketplace.index', absolute: false))->appends($filters);
        $path = route('marketplace.index', $filters, false);
        Inertia::resolveUrlUsing(fn () => $path);
        $metadata = ['title' => 'Houses and land for rent or sale', 'description' => 'Find your next space. Browse houses and land by city and area.', 'canonical' => $this->canonical($path)];

        return Inertia::render('marketplace/Index', [
            'listings' => $results->getCollection()->map(fn (ListingRevision $revision) => (new PublicListingResource($revision))->resolve($request))->all(),
            'pagination' => ['next' => $results->nextPageUrl(), 'previous' => $results->previousPageUrl()],
            'filters' => (object) $filters,
            'options' => ['currencies' => config('marketplace.currencies'), 'rental_periods' => config('marketplace.rental_periods')],
            'metadata' => $metadata,
        ])->withViewData('marketplaceMetadata', $metadata);
    }

    public function show(Request $request, string $reference): InertiaResponse|Response
    {
        $revision = ListingRevision::query()->publiclyVisible()->where('listings.public_id', $reference)->first();
        if (! $revision) {
            Inertia::resolveUrlUsing(fn () => route('marketplace.show', 'unavailable', false));

            return Inertia::render('marketplace/NotFound')->withViewData('marketplaceNotFound', true)->toResponse($request)->setStatusCode(404);
        }
        $listing = (new PublicListingResource($revision))->resolve($request);
        $metadata = ['title' => $revision->title, 'description' => $revision->category.' for '.$revision->purpose.' in '.$revision->area.', '.$revision->city.'.', 'canonical' => $this->canonical($listing['url'])];
        Inertia::resolveUrlUsing(fn () => $listing['url']);

        return Inertia::render('marketplace/Show', ['listing' => $listing, 'metadata' => $metadata])->withViewData('marketplaceMetadata', $metadata);
    }

    public function cover(string $reference, string $image): BinaryFileResponse
    {
        $revision = ListingRevision::query()->publiclyVisible()
            ->where('listings.public_id', $reference)->where('listing_revisions.cover_image_id', $image)->first();
        abort_unless($revision?->hasCoverImage(), 404);

        $disk = Storage::disk('local');
        $path = 'listing-covers/'.$image;
        $mime = $disk->mimeType($path);
        abort_unless(in_array($mime, ['image/webp', 'image/png'], true), 404);

        return response()->file($disk->path($path), ['Content-Type' => $mime, 'X-Content-Type-Options' => 'nosniff']);
    }

    public function sitemap(): StreamedResponse
    {
        return response()->stream(function (): void {
            echo '<?xml version="1.0" encoding="UTF-8"?><urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">';
            foreach (ListingRevision::query()->publiclyVisible()->orderBy('listing_revisions.id')->cursor() as $revision) {
                echo '<url><loc>'.htmlspecialchars($this->canonical(route('marketplace.show', $revision->public_id, false)), ENT_XML1 | ENT_QUOTES, 'UTF-8').'</loc></url>';
            }
            echo '</urlset>';
        }, 200, ['Content-Type' => 'application/xml', 'Cache-Control' => 'no-store']);
    }

    private function canonical(string $path): string
    {
        return rtrim(config('app.url'), '/').$path;
    }
}
