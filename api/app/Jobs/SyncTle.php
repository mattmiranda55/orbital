<?php

namespace App\Jobs;

use App\Models\Snapshot;
use Illuminate\Contracts\Queue\ShouldQueue;
use Illuminate\Foundation\Queue\Queueable;
use Illuminate\Support\Arr;
use Illuminate\Support\Facades\Http;

class SyncTle implements ShouldQueue
{
    use Queueable;

    public int $tries = 3;

    public array $backoff = [600, 1800];

    private const ISS = 25544;

    // the OMM fields satellite.js json2satrec reads; the app propagates the position itself
    private const ELEMENTS = [
        'OBJECT_NAME', 'OBJECT_ID', 'EPOCH', 'MEAN_MOTION', 'ECCENTRICITY', 'INCLINATION', 'RA_OF_ASC_NODE',
        'ARG_OF_PERICENTER', 'MEAN_ANOMALY', 'NORAD_CAT_ID', 'ELEMENT_SET_NO', 'REV_AT_EPOCH', 'BSTAR',
        'MEAN_MOTION_DOT', 'MEAN_MOTION_DDOT',
    ];

    public function handle(): void
    {
        $elements = Http::acceptJson()
            ->timeout(30)
            ->get(env('CELESTRAK_GP_URL').'?'.http_build_query(['CATNR' => self::ISS, 'FORMAT' => 'json']))
            ->throw()
            ->json();

        Snapshot::put('tle', Arr::only($elements[0], self::ELEMENTS));
    }
}
