<script setup lang="ts">
import { computed } from 'vue';
import { photos, priceLabel } from './model';
import type { Purpose } from './model';
import { usePrototype } from './usePrototype';
const { listings, isPublic } = usePrototype();
const emit = defineEmits<{
    explore: [area: string, purpose: Purpose, kind: 'all' | 'land'];
}>();
const neighbourhoods = computed(() =>
    [
        {
            area: 'Garden District',
            title: 'A little green. A little breathing room.',
            description:
                'Courtyard homes and a garden plot, in our fictional neighbourhood collection.',
            purpose: 'rent' as const,
            kind: 'all' as const,
            photo: photos.courtyard,
            tone: 'homes',
        },
        {
            area: 'Hillview',
            title: 'Room for the whole household.',
            description: 'Explore the sample family-house collection.',
            purpose: 'sale' as const,
            kind: 'all' as const,
            photo: photos.family,
            tone: 'homes',
        },
        {
            area: 'Meadow',
            title: 'Start with a possibility.',
            description:
                'A fictional corner of Demo City for your land search.',
            purpose: 'sale' as const,
            kind: 'land' as const,
            photo: photos.land,
            tone: 'land',
        },
    ].map((area) => {
        const matches = listings.value.filter(
            (item) =>
                isPublic(item) &&
                item.area === area.area &&
                item.purpose === area.purpose,
        );
        return {
            ...area,
            count: matches.length,
            lowest: matches.toSorted((a, b) => a.price - b.price)[0],
        };
    }),
);
</script>
<template>
    <section class="wrap neighbourhood-discovery">
        <div class="section-heading">
            <h2>Find your kind of neighbourhood.</h2>
            <p class="small muted">
                A fictional Demo City guide.<br />Facts below describe sample
                listings only.
            </p>
        </div>
        <div class="neighbourhood-grid">
            <article
                v-for="area in neighbourhoods"
                :key="area.area"
                class="neighbourhood-card"
                :class="`neighbourhood-${area.tone}`"
            >
                <img
                    :src="area.photo"
                    alt=""
                    loading="lazy"
                    decoding="async"
                    width="1536"
                    height="1024"
                />
                <div class="neighbourhood-copy">
                    <p class="neighbourhood-name">{{ area.area }}</p>
                    <h3>{{ area.title }}</h3>
                    <p>{{ area.description }}</p>
                    <dl>
                        <div>
                            <dt>Sample spaces</dt>
                            <dd>{{ area.count }} for {{ area.purpose }}</dd>
                        </div>
                        <div v-if="area.lowest">
                            <dt>From</dt>
                            <dd>{{ priceLabel(area.lowest) }}</dd>
                        </div>
                    </dl>
                    <button
                        type="button"
                        @click="
                            emit('explore', area.area, area.purpose, area.kind)
                        "
                    >
                        Explore {{ area.area }}
                        <span aria-hidden="true">↗</span>
                    </button>
                </div>
            </article>
        </div>
    </section>
</template>
