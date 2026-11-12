<script setup lang="ts">
import { Link } from '@inertiajs/vue3';
import { useMarketplaceSearchFeedback } from '@/composables/useMarketplaceSearchFeedback';
import { home, login } from '@/routes';
import { index } from '@/routes/marketplace';
import '../../css/prototype.css';
import '../../css/marketplace.css';
const { announcement, captureIntent } = useMarketplaceSearchFeedback();
</script>
<template>
    <div
        class="prototype marketplace"
        @click.capture="captureIntent"
        @submit.capture="captureIntent"
    >
        <p
            id="search-status"
            class="sr-only"
            role="status"
            aria-live="polite"
            aria-atomic="true"
        >
            {{ announcement }}
        </p>
        <a href="#marketplace-content" class="skip-link">Skip to content</a>
        <header class="site-header">
            <div class="wrap header-inner">
                <Link :href="home()" class="wordmark" aria-label="SeeSpace home"
                    ><span class="brand-mark" aria-hidden="true">⌑</span
                    >SeeSpace<span class="brand-dot">.</span></Link
                >
                <nav class="marketplace-nav" aria-label="Primary">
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
        <main id="marketplace-content" class="wrap marketplace-main">
            <slot />
        </main>
        <footer class="wrap marketplace-footer">
            <span>SeeSpace · Room for your next chapter.</span
            ><span>Houses and land. Rent or buy.</span>
        </footer>
    </div>
</template>
