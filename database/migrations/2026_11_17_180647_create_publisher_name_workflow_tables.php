<?php

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;

return new class extends Migration
{
    public function up(): void
    {
        Schema::create('publisher_name_reviewers', function (Blueprint $table) {
            $table->id();
            $table->foreignId('publisher_id')->constrained()->restrictOnDelete();
            $table->foreignId('user_id')->constrained()->cascadeOnDelete();
            $table->timestamp('revoked_at')->nullable();
            $table->unique(['publisher_id', 'user_id']);
        });
        Schema::create('publisher_name_requests', function (Blueprint $table) {
            $table->id();
            $table->foreignId('publisher_id')->constrained()->restrictOnDelete();
            $table->string('proposed_name', 160);
            $table->string('status')->default('pending');
            $table->timestamp('created_at');
            $table->timestamp('decided_at')->nullable();
            $table->index(['publisher_id', 'status']);
        });
        Schema::create('publisher_audit_events', function (Blueprint $table) {
            $table->id();
            $table->foreignId('publisher_id')->constrained()->restrictOnDelete();
            // Historical actor identifier survives account closure; no contact data.
            $table->unsignedBigInteger('actor_id');
            $table->string('event');
            $table->foreignId('name_request_id')->nullable()->constrained('publisher_name_requests')->restrictOnDelete();
            $table->timestamp('created_at');
        });
    }

    public function down(): void
    {
        Schema::dropIfExists('publisher_audit_events');
        Schema::dropIfExists('publisher_name_requests');
        Schema::dropIfExists('publisher_name_reviewers');
    }
};
