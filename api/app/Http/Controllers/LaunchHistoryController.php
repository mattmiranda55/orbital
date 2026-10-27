<?php

namespace App\Http\Controllers;

use App\Models\Launch;
use Illuminate\Http\JsonResponse;

class LaunchHistoryController extends Controller {
    private const LIMIT = 50;

    public function __invoke(): JsonResponse {
        $launches = Launch::query()
            ->where('net', '<=', now())
            ->orderByDesc('net')
            ->limit(self::LIMIT * 2)
            ->pluck('data')
            ->filter(fn (array $launch) => Launch::isFinished($launch))
            ->take(self::LIMIT)
            ->values();

        return response()->json($launches);
    }
}
