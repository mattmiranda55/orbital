<?php

namespace App\Jobs;

use App\Models\PushSubscription;
use Illuminate\Contracts\Queue\ShouldQueue;
use Illuminate\Foundation\Queue\Queueable;
use Illuminate\Support\Facades\Log;
use Minishlink\WebPush\Subscription;
use Minishlink\WebPush\WebPush;

// iOS revokes subscriptions whose pushes don't show a notification, so every payload here is displayed by the service worker
class SendPush implements ShouldQueue
{
    use Queueable;

    public int $tries = 3;

    public array $backoff = [30, 120];

    public function __construct(public string $title, public string $body, public string $url) {}

    public function handle(): void
    {
        $webPush = new WebPush(['VAPID' => [
            'subject' => env('VAPID_SUBJECT'),
            'publicKey' => env('VAPID_PUBLIC_KEY'),
            'privateKey' => env('VAPID_PRIVATE_KEY'),
        ]]);
        $payload = json_encode(['title' => $this->title, 'body' => $this->body, 'url' => $this->url]);

        foreach (PushSubscription::query()->cursor() as $subscription) {
            $webPush->queueNotification(Subscription::create([
                'endpoint' => $subscription->endpoint,
                'publicKey' => $subscription->public_key,
                'authToken' => $subscription->auth_token,
                'contentEncoding' => $subscription->content_encoding,
            ]), $payload, ['TTL' => 6 * 3600]);
        }

        foreach ($webPush->flush() as $report) {
            // 404/410: the subscription is gone (e.g. the home screen icon was deleted)
            if ($report->isSubscriptionExpired()) {
                PushSubscription::query()->where('endpoint', $report->getEndpoint())->delete();
            } elseif (! $report->isSuccess()) {
                Log::warning('Web push failed', ['endpoint' => $report->getEndpoint(), 'reason' => $report->getReason()]);
            }
        }
    }
}
