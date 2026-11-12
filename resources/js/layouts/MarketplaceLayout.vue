<script setup lang="ts">
import { Link } from '@inertiajs/vue3';
import { login } from '@/routes';
import { index } from '@/routes/marketplace';
import '../../css/prototype.css';
</script>
<template>
    <div class="prototype">
        <a href="#marketplace-content" class="skip-link">Skip to content</a>
        <header class="site-header">
            <div class="wrap header-inner">
                <Link :href="index()" class="wordmark"
                    ><span class="brand-mark" aria-hidden="true">⌑</span
                    >SeeSpace<span class="brand-dot">.</span></Link
                >
                <nav class="flex items-center gap-5" aria-label="Primary">
                    <Link :href="index({ query: { purpose: 'rent' } })"
                        >Rent</Link
                    >
                    <Link :href="index({ query: { purpose: 'sale' } })"
                        >Buy</Link
                    >
                    <Link :href="login()">Sign in</Link>
                </nav>
            </div>
        </header>
        <main id="marketplace-content" class="wrap py-12"><slot /></main>
        <footer class="wrap border-t py-8 text-sm">
            SeeSpace · Room for your next chapter.
        </footer>
    </div>
</template>
