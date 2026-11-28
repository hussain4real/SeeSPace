<?php

namespace App\Models;

use Database\Factories\PublisherFactory;
use Illuminate\Database\Eloquent\Attributes\Scope;
use Illuminate\Database\Eloquent\Builder;
use Illuminate\Database\Eloquent\Factories\HasFactory;
use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\Relations\BelongsTo;
use Illuminate\Support\Carbon;

/**
 * @property int $id
 * @property int|null $user_id
 * @property Carbon|null $approved_at
 * @property Carbon|null $revoked_at
 * @property string|null $approved_display_name
 * @property Carbon|null $display_name_approved_at
 */
class Publisher extends Model
{
    /** @use HasFactory<PublisherFactory> */
    use HasFactory;

    protected static function booted(): void
    {
        static::updating(function (Publisher $publisher): void {
            if ($publisher->getOriginal('display_name_approved_at') !== null && $publisher->isDirty(['approved_display_name', 'display_name_approved_at'])) {
                throw new \LogicException('Approved display-name changes require a separately defined approval workflow.');
            }
        });
    }

    /** @return BelongsTo<User, $this> */
    public function user(): BelongsTo
    {
        return $this->belongsTo(User::class);
    }

    /** @param Builder<Publisher> $query */
    #[Scope]
    protected function approved(Builder $query): void
    {
        $query->whereNotNull('approved_at')->where('approved_at', '<=', now())->whereNull('revoked_at')->whereHas('user');
    }

    /** @return array<string, string> */
    protected function casts(): array
    {
        return ['approved_at' => 'datetime', 'revoked_at' => 'datetime', 'display_name_approved_at' => 'datetime'];
    }
}
