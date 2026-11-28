<script setup lang="ts">
import { Form, Head, Link, useRemember } from '@inertiajs/vue3';
import {
    computed,
    inject,
    onMounted,
    onUnmounted,
    reactive,
    ref,
    unref,
    watch,
} from 'vue';
import DiscoveryHistoryStatus from '@/components/marketplace/DiscoveryHistoryStatus.vue';
import ListingCard from '@/components/marketplace/ListingCard.vue';
import { preserveSearchDraftKey } from '@/composables/useMarketplaceSearchFeedback';
import { discoveryHistoryStatus } from '@/lib/listingHistory';
import { index } from '@/routes/marketplace';
import type { MarketplaceMetadata, PublicListing } from '@/types/marketplace';
const props = defineProps<{
    listings: PublicListing[];
    filters: Record<string, string>;
    pagination: { next: string | null; previous: string | null };
    options: { currencies: string[]; rental_periods: string[] };
    metadata: MarketplaceMetadata;
}>();
const listings = computed(() =>
    discoveryHistoryStatus.value === 'current' ? props.listings : [],
);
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
const search = unref(
    useRemember(
        reactive(editableFilters(props.filters)),
        'marketplace.index.search',
    ),
);
const preserveSearchDraft = inject(preserveSearchDraftKey, () => false);
const priceComparison = computed(
    () =>
        search.min_price !== '' ||
        search.max_price !== '' ||
        search.sort !== 'newest',
);
watch(
    () => props.filters,
    (filters) => {
        if (!preserveSearchDraft())
            Object.assign(search, editableFilters(filters));
    },
);
const searchPanel = ref<HTMLElement | null>(null);
const condensed = ref(false);
let observer: IntersectionObserver | undefined;
onMounted(() => {
    observer = new IntersectionObserver(([entry]) => {
        condensed.value =
            !entry.isIntersecting && entry.boundingClientRect.bottom < 0;
    });
    if (searchPanel.value) observer.observe(searchPanel.value);
});
onUnmounted(() => observer?.disconnect());
function editSearch() {
    searchPanel.value
        ?.querySelector<HTMLSelectElement>('[name="purpose"]')
        ?.focus({ preventScroll: true });
    searchPanel.value?.scrollIntoView({
        behavior: window.matchMedia('(prefers-reduced-motion: reduce)').matches
            ? 'instant'
            : 'smooth',
        block: 'start',
    });
}
const searchSummary = computed(() =>
    [
        props.filters.purpose === 'rent'
            ? 'For rent'
            : props.filters.purpose === 'sale'
              ? 'For sale'
              : 'Rent & buy',
        props.filters.category === 'house'
            ? 'Houses'
            : props.filters.category === 'land'
              ? 'Land'
              : '',
        props.filters.area,
        props.filters.city,
    ]
        .filter(Boolean)
        .join(' · '),
);
const areas = computed(() => {
    const groups = new Map<
        string,
        {
            city: string;
            area: string;
            count: number;
            houses: number;
            land: number;
        }
    >();
    for (const listing of listings.value) {
        const key = JSON.stringify([listing.city, listing.area]);
        const group = groups.get(key) ?? {
            city: listing.city,
            area: listing.area,
            count: 0,
            houses: 0,
            land: 0,
        };
        group.count++;
        if (listing.category === 'house') group.houses++;
        else group.land++;
        groups.set(key, group);
    }
    return [...groups.values()].slice(0, 3);
});
function areaUrl(city: string, area: string) {
    return index({
        query: { ...props.filters, cursor: undefined, city, area },
    });
}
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
        <div class="marketplace-hero">
            <div>
                <p class="hero-note">Room for your next chapter</p>
                <h1>Find a space.<br />Make it yours.</h1>
                <p class="hero-description">
                    Houses and land, with room to imagine what comes next.
                </p>
            </div>
            <div class="hero-paths" aria-label="Start your search">
                <Link :href="index({ query: { purpose: 'rent' } })"
                    ><span>Somewhere to settle</span
                    ><strong>Find a rental</strong
                    ><span aria-hidden="true">↗</span></Link
                ><Link :href="index({ query: { purpose: 'sale' } })"
                    ><span>A place to make your own</span
                    ><strong>Explore for sale</strong
                    ><span aria-hidden="true">↗</span></Link
                >
            </div>
        </div>
        <section
            id="search-panel"
            ref="searchPanel"
            class="marketplace-search"
            aria-label="Search houses and land"
        >
            <Form
                v-bind="index.form()"
                class="marketplace-search-form"
                :options="{ preserveState: true }"
                #default="{ processing }"
            >
                <div class="search-fields">
                    <label
                        >Purpose<select
                            v-model="search.purpose"
                            name="purpose"
                            :required="priceComparison"
                            class="search-control"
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
                            class="search-control"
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
                            class="search-control"
                    /></label>
                    <label
                        >Area<input
                            name="area"
                            v-model="search.area"
                            maxlength="100"
                            class="search-control"
                    /></label>
                </div>
                <details class="search-more">
                    <summary class="cursor-pointer">
                        Price &amp; more filters
                    </summary>
                    <div class="search-fields search-extra">
                        <template v-if="options.currencies.length">
                            <label
                                >Currency<select
                                    name="currency"
                                    v-model="search.currency"
                                    :required="priceComparison"
                                    class="search-control"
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
                                    class="search-control"
                                >
                                    <option value="">Choose period</option>
                                    <option
                                        v-for="period in options.rental_periods"
                                        :key="period"
                                        :value="period"
                                    >
                                        Per {{ period }}
                                    </option>
                                </select></label
                            >
                            <label
                                >Minimum price<input
                                    v-model="search.min_price"
                                    name="min_price"
                                    inputmode="decimal"
                                    pattern="(0|[1-9][0-9]{0,12})(\.[0-9]{1,4})?"
                                    class="search-control"
                            /></label>
                            <label
                                >Maximum price<input
                                    v-model="search.max_price"
                                    name="max_price"
                                    inputmode="decimal"
                                    pattern="(0|[1-9][0-9]{0,12})(\.[0-9]{1,4})?"
                                    class="search-control"
                            /></label>
                        </template>
                        <template v-if="search.category === 'house'">
                            <label
                                >Minimum bedrooms<input
                                    name="bedrooms"
                                    v-model="search.bedrooms"
                                    type="number"
                                    min="1"
                                    max="65535"
                                    class="search-control"
                            /></label>
                            <label
                                >Minimum bathrooms<input
                                    name="bathrooms"
                                    v-model="search.bathrooms"
                                    type="number"
                                    min="1"
                                    max="65535"
                                    class="search-control"
                            /></label>
                        </template>
                        <label
                            >Sort<select
                                v-model="search.sort"
                                name="sort"
                                class="search-control"
                            >
                                <option value="newest">Newest approved</option>
                                <option
                                    v-if="options.currencies.length"
                                    value="price_asc"
                                >
                                    Price: low to high
                                </option>
                                <option
                                    v-if="options.currencies.length"
                                    value="price_desc"
                                >
                                    Price: high to low
                                </option>
                            </select></label
                        >
                    </div>
                    <p
                        v-if="!options.currencies.length"
                        class="small muted pt-3"
                    >
                        Price filters are not available right now.
                    </p>
                    <p v-else class="small muted pt-3">
                        Compare prices within one purpose, currency and rental
                        period.
                    </p>
                </details>
                <div class="search-actions">
                    <button class="primary-button" :disabled="processing">
                        {{ processing ? 'Searching…' : 'Find a space' }}</button
                    ><Link :href="index()">Clear filters</Link>
                </div>
            </Form>
        </section>
        <div class="results-toolbar" :class="{ 'is-condensed': condensed }">
            <div>
                <h2 id="results-heading" tabindex="-1">
                    {{ listings.length ? 'Spaces to consider' : 'Your search' }}
                </h2>
                <p>{{ searchSummary }}</p>
            </div>
            <div class="results-tools">
                <span v-if="discoveryHistoryStatus === 'current'" class="small"
                    >{{ listings.length }}
                    {{ listings.length === 1 ? 'space' : 'spaces' }} on this
                    page</span
                ><button
                    v-show="condensed"
                    type="button"
                    class="secondary-button"
                    aria-controls="search-panel"
                    @click="editSearch"
                >
                    Edit search
                </button>
            </div>
        </div>
        <DiscoveryHistoryStatus v-if="discoveryHistoryStatus !== 'current'" />
        <div v-else-if="listings.length" class="marketplace-grid">
            <ListingCard
                v-for="listing in listings"
                :key="listing.reference"
                :listing="listing"
            />
        </div>
        <div v-else class="marketplace-empty">
            <p class="hero-note">A little more room to look</p>
            <h2>No spaces found</h2>
            <p>
                There are no published spaces matching this search right now.
                Try another city or area, or start again.
            </p>
            <Link :href="index()" class="secondary-button"
                >Browse all spaces</Link
            >
        </div>
        <nav
            v-if="discoveryHistoryStatus === 'current'"
            class="marketplace-pagination"
            aria-label="Results pages"
        >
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
        <section
            v-if="areas.length"
            class="marketplace-areas"
            aria-labelledby="area-heading"
        >
            <div class="area-heading">
                <h2 id="area-heading">Start with an area.</h2>
                <p>
                    Places represented on this page. Counts describe these
                    results, not the whole neighbourhood.
                </p>
            </div>
            <div class="area-grid">
                <Link
                    v-for="area in areas"
                    :key="JSON.stringify([area.city, area.area])"
                    :href="areaUrl(area.city, area.area)"
                    class="area-card"
                    :class="{ 'area-land': area.land > area.houses }"
                    ><span>{{ area.city }}</span>
                    <h3>{{ area.area }}</h3>
                    <p>
                        {{ area.count }}
                        {{ area.count === 1 ? 'space' : 'spaces' }} on this page
                    </p>
                    <p class="small">
                        <template v-if="area.houses"
                            >{{ area.houses }}
                            {{
                                area.houses === 1 ? 'house' : 'houses'
                            }}</template
                        ><template v-if="area.houses && area.land"> · </template
                        ><template v-if="area.land"
                            >{{ area.land }} land
                            {{
                                area.land === 1 ? 'listing' : 'listings'
                            }}</template
                        >
                    </p>
                    <span class="area-action"
                        >Explore this area
                        <span aria-hidden="true">↗</span></span
                    ></Link
                >
            </div>
        </section>
    </section>
</template>
