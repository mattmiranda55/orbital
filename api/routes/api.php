<?php

use App\Http\Controllers\UpcomingLaunchesController;
use Illuminate\Support\Facades\Route;

Route::get('launches', UpcomingLaunchesController::class)->name('launches.upcoming');
