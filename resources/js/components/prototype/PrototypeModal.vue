<script setup lang="ts">
import { ref, useId, watch } from 'vue';
const props = defineProps<{ open: boolean; title: string }>();
const emit = defineEmits<{ close: [] }>();
const dialog = ref<HTMLDialogElement>();
const headingId = useId();
watch(
    () => props.open,
    (value) => {
        if (value) dialog.value?.showModal();
        else dialog.value?.close();
    },
);
</script>
<template>
    <dialog
        ref="dialog"
        class="prototype prototype-modal"
        :aria-labelledby="headingId"
        @close="emit('close')"
    >
        <div class="section-heading">
            <h2 :id="headingId">{{ title }}</h2>
            <button
                type="button"
                class="text-button"
                autofocus
                @click="dialog?.close()"
            >
                Close
            </button>
        </div>
        <slot />
    </dialog>
</template>
