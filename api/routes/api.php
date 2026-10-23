<?php

use App\Http\Controllers\SnapshotController;
use App\Http\Controllers\UpcomingLaunchesController;
use Illuminate\Support\Facades\Route;

Route::get('launches', UpcomingLaunchesController::class)->name('launches.upcoming');
Route::get('station', SnapshotController::class)->defaults('key', 'station')->name('station');
Route::get('news', SnapshotController::class)->defaults('key', 'news')->name('news');
Route::get('tle', SnapshotController::class)->defaults('key', 'tle')->name('tle');
