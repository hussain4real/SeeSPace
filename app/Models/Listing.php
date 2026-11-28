<?php

namespace App\Models;

use Database\Factories\ListingFactory;
use Illuminate\Database\Eloquent\Factories\HasFactory;
use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\Relations\BelongsTo;
use Illuminate\Database\Eloquent\Relations\HasMany;
use Illuminate\Support\Carbon;
use Illuminate\Support\Str;

/**
 * @property int $id
 * @property int $property_asset_id
 * @property string $public_id
 * @property int|null $public_revision_id
 * @property Carbon|null $withdrawn_at
 * @property Carbon|null $suspended_at
 * @property-read PropertyAsset $propertyAsset
 */
class Listing extends Model
{
    /** @use HasFactory<ListingFactory> */
    use HasFactory;

    protected static function booted(): void
    {
        static::creating(function (Listing $listing): void {
            $listing->public_id ??= (string) Str::uuid();
        });
    }

    /** @return BelongsTo<PropertyAsset, $this> */
    public function propertyAsset(): BelongsTo
    {
        return $this->belongsTo(PropertyAsset::class);
    }

    /** @return HasMany<ListingRevision, $this> */
    public function revisions(): HasMany
    {
        return $this->hasMany(ListingRevision::class);
    }

    /** @return array<string, string> */
    protected function casts(): array
    {
        return ['withdrawn_at' => 'datetime', 'suspended_at' => 'datetime'];
    }
}
