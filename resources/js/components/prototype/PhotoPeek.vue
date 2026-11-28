<script setup lang="ts">
import { computed, ref, useId, watch } from 'vue';
const props = defineProps<{ photos: string[]; title: string }>();
const helpId = useId();
const current = ref(0);
const frames = computed(() => {
    const images = props.photos.map((src, index) => ({
        src,
        crop: false,
        label: `Photo ${index + 1}`,
    }));
    if (images.length === 1 && images[0])
        images.push({ src: images[0].src, crop: true, label: 'Detail crop' });
    return images;
});
const frame = computed(() => frames.value[current.value]);
let touchStart: { x: number; y: number } | null = null;
watch(
    () => props.photos,
    () => {
        current.value = 0;
    },
);
function move(direction: number) {
    if (frames.value.length)
        current.value =
            (current.value + direction + frames.value.length) %
            frames.value.length;
}
function peek(event: PointerEvent) {
    if (
        event.pointerType !== 'mouse' ||
        !(event.currentTarget instanceof HTMLElement)
    )
        return;
    if (event.target instanceof Element && event.target.closest('button'))
        return;
    const bounds = event.currentTarget.getBoundingClientRect();
    current.value = Math.min(
        frames.value.length - 1,
        Math.max(
            0,
            Math.floor(
                ((event.clientX - bounds.left) / bounds.width) *
                    frames.value.length,
            ),
        ),
    );
}
function startSwipe(event: PointerEvent) {
    if (
        event.pointerType === 'mouse' ||
        !(event.currentTarget instanceof HTMLElement)
    )
        return;
    if (event.target instanceof Element && event.target.closest('button'))
        return;
    touchStart = { x: event.clientX, y: event.clientY };
    event.currentTarget.setPointerCapture(event.pointerId);
}
function endSwipe(event: PointerEvent) {
    if (!touchStart) return;
    const dx = event.clientX - touchStart.x;
    const dy = event.clientY - touchStart.y;
    if (Math.abs(dx) > 40 && Math.abs(dx) > Math.abs(dy) * 1.5)
        move(dx < 0 ? 1 : -1);
    touchStart = null;
}
</script>
<template>
    <div
        class="card-photo photo-peek"
        role="group"
        :aria-label="`Photo peek: ${title}`"
        :aria-describedby="helpId"
        @pointermove="peek"
        @pointerdown="startSwipe"
        @pointerup="endSwipe"
        @pointercancel="touchStart = null"
    >
        <img
            v-if="frame"
            :src="frame.src"
            :class="{ 'detail-crop': frame.crop }"
            :alt="`${title} — illustrative ${frame.label.toLowerCase()}`"
            loading="lazy"
            decoding="async"
            width="1536"
            height="1024"
            draggable="false"
        />
        <slot />
        <div v-if="frames.length > 1" class="peek-controls">
            <button
                type="button"
                :aria-label="`Previous photo view of ${title}`"
                @click="move(-1)"
            >
                ←
            </button>
            <span class="peek-caption"
                >{{ current + 1 }}/{{ frames.length }} ·
                {{ frame?.label }}</span
            >
            <button
                type="button"
                :aria-label="`Next photo view of ${title}`"
                @click="move(1)"
            >
                →
            </button>
        </div>
        <span :id="helpId" class="sr-only"
            >Move the mouse across the photo or swipe horizontally to peek.
            Previous and next buttons work with keyboard and touch. A detail
            crop is the same photo, not another camera angle.</span
        >
    </div>
</template>
