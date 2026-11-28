<script setup lang="ts">
import { Head, Link } from '@inertiajs/vue3';
import { ImageOff } from '@lucide/vue';
import ListingCover from '@/components/marketplace/ListingCover.vue';
import ListingLink from '@/components/marketplace/ListingLink.vue';
import { index } from '@/routes/marketplace';
import type { MarketplaceMetadata, PublicListing } from '@/types/marketplace';
defineProps<{ listing: PublicListing; metadata: MarketplaceMetadata }>();
</script>
<template>
    <article>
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
        <div class="detail-heading">
            <Link :href="index()" class="text-button">← Browse spaces</Link>
            <p class="hero-note">
                {{ listing.category === 'house' ? 'House' : 'Land' }} for
                {{ listing.purpose === 'sale' ? 'sale' : 'rent' }}
            </p>
            <h1>{{ listing.title }}</h1>
            <p class="detail-location">
                {{ listing.area }}, {{ listing.city }}
            </p>
            <p
                v-if="listing.publisher_display_name"
                class="muted public-publisher"
            >
                Listed by {{ listing.publisher_display_name }}
            </p>
        </div>
        <div class="marketplace-detail">
            <div>
                <div class="detail-media" :class="`media-${listing.category}`">
                    <ListingCover
                        :key="listing.media[0]?.url"
                        :image="listing.media[0]"
                    >
                        <ImageOff :size="32" aria-hidden="true" />
                        <p>Photos not available</p>
                        <span
                            >There are no photos to view for this listing.</span
                        >
                    </ListingCover>
                </div>
                <section class="detail-description">
                    <h2>About this space</h2>
                    <p>{{ listing.description }}</p>
                </section>
                <section class="detail-area">
                    <h2>{{ listing.area }}</h2>
                    <p>{{ listing.city }}</p>
                    <p class="muted">
                        Location is shared at city and area level. A precise map
                        location is not available.
                    </p>
                    <Link
                        :href="
                            index({
                                query: {
                                    city: listing.city,
                                    area: listing.area,
                                },
                            })
                        "
                        class="text-button"
                        >Explore spaces in this area</Link
                    >
                </section>
            </div>
            <aside
                class="detail-summary"
                aria-label="Price and property features"
            >
                <p>
                    {{
                        listing.purpose === 'sale'
                            ? 'Asking price'
                            : 'Rental price'
                    }}
                </p>
                <h2 class="public-price">
                    {{ listing.price.currency }} {{ listing.price.amount }}
                </h2>
                <p v-if="listing.price.rental_period">
                    Per {{ listing.price.rental_period }}
                </p>
                <p v-else>Sale total</p>
                <dl>
                    <template v-if="listing.category === 'house'"
                        ><template v-if="listing.bedrooms !== null"
                            ><dt>Bedrooms</dt>
                            <dd>{{ listing.bedrooms }}</dd></template
                        ><template v-if="listing.bathrooms !== null"
                            ><dt>Bathrooms</dt>
                            <dd>{{ listing.bathrooms }}</dd></template
                        ></template
                    ><template v-if="listing.size"
                        ><dt>Size</dt>
                        <dd>
                            {{ listing.size }} {{ listing.size_unit }}
                        </dd></template
                    >
                    <dt>Property</dt>
                    <dd>
                        {{ listing.category === 'house' ? 'House' : 'Land' }}
                    </dd>
                </dl>
                <ListingLink :url="listing.url" :title="listing.title" />
            </aside>
        </div>
    </article>
</template>
