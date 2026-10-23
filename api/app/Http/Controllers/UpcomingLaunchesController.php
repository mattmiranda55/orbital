<?php

namespace App\Http\Controllers;

use App\Models\Launch;
use Illuminate\Http\JsonResponse;
use Illuminate\Support\Facades\Cache;

class UpcomingLaunchesController extends Controller
{
    public const CACHE_KEY = 'api.launches.upcoming';

    public function __invoke(): JsonResponse
    {
        $launches = Cache::rememberForever(self::CACHE_KEY, fn () => Launch::query()
            ->where('in_schedule', true)
            ->orderBy('net')
            ->pluck('data')
            ->all());

        return response()->json($launches);
    }
}
