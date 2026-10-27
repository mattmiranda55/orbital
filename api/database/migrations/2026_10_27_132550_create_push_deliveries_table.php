<?php

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;

return new class extends Migration
{
    public function up(): void
    {
        Schema::create('push_deliveries', function (Blueprint $table) {
            $table->foreignId('push_subscription_id')->constrained()->cascadeOnDelete();
            $table->string('key');
            $table->timestamp('created_at');
            $table->primary(['push_subscription_id', 'key']);
        });
    }

    public function down(): void
    {
        Schema::dropIfExists('push_deliveries');
    }
};
