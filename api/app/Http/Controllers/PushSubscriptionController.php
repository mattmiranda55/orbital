<?php

namespace App\Http\Controllers;

use App\Models\PushSubscription;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Request;
use Illuminate\Http\Response;

class PushSubscriptionController extends Controller
{
    public function key(): JsonResponse
    {
        return response()->json(['public_key' => env('VAPID_PUBLIC_KEY')]);
    }

    // body is the browser's PushSubscription.toJSON() plus the encoding from PushManager.supportedContentEncodings
    public function store(Request $request): Response
    {
        $validated = $request->validate([
            'endpoint' => ['required', 'url:https'],
            'keys.p256dh' => ['required', 'string'],
            'keys.auth' => ['required', 'string'],
            'content_encoding' => ['required', 'in:aes128gcm,aesgcm'],
        ]);

        PushSubscription::updateOrCreate(['endpoint' => $validated['endpoint']], [
            'public_key' => $validated['keys']['p256dh'],
            'auth_token' => $validated['keys']['auth'],
            'content_encoding' => $validated['content_encoding'],
        ]);

        return response()->noContent();
    }

    public function destroy(Request $request): Response
    {
        $validated = $request->validate(['endpoint' => ['required', 'string']]);
        PushSubscription::query()->where('endpoint', $validated['endpoint'])->delete();

        return response()->noContent();
    }
}
