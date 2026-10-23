<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Attributes\Fillable;
use Illuminate\Database\Eloquent\Attributes\Table;
use Illuminate\Database\Eloquent\Model;
use Illuminate\Support\Facades\Cache;

// latest trimmed copy of a single-document feed: station, news, tle
#[Table(key: 'key', keyType: 'string', incrementing: false)]
#[Fillable(['key', 'data'])]
class Snapshot extends Model
{
    public static function cacheKey(string $key): string
    {
        return "api.snapshot.{$key}";
    }

    public static function put(string $key, array $data): void
    {
        static::updateOrCreate(['key' => $key], ['data' => $data]);
        Cache::forget(static::cacheKey($key));
    }

    protected function casts(): array
    {
        return [
            'data' => 'array',
        ];
    }
}
