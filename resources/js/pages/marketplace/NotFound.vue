<script setup lang="ts">
import { Head, Link } from '@inertiajs/vue3';
import { index } from '@/routes/marketplace';
</script>
<template>
    <section class="marketplace-status">
        <Head title="Listing unavailable"
            ><meta head-key="robots" name="robots" content="noindex"
        /></Head>
        <h1>Listing unavailable</h1>
        <p class="muted py-6">This listing is not available to view.</p>
        <Link :href="index()" class="primary-button"
            >Browse available listings</Link
        >
    </section>
</template>
