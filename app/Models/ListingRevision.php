<?php

namespace App\Models;

use Database\Factories\ListingRevisionFactory;
use Illuminate\Database\Eloquent\Attributes\Scope;
use Illuminate\Database\Eloquent\Builder;
use Illuminate\Database\Eloquent\Factories\HasFactory;
use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\Relations\BelongsTo;
use Illuminate\Database\Query\JoinClause;
use Illuminate\Support\Carbon;
use Illuminate\Support\Str;

/**
 * @property int $id
 * @property int $listing_id
 * @property int|null $submitted_by
 * @property string $title
 * @property string $description
 * @property string $purpose
 * @property string $category
 * @property string $city
 * @property string $area
 * @property int $price_units
 * @property string $currency
 * @property string|null $rental_period
 * @property int|null $bedrooms
 * @property int|null $bathrooms
 * @property string|null $size
 * @property string|null $size_unit
 * @property Carbon|null $approved_at
 * @property Carbon $created_at
 * @property string|null $cover_image_id
 * @property string|null $cover_image_alt
 * @property-read string $public_id
 * @property-read string|null $publisher_display_name
 */
class ListingRevision extends Model
{
    /** @use HasFactory<ListingRevisionFactory> */
    use HasFactory;

    public const UPDATED_AT = null;

    protected static function booted(): void
    {
        static::updating(function (): never {
            throw new \LogicException('Listing revisions are immutable. Submit a new revision.');
        });
        static::deleting(function (): never {
            throw new \LogicException('Listing revisions cannot be deleted through the application.');
        });
    }

    /** @return BelongsTo<Listing, $this> */
    public function listing(): BelongsTo
    {
        return $this->belongsTo(Listing::class);
    }

    public function hasCoverImage(): bool
    {
        return Str::isUuid($this->cover_image_id ?? '') && filled($this->cover_image_alt);
    }

    /**
     * Select the same eligible snapshot for discovery, details and sitemap.
     *
     * @param  Builder<ListingRevision>  $query
     */
    #[Scope]
    protected function publiclyVisible(Builder $query): void
    {
        $query->select('listing_revisions.*', 'listings.public_id')
            ->selectRaw("CASE WHEN publishers.display_name_approved_at IS NOT NULL AND publishers.display_name_approved_at <= ? AND TRIM(publishers.approved_display_name) <> '' THEN publishers.approved_display_name ELSE NULL END AS publisher_display_name", [now()])
            ->join('listings', function (JoinClause $join): void {
                $join->on('listings.public_revision_id', '=', 'listing_revisions.id')
                    ->on('listings.id', '=', 'listing_revisions.listing_id');
            })
            ->join('property_assets', 'property_assets.id', '=', 'listings.property_asset_id')
            ->join('publishers', 'publishers.id', '=', 'property_assets.publisher_id')
            ->join('users', 'users.id', '=', 'publishers.user_id')
            ->whereNull('listings.withdrawn_at')->whereNull('listings.suspended_at')
            ->whereNotNull('publishers.approved_at')->where('publishers.approved_at', '<=', now())
            ->whereNull('publishers.revoked_at')
            ->whereNotNull('listing_revisions.approved_at')->where('listing_revisions.approved_at', '<=', now())
            ->whereIn('listing_revisions.category', ['house', 'land'])
            ->where('listing_revisions.price_units', '>', 0)
            ->whereIn('listing_revisions.currency', config('marketplace.currencies', []))
            ->where(function (Builder $query): void {
                $query->where(function (Builder $query): void {
                    $query->where('listing_revisions.purpose', 'sale')->whereNull('listing_revisions.rental_period');
                })->orWhere(function (Builder $query): void {
                    $query->where('listing_revisions.purpose', 'rent')->whereIn('listing_revisions.rental_period', config('marketplace.rental_periods', []));
                });
            });
    }

    /** @return array<string, string> */
    protected function casts(): array
    {
        return ['approved_at' => 'datetime', 'price_units' => 'integer', 'bedrooms' => 'integer', 'bathrooms' => 'integer', 'size' => 'decimal:2'];
    }
}
