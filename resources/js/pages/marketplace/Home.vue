<script setup lang="ts">
import { Form, Head, Link, useRemember } from '@inertiajs/vue3';
import { useMediaQuery } from '@vueuse/core';
import { computed } from 'vue';
import courtyard from '@/assets/prototype/courtyard-house.png';
import DiscoveryHistoryStatus from '@/components/marketplace/DiscoveryHistoryStatus.vue';
import ListingCard from '@/components/marketplace/ListingCard.vue';
import { discoveryHistoryStatus } from '@/lib/listingHistory';
import { index } from '@/routes/marketplace';
import type { MarketplaceMetadata, PublicListing } from '@/types/marketplace';
const props = defineProps<{
    listings: PublicListing[];
    metadata: MarketplaceMetadata;
}>();
const search = useRemember(
    { purpose: 'rent', category: '', city: '', area: '' },
    'marketplace.home.search',
);
const reducedMotion = useMediaQuery('(prefers-reduced-motion: reduce)');
const listings = computed(() =>
    discoveryHistoryStatus.value === 'current' ? props.listings : [],
);
const areas = computed(() => {
    const groups = new Map<
        string,
        { city: string; area: string; count: number; land: number }
    >();
    for (const listing of listings.value) {
        const key = JSON.stringify([listing.city, listing.area]);
        const area = groups.get(key) ?? {
            city: listing.city,
            area: listing.area,
            count: 0,
            land: 0,
        };
        area.count++;
        if (listing.category === 'land') area.land++;
        groups.set(key, area);
    }
    return [...groups.values()];
});
</script>
<template>
    <div class="marketplace-home">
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
        <section class="hero home-hero" aria-labelledby="home-heading">
            <div class="hero-copy">
                <p class="hero-note">A little more room for life</p>
                <h1 id="home-heading">Find a space.<br />Make it yours.</h1>
                <p class="hero-intro">
                    Houses to call home. Land to build on.<br />Your next
                    chapter starts with a place.
                </p>
                <Form
                    v-bind="index.form()"
                    class="search-box home-search"
                    :options="{ viewTransition: !reducedMotion }"
                    #default="{ processing }"
                    aria-label="Find your next space"
                >
                    <fieldset class="purpose-switch">
                        <legend class="sr-only">Find a place to</legend>
                        <label
                            ><input
                                v-model="search.purpose"
                                type="radio"
                                name="purpose"
                                value="rent"
                            />Rent</label
                        >
                        <label
                            ><input
                                v-model="search.purpose"
                                type="radio"
                                name="purpose"
                                value="sale"
                            />Buy</label
                        >
                    </fieldset>
                    <div class="home-search-fields">
                        <label
                            >City<input
                                v-model="search.city"
                                name="city"
                                maxlength="100"
                                autocomplete="address-level2"
                        /></label>
                        <label
                            >Area <span class="muted">(optional)</span
                            ><input
                                v-model="search.area"
                                name="area"
                                maxlength="100"
                        /></label>
                        <label class="home-property"
                            >Property type<select
                                v-model="search.category"
                                name="category"
                            >
                                <option value="">Houses &amp; land</option>
                                <option value="house">Houses</option>
                                <option value="land">Land</option>
                            </select></label
                        >
                        <button
                            type="submit"
                            class="primary-button"
                            :disabled="processing"
                        >
                            {{ processing ? 'Finding spaces…' : 'Find a space'
                            }}<span aria-hidden="true">↗</span>
                        </button>
                    </div>
                </Form>
                <p class="small muted">
                    Explore published spaces. No account needed to browse.
                </p>
            </div>
            <figure class="hero-photo">
                <img
                    :src="courtyard"
                    alt="Illustration of a courtyard home with a shaded veranda and palms"
                    width="1536"
                    height="1024"
                    fetchpriority="high"
                />
                <figcaption>
                    <span>Room to begin again.</span
                    ><span>Illustration · not a listed property</span>
                </figcaption>
            </figure>
        </section>
        <section class="home-listings" aria-labelledby="home-listings-heading">
            <div class="section-heading">
                <div>
                    <p class="hero-note">A few places to start</p>
                    <h2 id="home-listings-heading">
                        Space for what comes next.
                    </h2>
                </div>
                <Link :href="index()"
                    >Explore all spaces <span aria-hidden="true">↗</span></Link
                >
            </div>
            <DiscoveryHistoryStatus
                v-if="discoveryHistoryStatus !== 'current'"
            />
            <div v-else-if="listings.length" class="marketplace-grid">
                <ListingCard
                    v-for="listing in listings"
                    :key="listing.reference"
                    :listing="listing"
                />
            </div>
            <div v-else class="home-empty">
                <h3>There’s room for the first space.</h3>
                <p>
                    No published listings are available right now. You can still
                    explore the search and choose the kind of space you’re
                    looking for.
                </p>
                <Link :href="index()" class="text-button"
                    >Browse spaces <span aria-hidden="true">↗</span></Link
                >
            </div>
        </section>
        <section
            class="promise home-promise"
            aria-labelledby="home-promise-heading"
        >
            <h2 id="home-promise-heading">A clearer way to look.</h2>
            <div>
                <h3>Choose your kind of space</h3>
                <p>
                    Rent or buy. Houses or land. Start with what matters to you.
                </p>
            </div>
            <div>
                <h3>See the details that matter</h3>
                <p>
                    Compare the asking price and its basis, the area and the
                    space available.
                </p>
            </div>
        </section>
        <section
            class="home-discovery"
            aria-labelledby="home-discovery-heading"
        >
            <div class="area-heading">
                <h2 id="home-discovery-heading">Room for your plans.</h2>
                <p>
                    Two ways to begin. Choose the space that fits what comes
                    next.
                </p>
            </div>
            <div class="home-discovery-grid">
                <Link
                    :href="
                        index({ query: { category: 'house', purpose: 'rent' } })
                    "
                    class="home-discovery-card home-discovery-house"
                    ><span>Houses</span>
                    <h3>A place to settle in.</h3>
                    <p>
                        Look for a house to rent, with monthly or yearly asking
                        prices.
                    </p>
                    <span class="area-action"
                        >Explore houses for rent
                        <span aria-hidden="true">↗</span></span
                    ></Link
                >
                <Link
                    :href="
                        index({ query: { category: 'land', purpose: 'sale' } })
                    "
                    class="home-discovery-card home-discovery-land"
                    ><span>Land</span>
                    <h3>Start with a possibility.</h3>
                    <p>
                        Browse land for sale, with plot size and total asking
                        price.
                    </p>
                    <span class="area-action"
                        >Explore land for sale
                        <span aria-hidden="true">↗</span></span
                    ></Link
                >
            </div>
        </section>
        <section
            v-if="areas.length"
            class="marketplace-areas"
            aria-labelledby="home-areas-heading"
        >
            <div class="area-heading">
                <h2 id="home-areas-heading">
                    Find your kind of neighbourhood.
                </h2>
                <p>
                    Areas in the listings above. Counts describe these featured
                    spaces, not the whole neighbourhood.
                </p>
            </div>
            <div class="area-grid">
                <Link
                    v-for="area in areas"
                    :key="JSON.stringify([area.city, area.area])"
                    :href="
                        index({ query: { city: area.city, area: area.area } })
                    "
                    class="area-card"
                    :class="{ 'area-land': area.land === area.count }"
                    ><span>{{ area.city }}</span>
                    <h3>{{ area.area }}</h3>
                    <p>
                        {{ area.count }}
                        {{
                            area.count === 1
                                ? 'featured space'
                                : 'featured spaces'
                        }}
                    </p>
                    <span class="area-action"
                        >Explore this area
                        <span aria-hidden="true">↗</span></span
                    ></Link
                >
            </div>
        </section>
    </div>
</template>
