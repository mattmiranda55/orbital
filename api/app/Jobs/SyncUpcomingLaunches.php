<?php

namespace App\Jobs;

use App\Http\Controllers\UpcomingLaunchesController;
use App\Models\Launch;
use App\Services\Ll2\TrimLaunch;
use Carbon\CarbonInterface;
use Illuminate\Contracts\Queue\ShouldQueue;
use Illuminate\Foundation\Queue\Queueable;
use Illuminate\Support\Carbon;
use Illuminate\Support\Facades\Cache;
use Illuminate\Support\Facades\Http;
use RuntimeException;
use Throwable;

class SyncUpcomingLaunches implements ShouldQueue
{
    use Queueable;

    public int $tries = 3;

    public array $backoff = [60, 300];

    private const WATCHED = ['net' => 'net', 'net_precision' => 'net_precision', 'status' => 'status.name'];

    // LL2 nudges far-future NETs constantly; only timing changes inside this window are worth a notification
    private const TIMING_ALERT_DAYS = 14;

    private const RESULTS = ['Success' => 'Launch successful.', 'Failure' => 'Launch failed.', 'Partial Failure' => 'Launch was a partial failure.'];

    // page 1 alone can't tell which launches left the schedule, so only a full sweep marks the rest as gone
    public function __construct(public bool $fullSweep) {}

    public function handle(TrimLaunch $trim): void
    {
        $url = env('LL2_BASE_URL').'/launches/upcoming/?'.http_build_query([
            'mode' => 'detailed',
            'limit' => 100,
            'lsp__id' => env('LL2_PROVIDER_IDS'),
        ]);
        $seen = [];

        do {
            // pass whole URLs only: a Guzzle `query` option, even an empty one, replaces the URL's own query string
            $page = Http::acceptJson()->timeout(90)->get($url)->throw()->json();
            $this->assertDetailed($page['results']);
            $known = Launch::query()->findMany(array_column($page['results'], 'id'))->keyBy('id');

            foreach ($page['results'] as $launch) {
                try {
                    $trimmed = $trim($launch);
                } catch (Throwable $e) {
                    throw new RuntimeException("Could not trim LL2 launch {$launch['id']} ({$launch['name']}): {$e->getMessage()}", previous: $e);
                }
                $existing = $known->get($launch['id']);

                if ($existing && ! $existing->ll2_updated_at->equalTo(Carbon::parse($launch['last_updated']))) {
                    $this->notify($trimmed, $this->recordChanges($existing, $trimmed));
                }

                Launch::updateOrCreate(['id' => $launch['id']], [
                    'net' => $launch['net'],
                    'll2_updated_at' => $launch['last_updated'],
                    'in_schedule' => true,
                    'data' => $trimmed,
                ]);
                $seen[] = $launch['id'];
            }

            $url = $page['next'];
        } while ($this->fullSweep && $url);

        if ($this->fullSweep) {
            Launch::query()->whereNotIn('id', $seen)->update(['in_schedule' => false]);
        }

        Cache::forget(UpcomingLaunchesController::CACHE_KEY);
    }

    // guards the trimmer: normal-mode launches lack launcher_stage, timeline etc
    private function assertDetailed(array $launches): void
    {
        $other = array_filter($launches, fn (array $launch) => $launch['response_mode'] !== 'detailed');

        if ($other) {
            $ids = implode(', ', array_map(fn (array $launch) => "{$launch['id']} ({$launch['response_mode']})", $other));

            throw new RuntimeException('LL2 returned launches that are not in detailed mode: '.$ids);
        }
    }

    // returns field => [old, new] for what changed
    private function recordChanges(Launch $launch, array $trimmed): array
    {
        $changes = [];

        foreach (self::WATCHED as $field => $path) {
            $old = data_get($launch->data, $path);
            $new = data_get($trimmed, $path);

            if ($old !== $new) {
                $launch->launchChanges()->create(['field' => $field, 'old_value' => $old, 'new_value' => $new]);
                $changes[$field] = [$old, $new];
            }
        }

        return $changes;
    }

    // relative wording ("slipped 2 hours") so the text reads right in every time zone
    private function notify(array $trimmed, array $changes): void
    {
        $id = $trimmed['id'];
        $status = $trimmed['status']['abbrev'];
        $push = fn (string $kind, string $key, string $body) => SendPush::dispatch(
            kind: $kind,
            key: "{$id}:{$key}",
            title: $trimmed['name'],
            body: $body,
            url: "/launch/{$id}",
            tag: "launch-{$id}",
            providerId: $trimmed['provider']['id'],
        );

        // LL2 also snaps the NET to the real liftoff time here, which isn't a slip worth announcing
        if (isset($changes['status']) && $status === 'In Flight') {
            $push('liftoff', 'liftoff', "Liftoff! {$trimmed['rocket']} is on its way.");

            return;
        }

        if (isset($changes['status']) && isset(self::RESULTS[$status])) {
            $push('result', "result:{$status}", self::RESULTS[$status]);

            return;
        }

        $net = Carbon::parse($trimmed['net']);
        $parts = [];

        if (isset($changes['status'])) {
            $parts[] = "Status: {$changes['status'][1]}.";
        }

        if (! $net->isAfter(now()->addDays(self::TIMING_ALERT_DAYS))) {
            if (isset($changes['net'])) {
                $old = Carbon::parse($changes['net'][0]);
                $shift = $old->diffForHumans($net, ['syntax' => CarbonInterface::DIFF_ABSOLUTE, 'parts' => 2]);
                $parts[] = $net->isAfter($old) ? "Slipped {$shift}." : "Moved {$shift} earlier.";
            } elseif (isset($changes['net_precision'])) {
                $parts[] = "Timing now accurate to the {$changes['net_precision'][1]}.";
            }
        }

        if ($parts) {
            $push('schedule', "schedule:{$status}|{$trimmed['net']}|{$trimmed['net_precision']}", implode(' ', $parts));
        }
    }
}
