<script setup lang="ts">
import { nextTick, ref } from 'vue';
const props = defineProps<{ url: string; title: string }>();
const status = ref('');
const fallback = ref('');
const field = ref<HTMLInputElement | null>(null);
const button = ref<HTMLButtonElement | null>(null);
async function copyLink() {
    status.value = '';
    const url = new URL(props.url, window.location.origin).href;
    try {
        await navigator.clipboard.writeText(url);
        fallback.value = '';
        status.value = 'Link copied';
    } catch {
        fallback.value = url;
        status.value = 'Select and copy the link below.';
        await nextTick();
        field.value?.focus();
        field.value?.select();
    }
}
function closeFallback() {
    fallback.value = '';
    status.value = '';
    button.value?.focus();
}
</script>
<template>
    <div class="listing-share">
        <button
            ref="button"
            type="button"
            class="text-button"
            :aria-label="`Copy link to ${title}`"
            @click="copyLink"
        >
            Copy link
        </button>
        <span role="status" class="small">{{ status }}</span>
        <div
            v-if="fallback"
            class="share-fallback"
            @keydown.esc.stop="closeFallback"
        >
            <label
                >Listing link<input
                    ref="field"
                    :value="fallback"
                    readonly
                    @focus="field?.select()"
            /></label>
            <button type="button" class="text-button" @click="closeFallback">
                Close link
            </button>
        </div>
    </div>
</template>
