<?php

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;

return new class extends Migration
{
    public function up(): void
    {
        Schema::create('launch_changes', function (Blueprint $table) {
            $table->id();
            $table->foreignUuid('launch_id')->constrained()->cascadeOnDelete();
            $table->string('field');
            $table->string('old_value')->nullable();
            $table->string('new_value')->nullable();
            $table->timestamps();

            $table->index(['launch_id', 'created_at']);
        });
    }

    public function down(): void
    {
        Schema::dropIfExists('launch_changes');
    }
};
