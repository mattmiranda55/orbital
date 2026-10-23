<?php

namespace App\Services;

use Illuminate\Support\Facades\URL;

class Thumbnail
{
    // signed so the proxy only ever fetches images our own syncs chose; relative so it works behind any host
    public static function url(?string $source, int $width): ?string
    {
        if ($source === null) {
            return null;
        }

        return URL::signedRoute('thumb', ['u' => $source, 'w' => $width], absolute: false);
    }
}
