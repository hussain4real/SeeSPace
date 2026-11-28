<script setup lang="ts">
import { Head, Link } from '@inertiajs/vue3';
import { index } from '@/routes/marketplace';
defineProps<{ filterErrors: string[] }>();
</script>
<template>
    <section class="marketplace-status">
        <Head title="Check your search"
            ><meta head-key="robots" name="robots" content="noindex"
        /></Head>
        <h1>Check your search</h1>
        <ul class="list-disc space-y-3 py-6 pl-6">
            <li v-for="error in filterErrors" :key="error">{{ error }}</li>
        </ul>
        <Link :href="index()" class="primary-button">Start a new search</Link>
    </section>
</template>
