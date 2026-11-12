<script setup lang="ts">
import { Form, Head, Link } from '@inertiajs/vue3';
import { computed, reactive, watch } from 'vue';
import { index } from '@/routes/marketplace';
import type { MarketplaceMetadata, PublicListing } from '@/types/marketplace';
const props = defineProps<{
    listings: PublicListing[];
    filters: Record<string, string>;
    pagination: { next: string | null; previous: string | null };
    options: { currencies: string[]; rental_periods: string[] };
    metadata: MarketplaceMetadata;
}>();
function editableFilters(filters: Record<string, string>) {
    return {
        purpose: filters.purpose ?? '',
        category: filters.category ?? '',
        city: filters.city ?? '',
        area: filters.area ?? '',
        currency: filters.currency ?? '',
        rental_period: filters.rental_period ?? '',
        min_price: filters.min_price ?? '',
        max_price: filters.max_price ?? '',
        bedrooms: filters.bedrooms ?? '',
        bathrooms: filters.bathrooms ?? '',
        sort: filters.sort ?? 'newest',
    };
}
const search = reactive(editableFilters(props.filters));
const priceComparison = computed(
    () =>
        search.min_price !== '' ||
        search.max_price !== '' ||
        search.sort !== 'newest',
);
watch(
    () => props.filters,
    (filters) => Object.assign(search, editableFilters(filters)),
);
</script>
<template>
    <section>
        <Head :title="metadata.title">
            <meta
                head-key="description"
                name="description"
                :content="metadata.description"
            />
            <link
                head-key="canonical"
                rel="canonical"
                :href="metadata.canonical"
            />
            <meta
                head-key="og:title"
                property="og:title"
                :content="metadata.title"
            />
            <meta
                head-key="og:description"
                property="og:description"
                :content="metadata.description"
            />
            <meta
                head-key="og:url"
                property="og:url"
                :content="metadata.canonical"
            />
        </Head>
        <p class="small tracking-widest uppercase">A place to begin</p>
        <h1 class="max-w-3xl py-5">Find a space.<br />Make it yours.</h1>
        <p class="muted pb-8">
            Houses and land, with room for your next chapter.
        </p>
        <Form
            v-bind="index.form()"
            class="rounded-lg border bg-white p-6"
            #default="{ processing }"
        >
            <div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
                <label
                    >Purpose<select
                        v-model="search.purpose"
                        name="purpose"
                        :required="priceComparison"
                        class="mt-1 block w-full rounded border p-3"
                    >
                        <option value="">Rent &amp; buy</option>
                        <option value="rent">Rent</option>
                        <option value="sale">Buy</option>
                    </select></label
                >
                <label
                    >Property<select
                        v-model="search.category"
                        name="category"
                        class="mt-1 block w-full rounded border p-3"
                    >
                        <option value="">Houses &amp; land</option>
                        <option value="house">Houses</option>
                        <option value="land">Land</option>
                    </select></label
                >
                <label
                    >City<input
                        name="city"
                        v-model="search.city"
                        maxlength="100"
                        class="mt-1 block w-full rounded border p-3"
                /></label>
                <label
                    >Area<input
                        name="area"
                        v-model="search.area"
                        maxlength="100"
                        class="mt-1 block w-full rounded border p-3"
                /></label>
            </div>
            <details class="my-5">
                <summary class="cursor-pointer">
                    Price &amp; more filters
                </summary>
                <div class="mt-4 grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
                    <label
                        >Currency<select
                            name="currency"
                            v-model="search.currency"
                            :required="priceComparison"
                            class="mt-1 block w-full rounded border p-3"
                        >
                            <option value="">Choose currency</option>
                            <option
                                v-for="currency in options.currencies"
                                :key="currency"
                            >
                                {{ currency }}
                            </option>
                        </select></label
                    >
                    <label v-if="search.purpose === 'rent'"
                        >Rental period<select
                            name="rental_period"
                            v-model="search.rental_period"
                            :required="priceComparison"
                            class="mt-1 block w-full rounded border p-3"
                        >
                            <option value="">Choose period</option>
                            <option
                                v-for="period in options.rental_periods"
                                :key="period"
                            >
                                {{ period }}
                            </option>
                        </select></label
                    >
                    <label
                        >Minimum price<input
                            v-model="search.min_price"
                            name="min_price"
                            inputmode="decimal"
                            pattern="(0|[1-9][0-9]{0,12})(\.[0-9]{1,4})?"
                            class="mt-1 block w-full rounded border p-3"
                    /></label>
                    <label
                        >Maximum price<input
                            v-model="search.max_price"
                            name="max_price"
                            inputmode="decimal"
                            pattern="(0|[1-9][0-9]{0,12})(\.[0-9]{1,4})?"
                            class="mt-1 block w-full rounded border p-3"
                    /></label>
                    <template v-if="search.category === 'house'">
                        <label
                            >Minimum bedrooms<input
                                name="bedrooms"
                                v-model="search.bedrooms"
                                type="number"
                                min="1"
                                max="65535"
                                class="mt-1 block w-full rounded border p-3"
                        /></label>
                        <label
                            >Minimum bathrooms<input
                                name="bathrooms"
                                v-model="search.bathrooms"
                                type="number"
                                min="1"
                                max="65535"
                                class="mt-1 block w-full rounded border p-3"
                        /></label>
                    </template>
                    <label
                        >Sort<select
                            v-model="search.sort"
                            name="sort"
                            class="mt-1 block w-full rounded border p-3"
                        >
                            <option value="newest">Newest approved</option>
                            <option value="price_asc">
                                Price: low to high
                            </option>
                            <option value="price_desc">
                                Price: high to low
                            </option>
                        </select></label
                    >
                </div>
                <p class="small muted pt-3">
                    Compare prices within one purpose, currency and rental
                    period.
                </p>
            </details>
            <div class="flex flex-wrap items-center gap-5">
                <button class="primary-button" :disabled="processing">
                    {{ processing ? 'Searching…' : 'Find a space' }}</button
                ><Link :href="index()">Clear filters</Link>
            </div>
        </Form>
        <div
            v-if="listings.length"
            class="grid gap-6 py-10 sm:grid-cols-2 lg:grid-cols-3"
        >
            <article
                v-for="listing in listings"
                :key="listing.reference"
                class="space-card"
                :class="`space-${listing.category}`"
            >
                <div
                    class="flex aspect-[4/3] items-center justify-center bg-emerald-50 text-sm text-emerald-900"
                >
                    Photos not available
                </div>
                <Link :href="listing.url" class="card-copy">
                    <p class="small">
                        For {{ listing.purpose === 'sale' ? 'sale' : 'rent' }} ·
                        {{ listing.category }}
                    </p>
                    <p class="price">
                        {{ listing.price.currency }} {{ listing.price.amount
                        }}<span
                            v-if="listing.price.rental_period"
                            class="text-sm"
                        >
                            / {{ listing.price.rental_period }}</span
                        >
                    </p>
                    <h2 class="!text-xl">{{ listing.title }}</h2>
                    <p class="muted">{{ listing.area }}, {{ listing.city }}</p>
                    <p v-if="listing.category === 'house'" class="card-facts">
                        <span v-if="listing.bedrooms !== null"
                            >{{ listing.bedrooms }} beds</span
                        ><span v-if="listing.bathrooms !== null"
                            >{{ listing.bathrooms }} baths</span
                        >
                    </p>
                    <p v-if="listing.size">
                        {{ listing.size }} {{ listing.size_unit }}
                    </p>
                </Link>
            </article>
        </div>
        <div v-else class="py-16">
            <h2>No spaces found</h2>
            <p class="muted pt-4">Try another area or clear your filters.</p>
        </div>
        <nav class="flex justify-between gap-4 pb-8" aria-label="Results pages">
            <Link
                v-if="pagination.previous"
                :href="pagination.previous"
                class="secondary-button"
                >Previous</Link
            ><Link
                v-if="pagination.next"
                :href="pagination.next"
                class="secondary-button"
                >Next</Link
            >
        </nav>
    </section>
</template>
