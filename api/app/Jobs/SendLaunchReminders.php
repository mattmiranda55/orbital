<?php

namespace App\Jobs;

use App\Models\Launch;
use App\Models\PushSubscription;
use Carbon\CarbonInterface;
use Illuminate\Contracts\Queue\ShouldQueue;
use Illuminate\Foundation\Queue\Queueable;
use Illuminate\Support\Carbon;
use Illuminate\Support\Facades\DB;

class SendLaunchReminders implements ShouldQueue
{
    use Queueable;

    // a reminder is only worth sending when LL2 has the time to the minute and the launch is still on
    private const PRECISE = ['Second', 'Minute'];

    private const ON = ['Go', 'TBC'];

    public function handle(): void
    {
        $subscriptions = PushSubscription::query()->get()
            ->filter(fn (PushSubscription $subscription) => $subscription->preferences['reminder'] > 0 && ! $subscription->isQuietNow());

        if ($subscriptions->isEmpty()) {
            return;
        }

        $launches = Launch::query()
            ->where('in_schedule', true)
            ->whereBetween('net', [now(), now()->addMinutes($subscriptions->max(fn (PushSubscription $subscription) => $subscription->preferences['reminder']))])
            ->get()
            ->filter(fn (Launch $launch) => in_array($launch->data['net_precision'], self::PRECISE, true) && in_array($launch->data['status']['abbrev'], self::ON, true));

        foreach ($subscriptions as $subscription) {
            foreach ($launches as $launch) {
                $data = $launch->data;
                // keyed on the NET so a slipped launch gets a fresh reminder
                $key = "{$launch->id}:reminder:{$data['net']}";

                if ($launch->net->isAfter(now()->addMinutes($subscription->preferences['reminder']))
                    || ! $subscription->wants('reminder', $data['provider']['id'])
                    || DB::table('push_deliveries')->where('push_subscription_id', $subscription->id)->where('key', $key)->exists()) {
                    continue;
                }

                $in = now()->diffForHumans(Carbon::parse($data['net']), ['syntax' => CarbonInterface::DIFF_ABSOLUTE, 'parts' => 2]);

                SendPush::dispatch(
                    kind: 'reminder',
                    key: $key,
                    title: $data['name'],
                    body: "{$data['rocket']} launches in {$in}.",
                    url: "/launch/{$launch->id}",
                    tag: "launch-{$launch->id}",
                    providerId: $data['provider']['id'],
                    subscriptionId: $subscription->id,
                );
            }
        }
    }
}
