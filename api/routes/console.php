<?php

use App\Jobs\SyncUpcomingLaunches;
use Illuminate\Foundation\Inspiring;
use Illuminate\Support\Facades\Artisan;
use Illuminate\Support\Facades\Schedule;

Artisan::command('inspire', function () {
    $this->comment(Inspiring::quote());
})->purpose('Display an inspiring quote');

Artisan::command('launches:sync {--full : Fetch every page and drop launches that left the schedule}', function () {
    SyncUpcomingLaunches::dispatchSync((bool) $this->option('full'));
})->purpose('Pull upcoming launches from Launch Library 2');

// page 1 (soonest 100) at :15/:30/:45, full sweep on the hour: 5 of LL2's 15 free requests an hour
Schedule::job(new SyncUpcomingLaunches(fullSweep: false))->cron('15,30,45 * * * *')->withoutOverlapping();
Schedule::job(new SyncUpcomingLaunches(fullSweep: true))->hourly()->withoutOverlapping();
