<?php

namespace App\Models;

use Database\Factories\PropertyAssetFactory;
use Illuminate\Database\Eloquent\Factories\HasFactory;
use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\Relations\BelongsTo;
use Illuminate\Database\Eloquent\Relations\HasMany;

/**
 * @property int $id
 * @property int $publisher_id
 * @property string $category
 * @property string|null $private_address
 * @property-read Publisher $publisher
 */
class PropertyAsset extends Model
{
    /** @use HasFactory<PropertyAssetFactory> */
    use HasFactory;

    /** @return BelongsTo<Publisher, $this> */
    public function publisher(): BelongsTo
    {
        return $this->belongsTo(Publisher::class);
    }

    /** @return HasMany<AgentMandate, $this> */
    public function mandates(): HasMany
    {
        return $this->hasMany(AgentMandate::class);
    }
}
