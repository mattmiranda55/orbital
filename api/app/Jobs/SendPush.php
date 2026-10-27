<?php

namespace App\Jobs;

use App\Models\PushSubscription;
use Illuminate\Contracts\Queue\ShouldQueue;
use Illuminate\Foundation\Queue\Queueable;
use Illuminate\Support\Facades\DB;
use Minishlink\WebPush\Subscription;
use Minishlink\WebPush\WebPush;
use RuntimeException;

// iOS revokes subscriptions whose pushes don't show a notification, so every payload here is displayed by the service worker
class SendPush implements ShouldQueue
{
    use Queueable;

    public int $tries = 3;

    public array $backoff = [30, 120];

    // each subscription gets a $key at most once however many syncs or retries see it; a shared $tag replaces the older notification; a null $kind ignores preferences
    public function __construct(
        public ?string $kind,
        public string $key,
        public string $title,
        public string $body,
        public string $url,
        public string $tag,
        public ?int $providerId = null,
        public ?int $subscriptionId = null,
    ) {}

    public function handle(): void
    {
        $webPush = new WebPush(['VAPID' => [
            'subject' => env('VAPID_SUBJECT'),
            'publicKey' => env('VAPID_PUBLIC_KEY'),
            'privateKey' => env('VAPID_PRIVATE_KEY'),
        ]]);
        $payload = json_encode(['title' => $this->title, 'body' => $this->body, 'url' => $this->url, 'tag' => $this->tag]);

        $subscriptions = PushSubscription::query()
            ->when($this->subscriptionId, fn ($query) => $query->whereKey($this->subscriptionId))
            ->cursor()
            ->filter(fn (PushSubscription $subscription) => $this->kind === null || ($subscription->wants($this->kind, $this->providerId) && ! $subscription->isQuietNow()));
        $sending = [];

        foreach ($subscriptions as $subscription) {
            $claimed = DB::table('push_deliveries')->insertOrIgnore([
                'push_subscription_id' => $subscription->id,
                'key' => $this->key,
                'created_at' => now(),
            ]);

            if (! $claimed) {
                continue;
            }

            $sending[$subscription->endpoint] = $subscription->id;
            $webPush->queueNotification(Subscription::create([
                'endpoint' => $subscription->endpoint,
                'publicKey' => $subscription->public_key,
                'authToken' => $subscription->auth_token,
                'contentEncoding' => $subscription->content_encoding,
            ]), $payload, ['TTL' => 6 * 3600]);
        }

        $failed = [];

        foreach ($webPush->flush() as $report) {
            // 404/410: the subscription is gone (e.g. the home screen icon was deleted)
            if ($report->isSubscriptionExpired()) {
                PushSubscription::query()->where('endpoint', $report->getEndpoint())->delete();
            } elseif (! $report->isSuccess()) {
                // release the claim so the retry sends it again
                DB::table('push_deliveries')->where('push_subscription_id', $sending[$report->getEndpoint()])->where('key', $this->key)->delete();
                $failed[] = $report->getReason();
            }
        }

        if ($failed) {
            throw new RuntimeException("Web push failed for {$this->key}: ".implode('; ', $failed));
        }
    }
}
