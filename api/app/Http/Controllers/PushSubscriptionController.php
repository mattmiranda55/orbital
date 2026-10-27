<?php

namespace App\Http\Controllers;

use App\Models\PushSubscription;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Request;
use Illuminate\Http\Response;

class PushSubscriptionController extends Controller
{
    private const PREFERENCE_RULES = [
        'preferences' => ['required', 'array:reminder,liftoff,result,schedule,docking,muted_providers,quiet'],
        'preferences.reminder' => ['required', 'integer', 'in:0,10,30,60,1440'],
        'preferences.liftoff' => ['required', 'boolean'],
        'preferences.result' => ['required', 'boolean'],
        'preferences.schedule' => ['required', 'boolean'],
        'preferences.docking' => ['required', 'boolean'],
        'preferences.muted_providers' => ['present', 'array'],
        'preferences.muted_providers.*' => ['integer'],
        'preferences.quiet' => ['required', 'array:enabled,start,end'],
        'preferences.quiet.enabled' => ['required', 'boolean'],
        'preferences.quiet.start' => ['required', 'date_format:H:i'],
        'preferences.quiet.end' => ['required', 'date_format:H:i', 'different:preferences.quiet.start'],
    ];

    public function key(): JsonResponse
    {
        return response()->json(['public_key' => env('VAPID_PUBLIC_KEY')]);
    }

    // body is the browser's PushSubscription.toJSON() plus the encoding from PushManager.supportedContentEncodings; answers with the saved preferences
    public function store(Request $request): JsonResponse
    {
        $validated = $request->validate([
            'endpoint' => ['required', 'url:https'],
            'keys.p256dh' => ['required', 'string'],
            'keys.auth' => ['required', 'string'],
            'content_encoding' => ['required', 'in:aes128gcm,aesgcm'],
            'timezone' => ['required', 'timezone:all'],
        ]);

        $subscription = PushSubscription::updateOrCreate(['endpoint' => $validated['endpoint']], [
            'public_key' => $validated['keys']['p256dh'],
            'auth_token' => $validated['keys']['auth'],
            'content_encoding' => $validated['content_encoding'],
            'timezone' => $validated['timezone'],
        ]);

        return response()->json(['preferences' => $subscription->fresh()->preferences]);
    }

    public function update(Request $request): JsonResponse
    {
        $validated = $request->validate([
            'endpoint' => ['required', 'string'],
            'timezone' => ['required', 'timezone:all'],
            ...self::PREFERENCE_RULES,
        ]);

        $subscription = PushSubscription::query()->where('endpoint', $validated['endpoint'])->firstOrFail();
        $subscription->update(['preferences' => $validated['preferences'], 'timezone' => $validated['timezone']]);

        return response()->json(['preferences' => $subscription->preferences]);
    }

    public function destroy(Request $request): Response
    {
        $validated = $request->validate(['endpoint' => ['required', 'string']]);
        PushSubscription::query()->where('endpoint', $validated['endpoint'])->delete();

        return response()->noContent();
    }
}
