<?php

use App\Jobs\SyncNews;
use App\Jobs\SyncStation;
use App\Jobs\SyncTle;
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

Artisan::command('station:sync', function () {
    SyncStation::dispatchSync();
})->purpose('Pull ISS docked vehicles and crew from Launch Library 2');

Artisan::command('news:sync', function () {
    SyncNews::dispatchSync();
})->purpose('Pull the latest articles from the Spaceflight News API');

Artisan::command('tle:sync', function () {
    SyncTle::dispatchSync();
})->purpose('Pull the ISS orbital elements from CelesTrak');

// LL2 free tier is 15 requests an hour: launches take 5 (page 1 at :15/:30/:45, full sweep on the hour), station 2
Schedule::job(new SyncUpcomingLaunches(fullSweep: false))->cron('15,30,45 * * * *')->withoutOverlapping();
Schedule::job(new SyncUpcomingLaunches(fullSweep: true))->hourly()->withoutOverlapping();
Schedule::job(new SyncStation)->cron('5,35 * * * *')->withoutOverlapping();
Schedule::job(new SyncNews)->cron('10,25,40,55 * * * *')->withoutOverlapping();
// CelesTrak updates GP data about every 2 hours and blocks clients that re-download it more often
Schedule::job(new SyncTle)->cron('20 */4 * * *')->withoutOverlapping();
