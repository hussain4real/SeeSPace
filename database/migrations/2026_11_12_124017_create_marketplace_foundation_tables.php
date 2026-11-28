<?php

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;

return new class extends Migration
{
    public function up(): void
    {
        Schema::create('publishers', function (Blueprint $table): void {
            $table->id();
            $table->foreignId('user_id')->nullable()->unique()->constrained()->nullOnDelete();
            $table->timestamp('approved_at')->nullable();
            $table->timestamp('revoked_at')->nullable();
            $table->timestamps();
        });
        Schema::create('property_assets', function (Blueprint $table): void {
            $table->id();
            $table->foreignId('publisher_id')->constrained()->restrictOnDelete();
            $table->enum('category', ['house', 'land']);
            $table->text('private_address')->nullable();
            $table->timestamps();
        });
        Schema::create('agent_mandates', function (Blueprint $table): void {
            $table->id();
            $table->foreignId('property_asset_id')->constrained()->restrictOnDelete();
            $table->foreignId('publisher_id')->constrained()->restrictOnDelete();
            $table->boolean('can_edit')->default(false);
            $table->boolean('can_withdraw')->default(false);
            $table->timestamp('starts_at');
            $table->timestamp('expires_at');
            $table->timestamp('revoked_at')->nullable();
            $table->timestamps();
            $table->index(['property_asset_id', 'publisher_id']);
        });
        Schema::create('listings', function (Blueprint $table): void {
            $table->id();
            $table->uuid('public_id')->unique();
            $table->foreignId('property_asset_id')->constrained()->restrictOnDelete();
            $table->timestamp('withdrawn_at')->nullable();
            $table->timestamp('suspended_at')->nullable();
            $table->timestamps();
        });
        Schema::create('listing_revisions', function (Blueprint $table): void {
            $table->id();
            $table->foreignId('listing_id')->constrained()->restrictOnDelete();
            $table->foreignId('submitted_by')->nullable()->constrained('users')->nullOnDelete();
            $table->string('title', 160);
            $table->text('description');
            $table->enum('purpose', ['rent', 'sale']);
            $table->enum('category', ['house', 'land']);
            $table->string('city', 100);
            $table->string('area', 100);
            $table->unsignedBigInteger('price_units');
            $table->string('currency', 3);
            $table->string('rental_period', 32)->nullable();
            $table->unsignedSmallInteger('bedrooms')->nullable();
            $table->unsignedSmallInteger('bathrooms')->nullable();
            $table->decimal('size', 12, 2)->nullable();
            $table->string('size_unit', 32)->nullable();
            $table->timestamp('approved_at')->nullable();
            $table->timestamp('created_at');
            $table->index(['approved_at', 'id']);
        });
        Schema::table('listings', function (Blueprint $table): void {
            $table->foreignId('public_revision_id')->nullable()->constrained('listing_revisions')->restrictOnDelete();
        });
    }

    public function down(): void
    {
        Schema::table('listings', function (Blueprint $table): void {
            $table->dropConstrainedForeignId('public_revision_id');
        });
        Schema::dropIfExists('listing_revisions');
        Schema::dropIfExists('listings');
        Schema::dropIfExists('agent_mandates');
        Schema::dropIfExists('property_assets');
        Schema::dropIfExists('publishers');
    }
};
