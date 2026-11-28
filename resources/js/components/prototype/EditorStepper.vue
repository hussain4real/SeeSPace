<script setup lang="ts">
defineProps<{ current: number; steps: string[] }>();
defineEmits<{ select: [step: number] }>();
</script>
<template>
    <ol class="editor-steps">
        <li v-for="(label, index) in steps" :key="label">
            <button
                type="button"
                :aria-current="current === index + 1 ? 'step' : undefined"
                @click="$emit('select', index + 1)"
            >
                <span>{{ index + 1 }}</span
                >{{ label }}
            </button>
        </li>
    </ol>
</template>
