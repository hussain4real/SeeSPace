<script setup lang="ts">
import PhotoPeek from './PhotoPeek.vue';
import PriceDisplay from './PriceDisplay.vue';
import type { Listing } from './model';
import { usePrototype } from './usePrototype';
defineProps<{
    listing: Listing;
    selectable?: boolean;
    selected?: boolean;
    highlighted?: boolean;
}>();
const emit = defineEmits<{
    select: [id: string];
    highlight: [id: string | null];
}>();
const { go, href, filters } = usePrototype();
</script>
<template>
    <article
        :id="`space-${listing.id}`"
        :data-map-listing="listing.id"
        class="space-card"
        :class="[
            `space-${listing.kind}`,
            { 'map-selected': selected, 'map-highlighted': highlighted },
        ]"
        @mouseenter="emit('highlight', listing.id)"
        @mouseleave="emit('highlight', null)"
        @focusin="emit('highlight', listing.id)"
        @focusout="emit('highlight', null)"
    >
        <PhotoPeek :photos="listing.photos" :title="listing.title"
            ><span class="photo-label"
                >For {{ listing.purpose === 'sale' ? 'sale' : 'rent' }} ·
                {{ listing.kind }}</span
            ></PhotoPeek
        >
        <a
            :id="`space-link-${listing.id}`"
            class="card-copy"
            :href="href('detail', { ...filters, listing: listing.id })"
            @click.prevent="go('detail', { ...filters, listing: listing.id })"
        >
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
        </a>
        <div class="card-actions">
            <button
                type="button"
                :aria-label="`Enquire about ${listing.title}`"
                @click="go('enquiry', { ...filters, listing: listing.id })"
            >
                Enquire <span aria-hidden="true">↗</span></button
            ><button
                v-if="selectable"
                type="button"
                :aria-label="`Show ${listing.title} on map`"
                :aria-pressed="selected"
                @click="emit('select', listing.id)"
            >
                {{ selected ? 'Selected on map' : 'Show on map' }}</button
            ><span v-else class="small muted">View details above</span>
        </div>
    </article>
</template>
