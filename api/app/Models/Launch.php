<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Attributes\Fillable;
use Illuminate\Database\Eloquent\Attributes\Table;
use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\Relations\HasMany;
use Illuminate\Support\Carbon;

#[Table(keyType: 'string', incrementing: false)]
#[Fillable(['id', 'net', 'll2_updated_at', 'in_schedule', 'data'])]
class Launch extends Model
{
    // LL2 can take hours to post a result, so a flight an hour past liftoff counts as done too
    public static function isFinished(array $data): bool
    {
        $status = $data['status']['abbrev'];

        return in_array($status, ['Success', 'Failure', 'Partial Failure'], true)
            || ($status === 'In Flight' && Carbon::parse($data['net'])->addHour()->isPast());
    }

    public function launchChanges(): HasMany
    {
        return $this->hasMany(LaunchChange::class);
    }

    protected function casts(): array
    {
        return [
            'net' => 'datetime',
            'll2_updated_at' => 'datetime',
            'in_schedule' => 'boolean',
            'data' => 'array',
        ];
    }
}
