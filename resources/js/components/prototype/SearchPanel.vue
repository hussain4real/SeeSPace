<script setup lang="ts">
import { nextTick } from 'vue';
import { Button } from '@/components/ui/button';
import type { Purpose } from './model';
import PurposeSelector from './PurposeSelector.vue';
defineProps<{ compact?: boolean; extra?: string }>();
const purpose = defineModel<Purpose>('purpose', { required: true });
const area = defineModel<string>('area', { required: true });
const kind = defineModel<'all' | 'house' | 'land'>('kind', { required: true });
const emit = defineEmits<{ search: []; edit: [] }>();
function changePurpose(value: Purpose, compact: boolean | undefined) {
    purpose.value = value;
    if (compact) void nextTick(() => emit('search'));
}
</script>
<template>
    <form
        class="search-box discovery-search"
        :class="{ 'compact-search': compact }"
        aria-label="Property search"
        @submit.prevent="emit('search')"
    >
        <PurposeSelector
            :model-value="purpose"
            @update:model-value="changePurpose($event, compact)"
        />
        <template v-if="compact"
            ><button type="button" class="search-summary" @click="emit('edit')">
                <span>{{ area || 'Demo City' }}</span
                ><span
                    >{{
                        kind === 'all'
                            ? 'Houses & land'
                            : kind === 'land'
                              ? 'Land'
                              : 'Houses'
                    }}{{ extra ? ` · ${extra}` : '' }}</span
                ></button
            ><Button
                type="button"
                class="secondary-button"
                @click="emit('edit')"
                >Filters &amp; sort</Button
            ></template
        >
        <div v-else class="search-fields">
            <div>
                <label for="home-area">Where are you looking?</label
                ><input
                    id="home-area"
                    v-model="area"
                    placeholder="Try Garden District"
                />
            </div>
            <div>
                <label for="home-kind">Property type</label
                ><select id="home-kind" v-model="kind">
                    <option value="all">Houses &amp; land</option>
                    <option value="house">Houses</option>
                    <option value="land">Land</option>
                </select>
            </div>
            <Button type="submit" class="primary-button"
                >Find a space <span aria-hidden="true">↗</span></Button
            >
        </div>
    </form>
</template>
