<script setup lang="ts">
import { useId } from 'vue';
import type { Purpose } from './model';
const purpose = defineModel<Purpose>({ required: true });
const id = useId();
</script>
<template>
    <fieldset class="purpose-switch">
        <legend class="sr-only">Find a place to</legend>
        <label :for="`${id}-rent`"
            ><input
                :id="`${id}-rent`"
                v-model="purpose"
                type="radio"
                value="rent"
            />Rent</label
        >
        <label :for="`${id}-sale`"
            ><input
                :id="`${id}-sale`"
                v-model="purpose"
                type="radio"
                value="sale"
            />Buy</label
        >
    </fieldset>
</template>
