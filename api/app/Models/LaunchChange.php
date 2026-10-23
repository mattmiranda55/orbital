<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Attributes\Fillable;
use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\Relations\BelongsTo;

#[Fillable(['field', 'old_value', 'new_value'])]
class LaunchChange extends Model
{
    public function launch(): BelongsTo
    {
        return $this->belongsTo(Launch::class);
    }
}
