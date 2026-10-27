<?php

use App\Jobs\SyncNews;
use App\Jobs\SyncStation;
use App\Jobs\SyncTle;
use App\Jobs\SyncUpcomingLaunches;
use App\Jobs\SendLaunchReminders;
use App\Jobs\SendPush;
use Illuminate\Foundation\Inspiring;
use Illuminate\Support\Facades\Artisan;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\Schedule;
use Illuminate\Support\Facades\Storage;
use Minishlink\WebPush\VAPID;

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

Artisan::command('push:vapid', function () {
    $keys = VAPID::createVapidKeys();
    $this->line("VAPID_PUBLIC_KEY={$keys['publicKey']}");
    $this->line("VAPID_PRIVATE_KEY={$keys['privateKey']}");
})->purpose('Generate a VAPID key pair for web push; paste both lines into .env');

Artisan::command('thumbs:prune {--days=60}', function () {
    $disk = Storage::disk('local');
    $cutoff = now()->subDays((int) $this->option('days'))->getTimestamp();
    $old = array_filter($disk->files('thumbs'), fn (string $path) => $disk->lastModified($path) < $cutoff);
    $disk->delete($old);
    $this->info('Deleted '.count($old).' cached thumbnails');
})->purpose('Delete cached thumbnails older than --days; anything still linked is re-fetched on its next request');

Artisan::command('push:test', function () {
    SendPush::dispatchSync(
        kind: null,
        key: 'test:'.now()->timestamp,
        title: 'Orbital',
        body: 'Test notification from the launch tracker.',
        url: '/tabs/launches',
        tag: 'test',
    );
})->purpose('Send a test notification to every subscribed device');

// LL2 free tier is 15 requests an hour: page 1 every 15 min, station 2, and the ~4-page full sweep only every 6 hours so retries still fit
Schedule::job(new SyncUpcomingLaunches(fullSweep: false))->everyFifteenMinutes()->withoutOverlapping();
Schedule::job(new SyncUpcomingLaunches(fullSweep: true))->cron('7 */6 * * *')->withoutOverlapping();
Schedule::job(new SyncStation)->cron('5,35 * * * *')->withoutOverlapping();
Schedule::job(new SyncNews)->cron('10,25,40,55 * * * *')->withoutOverlapping();
// CelesTrak updates GP data about every 2 hours and blocks clients that re-download it more often
Schedule::job(new SyncTle)->cron('20 */4 * * *')->withoutOverlapping();
Schedule::command('thumbs:prune')->dailyAt('04:30');
Schedule::job(new SendLaunchReminders)->everyMinute()->withoutOverlapping();
Schedule::call(fn () => DB::table('push_deliveries')->where('created_at', '<', now()->subDays(60))->delete())->dailyAt('04:40');
