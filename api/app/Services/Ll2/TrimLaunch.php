<?php

namespace App\Services\Ll2;

use App\Services\Thumbnail;
use Carbon\CarbonInterval;
use Illuminate\Support\Arr;
use Illuminate\Support\Str;

class TrimLaunch
{
    public function __invoke(array $launch): array
    {
        $configuration = $launch['rocket']['configuration'];
        $pad = $launch['pad'];
        $mission = $launch['mission'];

        return [
            'id' => $launch['id'],
            'name' => $this->withoutRocket($launch['name']),
            'provider' => [
                ...Arr::only($launch['launch_service_provider'], ['id', 'name', 'abbrev']),
                // social_logo is the square avatar mark (SpaceX X, Blue Origin feather); the wide wordmark logo is unreadable at tile size
                'logo' => Thumbnail::url(data_get($launch, 'launch_service_provider.social_logo.image_url'), 96),
            ],
            'rocket' => $configuration['full_name'],
            'status' => $this->status($launch['status']),
            'net' => $launch['net'],
            // null on far-future launches like Artemis VI; the app shows those month-only
            'net_precision' => data_get($launch, 'net_precision.name'),
            'window_start' => $launch['window_start'],
            'window_end' => $launch['window_end'],
            'image' => data_get($launch, 'image.thumbnail_url'),
            'pad' => [
                'name' => $pad['name'],
                'location' => $pad['location']['name'],
                'tz' => $pad['location']['timezone_name'],
                'lat' => $pad['latitude'],
                'lon' => $pad['longitude'],
                'map_url' => $pad['map_url'],
            ],
            'mission' => $mission ? [
                'type' => $mission['type'],
                'orbit' => $mission['orbit'] ? Arr::only($mission['orbit'], ['name', 'abbrev']) : null,
                'description' => $mission['description'],
            ] : null,
            'configuration' => Arr::only($configuration, [
                'full_name', 'description', 'length', 'diameter', 'leo_capacity', 'gto_capacity', 'launch_cost',
                'successful_launches', 'failed_launches', 'successful_landings', 'attempted_landings',
            ]),
            'booster' => $this->booster($launch['rocket']['launcher_stage']),
            'probability' => $launch['probability'],
            'weather_concerns' => $launch['weather_concerns'],
            'webcast_live' => $launch['webcast_live'],
            'vid_urls' => array_map(fn (array $video) => Arr::only($video, ['title', 'publisher', 'source', 'url', 'start_time', 'live']), $launch['vid_urls']),
            'info_urls' => array_map(fn (array $link) => Arr::only($link, ['title', 'source', 'url']), $launch['info_urls']),
            'timeline' => array_map(fn (array $step) => [
                'relative_time' => $step['relative_time'],
                'type' => Arr::only($step['type'], ['abbrev', 'description']),
            ], $launch['timeline']),
            'updates' => array_map(fn (array $update) => Arr::only($update, ['comment', 'created_on', 'info_url']), $launch['updates']),
            'stats' => [
                'agency_launch_attempt_count_year' => $launch['agency_launch_attempt_count_year'],
                'pad_launch_attempt_count' => $launch['pad_launch_attempt_count'],
                'pad_turnaround' => $this->humanize($launch['pad_turnaround']),
            ],
            'flightclub_url' => $launch['flightclub_url'],
            'last_updated' => $launch['last_updated'],
        ];
    }

    // "Falcon 9 Block 5 | Starlink Group 15-16" -> "Starlink Group 15-16"
    private function withoutRocket(string $name): string
    {
        return Str::after($name, ' | ');
    }

    // LL2 status ids -> the app's four status colours; an unknown id throws so new statuses get noticed
    private function status(array $status): array
    {
        $key = match ($status['id']) {
            1, 3, 6 => 'go',
            2 => 'tbd',
            8 => 'tbc',
            4, 5, 7 => 'hold',
        };

        return ['key' => $key, 'name' => $status['name'], 'abbrev' => $status['abbrev']];
    }

    private function booster(array $stages): ?array
    {
        $core = collect($stages)->firstWhere('type', 'Core');

        if (! $core || ! $core['launcher']) {
            return null;
        }

        $landing = $core['landing'];

        return [
            'serial_number' => $core['launcher']['serial_number'],
            'launcher_flight_number' => $core['launcher_flight_number'],
            'reused' => $core['reused'],
            'turn_around_time' => $this->humanize($core['turn_around_time']),
            'previous_flight' => $core['previous_flight'] ? $this->withoutRocket($core['previous_flight']['name']) : null,
            'landing' => $landing && $landing['landing_location'] ? [
                'attempt' => $landing['attempt'],
                'location' => $landing['landing_location']['name'],
                'abbrev' => $landing['landing_location']['abbrev'],
                'type' => $landing['type']['abbrev'],
                'downrange_distance' => $landing['downrange_distance'],
                'description' => $landing['description'],
            ] : null,
        ];
    }

    private function humanize(?string $duration): ?string
    {
        if ($duration === null) {
            return null;
        }

        return CarbonInterval::make($duration)->cascade()->forHumans(['parts' => 2]);
    }
}
