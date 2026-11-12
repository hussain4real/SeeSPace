<script setup lang="ts">
import PriceDisplay from './PriceDisplay.vue';
import type { Listing } from './model';
import { usePrototype } from './usePrototype';
defineProps<{ listing: Listing }>();
const { go, href, filters } = usePrototype();
</script>
<template>
    <article class="space-card">
        <a
            :href="href('detail', { ...filters, listing: listing.id })"
            @click.prevent="go('detail', { ...filters, listing: listing.id })"
        >
            <div class="card-photo">
                <img
                    v-if="listing.photos[0]"
                    :src="listing.photos[0]"
                    :alt="`Illustrative ${listing.kind} exterior`"
                    loading="lazy"
                    width="1536"
                    height="1024"
                /><span class="photo-label"
                    >For {{ listing.purpose === 'sale' ? 'sale' : 'rent' }} ·
                    {{ listing.kind }}</span
                >
            </div>
            <div class="card-copy">
                <p class="price">
                    <PriceDisplay
                        :price="listing.price"
                        :purpose="listing.purpose"
                    />
                </p>
                <h3>{{ listing.title }}</h3>
                <p class="muted">{{ listing.area }}, Demo City</p>
                <p class="card-facts">
                    <template v-if="listing.kind === 'house'"
                        >{{ listing.beds }} beds <span>·</span>
                        {{ listing.baths }} baths <span>·</span></template
                    >{{ listing.size }} m²
                </p>
            </div>
        </a>
    </article>
</template>
