<script setup lang="ts">
import { priceLabel } from './model';
import type { Purpose } from './model';
defineProps<{ price: number; purpose: Purpose }>();
</script>
<template>
    <span>{{ priceLabel({ price, purpose }) }}</span>
</template>
