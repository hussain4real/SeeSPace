<script setup lang="ts">
import { computed } from 'vue';
import type { Listing } from './model';
import { priceLabel } from './model';
defineProps<{
    listings: Listing[];
    selectedId: string | null;
    highlightedId: string | null;
}>();
const emit = defineEmits<{
    select: [id: string];
    highlight: [id: string | null];
    locate: [id: string];
}>();
const positions: Record<string, { x: number; y: number }> = {
    SS101: { x: 27, y: 33 },
    SS102: { x: 72, y: 30 },
    SS107: { x: 65, y: 70 },
    SS108: { x: 32, y: 59 },
    SS109: { x: 22, y: 79 },
    SS110: { x: 76, y: 49 },
};
function position(item: Listing, index: number) {
    return (
        positions[item.id] ?? {
            x: 18 + (index % 3) * 27,
            y: 22 + Math.floor(index / 3) * 17,
        }
    );
}
const format = computed(
    () => (item: Listing) =>
        `₦${item.price >= 1000000 ? `${(item.price / 1000000).toFixed(1)}m` : `${Math.round(item.price / 1000)}k`}`,
);
</script>
<template>
    <aside class="discovery-map" aria-label="Illustrative property map">
        <div class="map-heading">
            <h2>A different way to look.</h2>
            <p>Fictional Demo City · Illustrative positions only</p>
        </div>
        <div class="map-canvas">
            <svg
                viewBox="0 0 640 420"
                preserveAspectRatio="none"
                aria-hidden="true"
            >
                <rect width="640" height="420" fill="#e4edda" />
                <path
                    d="M0 225 Q150 155 265 240 T640 200"
                    fill="none"
                    stroke="#b7d9d5"
                    stroke-width="44"
                />
                <path
                    d="M0 225 Q150 155 265 240 T640 200"
                    fill="none"
                    stroke="#cce8e1"
                    stroke-width="25"
                />
                <path
                    d="M-20 85L660 140M75 -20L110 440M330 -20L280 440M535 -20L510 440M-20 350L660 320"
                    fill="none"
                    stroke="#fafcf4"
                    stroke-width="14"
                />
                <path
                    d="M-20 85L660 140M75 -20L110 440M330 -20L280 440M535 -20L510 440M-20 350L660 320"
                    fill="none"
                    stroke="#c2d0b8"
                    stroke-width="1"
                />
            </svg>
            <span class="map-area area-garden">Garden District</span
            ><span class="map-area area-hill">Hillview</span
            ><span class="map-area area-meadow">Meadow</span>
            <button
                :id="`map-${item.id}`"
                :data-map-listing="item.id"
                v-for="(item, index) in listings"
                :key="item.id"
                type="button"
                class="map-pin"
                :class="{
                    selected: selectedId === item.id,
                    highlighted: highlightedId === item.id,
                    'land-pin': item.kind === 'land',
                }"
                :style="{
                    left: `${position(item, index).x}%`,
                    top: `${position(item, index).y}%`,
                }"
                :aria-label="`Select ${item.title} on illustrative map, ${priceLabel(item)}`"
                :aria-pressed="selectedId === item.id"
                @click="emit('select', item.id)"
                @mouseenter="emit('highlight', item.id)"
                @mouseleave="emit('highlight', null)"
                @focus="emit('highlight', item.id)"
                @blur="emit('highlight', null)"
            >
                {{ format(item) }}<span class="sr-only">{{ item.kind }}</span>
            </button>
            <p v-if="!listings.length" class="map-empty">
                No matching sample spaces
            </p>
        </div>
        <div class="map-selection" aria-live="polite">
            <template
                v-for="item in listings.filter((row) => row.id === selectedId)"
                :key="item.id"
                ><p class="small">Selected space · {{ item.kind }}</p>
                <h3>{{ item.title }}</h3>
                <p>{{ priceLabel(item) }}</p>
                <button
                    type="button"
                    class="text-button"
                    @click="emit('locate', item.id)"
                >
                    Show selected space in list
                </button></template
            >
            <p v-if="!selectedId">
                Select a price marker or use “Show on map” on a listing. Both
                views follow the same filters.
            </p>
        </div>
        <p class="small map-disclaimer">
            Not a real map, location claim or directions service. No device
            location is used.
        </p>
    </aside>
</template>
