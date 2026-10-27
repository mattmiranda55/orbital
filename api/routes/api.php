<?php

use App\Http\Controllers\LaunchHistoryController;
use App\Http\Controllers\PushSubscriptionController;
use App\Http\Controllers\SnapshotController;
use App\Http\Controllers\ThumbnailController;
use App\Http\Controllers\UpcomingLaunchesController;
use Illuminate\Support\Facades\Route;

Route::get('launches', UpcomingLaunchesController::class)->name('launches.upcoming');
Route::get('launches/history', LaunchHistoryController::class)->name('launches.history');
Route::get('station', SnapshotController::class)->defaults('key', 'station')->name('station');
Route::get('news', SnapshotController::class)->defaults('key', 'news')->name('news');
Route::get('tle', SnapshotController::class)->defaults('key', 'tle')->name('tle');
Route::get('thumb', ThumbnailController::class)->middleware('signed:relative')->name('thumb');

Route::get('push/key', [PushSubscriptionController::class, 'key'])->name('push.key');
Route::post('push/subscriptions', [PushSubscriptionController::class, 'store'])->middleware('throttle:10,1')->name('push.subscribe');
Route::patch('push/subscriptions', [PushSubscriptionController::class, 'update'])->middleware('throttle:30,1')->name('push.preferences');
Route::delete('push/subscriptions', [PushSubscriptionController::class, 'destroy'])->middleware('throttle:10,1')->name('push.unsubscribe');
