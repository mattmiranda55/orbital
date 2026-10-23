<?php

namespace App\Http\Controllers;

use Illuminate\Http\Request;
use Illuminate\Http\Response;
use Illuminate\Support\Facades\Http;
use Illuminate\Support\Facades\Storage;
use RuntimeException;

// fetches a remote image once, shrinks it to the requested width and keeps it as WebP in storage
class ThumbnailController extends Controller
{
    public function __invoke(Request $request): Response
    {
        $source = $request->string('u')->toString();
        $width = $request->integer('w');
        $path = 'thumbs/'.sha1("{$width}|{$source}").'.webp';
        $disk = Storage::disk('local');

        if (! $disk->exists($path)) {
            $disk->put($path, $this->resize(Http::timeout(20)->get($source)->throw()->body(), $width, $source));
        }

        // the signed URL pins source and width, so the bytes never change
        return response($disk->get($path), 200, [
            'Content-Type' => 'image/webp',
            'Cache-Control' => 'public, max-age=31536000, immutable',
        ]);
    }

    private function resize(string $bytes, int $width, string $source): string
    {
        $image = imagecreatefromstring($bytes);

        if ($image === false) {
            throw new RuntimeException("Not a readable image: {$source}");
        }

        // WebP can't encode palette images, which many PNG logos are
        imagepalettetotruecolor($image);
        $scaled = imagescale($image, min($width, imagesx($image)));
        imagesavealpha($scaled, true);

        ob_start();
        imagewebp($scaled, null, 80);

        return ob_get_clean();
    }
}
