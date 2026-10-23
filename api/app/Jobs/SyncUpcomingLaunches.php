<?php

namespace App\Jobs;

use App\Http\Controllers\UpcomingLaunchesController;
use App\Models\Launch;
use App\Services\Ll2\TrimLaunch;
use Illuminate\Contracts\Queue\ShouldQueue;
use Illuminate\Foundation\Queue\Queueable;
use Illuminate\Support\Facades\Cache;
use Illuminate\Support\Facades\Http;

class SyncUpcomingLaunches implements ShouldQueue
{
    use Queueable;

    public int $tries = 3;

    public array $backoff = [60, 300];

    // page 1 alone can't tell which launches left the schedule, so only a full sweep marks the rest as gone
    public function __construct(public bool $fullSweep) {}

    public function handle(TrimLaunch $trim): void
    {
        $url = env('LL2_BASE_URL').'/launches/upcoming/';
        $query = ['mode' => 'detailed', 'limit' => 100, 'lsp__id' => env('LL2_PROVIDER_IDS')];
        $seen = [];

        do {
            $page = Http::acceptJson()->timeout(90)->get($url, $query)->throw()->json();

            foreach ($page['results'] as $launch) {
                Launch::updateOrCreate(['id' => $launch['id']], [
                    'net' => $launch['net'],
                    'll2_updated_at' => $launch['last_updated'],
                    'in_schedule' => true,
                    'data' => $trim($launch),
                ]);
                $seen[] = $launch['id'];
            }

            // `next` already carries the query string
            $url = $page['next'];
            $query = [];
        } while ($this->fullSweep && $url);

        if ($this->fullSweep) {
            Launch::query()->whereNotIn('id', $seen)->update(['in_schedule' => false]);
        }

        Cache::forget(UpcomingLaunchesController::CACHE_KEY);
    }
}
