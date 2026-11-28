<?php

namespace App\Models;

use Database\Factories\AgentMandateFactory;
use Illuminate\Database\Eloquent\Attributes\Scope;
use Illuminate\Database\Eloquent\Builder;
use Illuminate\Database\Eloquent\Factories\HasFactory;
use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\Relations\BelongsTo;
use Illuminate\Support\Carbon;

/**
 * @property int $id
 * @property int $property_asset_id
 * @property int $publisher_id
 * @property bool $can_edit
 * @property bool $can_withdraw
 * @property Carbon $starts_at
 * @property Carbon $expires_at
 * @property Carbon|null $revoked_at
 */
class AgentMandate extends Model
{
    /** @use HasFactory<AgentMandateFactory> */
    use HasFactory;

    /** @param Builder<AgentMandate> $query */
    #[Scope]
    protected function active(Builder $query): void
    {
        $query->whereNull('revoked_at')->where('starts_at', '<=', now())->where('expires_at', '>', now());
    }

    /** @return BelongsTo<Publisher, $this> */
    public function publisher(): BelongsTo
    {
        return $this->belongsTo(Publisher::class);
    }

    /** @return BelongsTo<PropertyAsset, $this> */
    public function propertyAsset(): BelongsTo
    {
        return $this->belongsTo(PropertyAsset::class);
    }

    /** @return array<string, string> */
    protected function casts(): array
    {
        return ['starts_at' => 'datetime', 'expires_at' => 'datetime', 'revoked_at' => 'datetime', 'can_edit' => 'boolean', 'can_withdraw' => 'boolean'];
    }
}
