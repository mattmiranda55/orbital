<?php

namespace App\Http\Controllers;

use App\Models\Snapshot;
use Illuminate\Http\JsonResponse;
use Illuminate\Support\Facades\Cache;

// serves one snapshot; the key comes from the route's defaults
class SnapshotController extends Controller
{
    public function __invoke(string $key): JsonResponse
    {
        return response()->json(Cache::rememberForever(Snapshot::cacheKey($key), fn () => Snapshot::findOrFail($key)->data));
    }
}
