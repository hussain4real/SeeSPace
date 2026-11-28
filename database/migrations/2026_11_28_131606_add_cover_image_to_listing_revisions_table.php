<?php

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;

return new class extends Migration
{
    public function up(): void
    {
        Schema::table('listing_revisions', function (Blueprint $table): void {
            $table->uuid('cover_image_id')->nullable();
            $table->string('cover_image_alt', 160)->nullable();
        });
    }

    public function down(): void
    {
        Schema::table('listing_revisions', function (Blueprint $table): void {
            $table->dropColumn(['cover_image_id', 'cover_image_alt']);
        });
    }
};
