<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Attributes\Fillable;
use Illuminate\Database\Eloquent\Model;

// one browser's web push subscription; each one gets every launch and docking notification
#[Fillable(['endpoint', 'public_key', 'auth_token', 'content_encoding'])]
class PushSubscription extends Model
{
}
