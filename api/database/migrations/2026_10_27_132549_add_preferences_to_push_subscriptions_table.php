<?php

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;

return new class extends Migration
{
    public function up(): void
    {
        Schema::table('push_subscriptions', function (Blueprint $table) {
            // reminder is minutes before NET (0 = off); muted_providers are LL2 provider ids; quiet times are H:i in the device's timezone
            $table->jsonb('preferences')->default(json_encode([
                'reminder' => 0,
                'liftoff' => true,
                'result' => true,
                'schedule' => true,
                'docking' => true,
                'muted_providers' => [],
                'quiet' => ['enabled' => false, 'start' => '22:00', 'end' => '07:00'],
            ]));
            $table->string('timezone')->default('UTC');
        });
    }

    public function down(): void
    {
        Schema::table('push_subscriptions', function (Blueprint $table) {
            $table->dropColumn(['preferences', 'timezone']);
        });
    }
};
