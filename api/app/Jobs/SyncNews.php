<?php

namespace App\Jobs;

use App\Models\Snapshot;
use App\Services\Thumbnail;
use Illuminate\Contracts\Queue\ShouldQueue;
use Illuminate\Foundation\Queue\Queueable;
use Illuminate\Support\Arr;
use Illuminate\Support\Facades\Http;

class SyncNews implements ShouldQueue
{
    use Queueable;

    public int $tries = 3;

    public array $backoff = [60, 300];

    public function handle(): void
    {
        $articles = Http::acceptJson()
            ->timeout(30)
            ->get(env('SNAPI_BASE_URL').'/articles/?'.http_build_query(['limit' => 50]))
            ->throw()
            ->json('results');

        // image: lead card across the full width; thumb: 72 px list tile, both at 2x
        Snapshot::put('news', array_map(fn (array $article) => [
            ...Arr::only($article, ['id', 'title', 'url', 'news_site', 'summary', 'published_at', 'featured']),
            'image' => Thumbnail::url($article['image_url'], 800),
            'thumb' => Thumbnail::url($article['image_url'], 160),
            'launches' => array_column($article['launches'], 'launch_id'),
        ], $articles));
    }
}
