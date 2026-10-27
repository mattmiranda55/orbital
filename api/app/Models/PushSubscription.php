<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Attributes\Fillable;
use Illuminate\Database\Eloquent\Model;

// one browser's web push subscription and what it wants to hear about
#[Fillable(['endpoint', 'public_key', 'auth_token', 'content_encoding', 'preferences', 'timezone'])]
class PushSubscription extends Model
{
    public function wants(string $kind, ?int $providerId): bool
    {
        $preferences = $this->preferences;
        $enabled = $kind === 'reminder' ? $preferences['reminder'] > 0 : $preferences[$kind];

        return $enabled && ! in_array($providerId, $preferences['muted_providers'], true);
    }

    // quiet hours can wrap midnight, e.g. 22:00 to 07:00
    public function isQuietNow(): bool
    {
        $quiet = $this->preferences['quiet'];

        if (! $quiet['enabled']) {
            return false;
        }

        $time = now($this->timezone)->format('H:i');

        return $quiet['start'] < $quiet['end']
            ? $time >= $quiet['start'] && $time < $quiet['end']
            : $time >= $quiet['start'] || $time < $quiet['end'];
    }

    protected function casts(): array
    {
        return [
            'preferences' => 'array',
        ];
    }
}
