<script setup lang="ts">
import { Link } from '@inertiajs/vue3';
import { ImageOff } from '@lucide/vue';
import type { PublicListing } from '@/types/marketplace';
import ListingCover from './ListingCover.vue';
import ListingLink from './ListingLink.vue';
defineProps<{ listing: PublicListing }>();
</script>
<template>
    <article
        class="space-card public-card"
        :class="`space-${listing.category}`"
    >
        <div class="public-media" :class="`media-${listing.category}`">
            <span class="listing-purpose"
                >{{ listing.category === 'house' ? 'House' : 'Land' }} for
                {{ listing.purpose === 'sale' ? 'sale' : 'rent' }}</span
            >
            <ListingCover
                :key="listing.media[0]?.url"
                :image="listing.media[0]"
                decorative
            >
                <div class="media-unavailable">
                    <ImageOff :size="24" aria-hidden="true" />
                    <span>Photos not available</span>
                </div>
            </ListingCover>
        </div>
        <div class="public-card-content">
            <p class="public-price">
                {{ listing.price.currency }} {{ listing.price.amount
                }}<span v-if="listing.price.rental_period">
                    per {{ listing.price.rental_period }}</span
                ><span v-else> total</span>
            </p>
            <h2>
                <Link :href="listing.url">{{ listing.title }}</Link>
            </h2>
            <p class="muted">{{ listing.area }}, {{ listing.city }}</p>
            <p
                v-if="listing.publisher_display_name"
                class="muted public-publisher"
            >
                Listed by {{ listing.publisher_display_name }}
            </p>
            <ul class="public-facts" aria-label="Property features">
                <template v-if="listing.category === 'house'"
                    ><li v-if="listing.bedrooms !== null">
                        {{ listing.bedrooms }} beds
                    </li>
                    <li v-if="listing.bathrooms !== null">
                        {{ listing.bathrooms }} baths
                    </li></template
                >
                <li v-if="listing.size">
                    {{ listing.size }} {{ listing.size_unit }}
                </li>
            </ul>
            <div class="public-card-actions">
                <Link :href="listing.url" :aria-label="`View ${listing.title}`"
                    >View space <span aria-hidden="true">↗</span></Link
                ><ListingLink :url="listing.url" :title="listing.title" />
            </div>
        </div>
    </article>
</template>
