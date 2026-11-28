<script setup lang="ts">
import {
    discoveryHistoryStatus,
    refreshDiscoveryHistory,
} from '@/lib/listingHistory';
</script>

<template>
    <div role="status">
        <p v-if="discoveryHistoryStatus === 'refreshing'">
            Refreshing listings…
        </p>
        <template v-else>
            <p>Couldn’t refresh listings.</p>
            <button
                type="button"
                class="text-button"
                @click="refreshDiscoveryHistory"
            >
                Try again
            </button>
        </template>
    </div>
</template>
