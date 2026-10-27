<?php

namespace App\Jobs;

use App\Models\Snapshot;
use Illuminate\Contracts\Queue\ShouldQueue;
use Illuminate\Foundation\Queue\Queueable;
use Illuminate\Support\Facades\Cache;
use Illuminate\Support\Facades\Http;
use Illuminate\Support\Str;
use RuntimeException;

class SyncStation implements ShouldQueue
{
    use Queueable;

    public int $tries = 3;

    public array $backoff = [60, 300];

    private const ISS = 4;

    public function handle(): void
    {
        $station = $this->get('space_stations/'.self::ISS.'/');
        $expedition = $station['active_expeditions'][0];

        // expedition and flight crews only change with a new expedition or a new vehicle, so each id costs one request ever
        $expeditionCrew = Cache::rememberForever("ll2.expedition.{$expedition['id']}.crew", fn () => $this->crew(
            $this->get("expeditions/{$expedition['id']}/")['crew'],
        ));
        $onBoardIds = array_column($expeditionCrew, 'id');

        $docked = collect($station['docking_location'])
            ->filter(fn (array $port) => $port['currently_docked'])
            ->map(fn (array $port) => $this->docked($port, $onBoardIds))
            ->sortBy('docked')
            ->values();

        $arrivedIds = $docked->pluck('crew')->flatten(1)->pluck('id')->all();

        // the first sync has nothing to compare against, so it announces nothing
        $previous = Snapshot::find('station');
        if ($previous) {
            $this->notifyDockings($previous->data['docked'], $docked->all());
        }

        Snapshot::put('station', [
            'expedition' => ['id' => $expedition['id'], 'name' => $expedition['name'], 'start' => $expedition['start']],
            'onboard_crew' => $station['onboard_crew'],
            'docked' => $docked->all(),
            'other_crew' => array_values(array_filter($expeditionCrew, fn (array $member) => ! in_array($member['id'], $arrivedIds, true))),
        ]);
    }

    // a vehicle moving ports shows up as one departure and one arrival
    private function notifyDockings(array $before, array $after): void
    {
        $key = fn (array $docked) => "{$docked['port']}|{$docked['vehicle']}";
        $beforeKeys = array_map($key, $before);
        $afterKeys = array_map($key, $after);

        foreach ($after as $docked) {
            if (! in_array($key($docked), $beforeKeys, true)) {
                SendPush::dispatch(
                    kind: 'docking',
                    key: "docked:{$key($docked)}|{$docked['docked']}",
                    title: "{$docked['vehicle']} docked",
                    body: "{$docked['flight']} is at {$docked['port']}.",
                    url: '/station',
                    tag: "port-{$docked['port']}",
                );
            }
        }

        foreach ($before as $docked) {
            if (! in_array($key($docked), $afterKeys, true)) {
                SendPush::dispatch(
                    kind: 'docking',
                    key: "undocked:{$key($docked)}|{$docked['docked']}",
                    title: "{$docked['vehicle']} undocked",
                    body: "Left {$docked['port']}.",
                    url: '/station',
                    tag: "port-{$docked['port']}",
                );
            }
        }
    }

    private function docked(array $port, array $onBoardIds): array
    {
        $event = $port['currently_docked'];
        $flight = $event['flight_vehicle_chaser'];

        // payload and station chasers have a different shape; fail rather than guess at it
        if (! $flight) {
            throw new RuntimeException("Unsupported docked vehicle at {$port['name']} (docking event {$event['id']})");
        }

        $spacecraft = $flight['spacecraft'];
        $crew = $spacecraft['spacecraft_config']['human_rated']
            ? Cache::rememberForever("ll2.flight.{$flight['id']}.crew", fn () => $this->crew($this->get("spacecraft_flights/{$flight['id']}/")['launch_crew']))
            : [];

        return [
            'port' => $port['name'],
            'vehicle' => $spacecraft['name'],
            'family' => $this->family($spacecraft['spacecraft_config']['name']),
            'flight' => Str::after($flight['launch']['name'], ' | '),
            'docked' => $event['docking'],
            // launch crew who are still part of the current expedition
            'crew' => array_values(array_filter($crew, fn (array $member) => in_array($member['id'], $onBoardIds, true))),
        ];
    }

    private function crew(array $members): array
    {
        return array_map(fn (array $member) => [
            'id' => $member['astronaut']['id'],
            'name' => $member['astronaut']['name'],
            'role' => $member['role']['role'],
            'agency' => $member['astronaut']['agency']['abbrev'],
        ], $members);
    }

    private function family(string $configuration): string
    {
        return match (true) {
            str_contains($configuration, 'Dragon') => 'dragon',
            str_contains($configuration, 'Soyuz') => 'soyuz',
            str_contains($configuration, 'Progress') => 'progress',
            str_contains($configuration, 'Cygnus') => 'cygnus',
            default => 'other',
        };
    }

    private function get(string $path): array
    {
        return Http::acceptJson()->timeout(90)->get(env('LL2_BASE_URL').'/'.$path)->throw()->json();
    }
}
