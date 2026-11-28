<?php

namespace App\Http\Controllers\Marketplace;

use App\Actions\Marketplace\PublisherNames;
use App\Http\Controllers\Controller;
use App\Http\Requests\Marketplace\ReviewPublisherNameRequest;
use App\Http\Requests\Marketplace\StorePublisherNameRequest;
use App\Models\Publisher;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\RedirectResponse;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\DB;
use Inertia\Inertia;
use Inertia\Response;

class PublisherNameController extends Controller
{
    public function show(Request $request): Response
    {
        $publisher = Publisher::approved()->where('user_id', $request->user()->id)->firstOrFail();

        return $this->page($publisher, false);
    }

    public function showReview(Request $request, int $publisher): Response
    {
        $subject = Publisher::approved()->whereKey($publisher)->firstOrFail();
        abort_if($subject->user_id === $request->user()->id, 404);
        abort_unless(DB::table('publisher_name_reviewers')->where('publisher_id', $publisher)->where('user_id', $request->user()->id)->whereNull('revoked_at')->exists(), 404);

        return $this->page($subject, true);
    }

    private function page(Publisher $publisher, bool $review): Response
    {
        $pending = DB::table('publisher_name_requests')->where('publisher_id', $publisher->id)->where('status', 'pending')->first(['id', 'proposed_name']);

        return Inertia::render('publisher/DisplayName', [
            'publisherId' => $publisher->id,
            'approvedName' => $publisher->approved_display_name,
            'pending' => $pending,
            'review' => $review,
        ]);
    }

    public function store(StorePublisherNameRequest $request, PublisherNames $names): JsonResponse|RedirectResponse
    {
        $validated = $request->validated();
        $name = trim($validated['name']);
        abort_if($name === '', 422);

        $id = $names->request($request->user(), $name);

        return $request->wantsJson() ? response()->json(['request_id' => $id], 201) : to_route('publisher.display-name');
    }

    public function review(ReviewPublisherNameRequest $request, int $publisher, int $nameRequest, PublisherNames $names): JsonResponse|RedirectResponse
    {
        $validated = $request->validated();
        if (! $names->review($request->user(), $publisher, $nameRequest, $validated['decision'])) {
            if ($request->wantsJson()) {
                return response()->json(['message' => 'This name request is no longer pending.'], 409);
            }

            return to_route('publisher.display-name.review', $publisher)
                ->withErrors(['decision' => __('This request has changed. Review the current proposal before deciding.')]);
        }

        return $request->wantsJson() ? response()->json(['reviewed' => true]) : to_route('publisher.display-name.review', $publisher);
    }
}
