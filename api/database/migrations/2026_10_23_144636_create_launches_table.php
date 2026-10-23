<?php

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;

return new class extends Migration
{
    public function up(): void
    {
        Schema::create('launches', function (Blueprint $table) {
            $table->uuid('id')->primary();
            $table->timestampTz('net');
            $table->timestampTz('ll2_updated_at');
            $table->boolean('in_schedule')->default(true);
            $table->jsonb('data');
            $table->timestamps();

            $table->index(['in_schedule', 'net']);
        });
    }

    public function down(): void
    {
        Schema::dropIfExists('launches');
    }
};
