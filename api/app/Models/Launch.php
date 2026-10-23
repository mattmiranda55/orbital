<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Attributes\Fillable;
use Illuminate\Database\Eloquent\Attributes\Table;
use Illuminate\Database\Eloquent\Model;

#[Table(keyType: 'string', incrementing: false)]
#[Fillable(['id', 'net', 'll2_updated_at', 'in_schedule', 'data'])]
class Launch extends Model
{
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
