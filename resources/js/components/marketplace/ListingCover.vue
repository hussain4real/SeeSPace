<script setup lang="ts">
import { ref } from 'vue';
import type { PublicListing } from '@/types/marketplace';

defineProps<{
    image?: PublicListing['media'][number];
    decorative?: boolean;
}>();

const failed = ref(false);
</script>

<template>
    <img
        v-if="image && !failed"
        :src="image.url"
        :alt="decorative ? '' : image.alt"
        :loading="decorative ? 'lazy' : 'eager'"
        class="listing-cover"
        @error="failed = true"
    />
    <slot v-else />
</template>
