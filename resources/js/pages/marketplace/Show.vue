<script setup lang="ts">
import { Head, Link } from '@inertiajs/vue3';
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
        <Link :href="index()">← Browse spaces</Link>
        <p class="small pt-8">
            For {{ listing.purpose === 'sale' ? 'sale' : 'rent' }} ·
            {{ listing.category }}
        </p>
        <h1 class="max-w-4xl py-5">{{ listing.title }}</h1>
        <p class="muted">{{ listing.area }}, {{ listing.city }}</p>
        <div
            class="my-8 flex min-h-64 items-center justify-center rounded-lg bg-emerald-50 text-emerald-900"
        >
            Photos not available
        </div>
        <div class="grid gap-8 md:grid-cols-2">
            <section>
                <h2>About this space</h2>
                <p class="pt-5 whitespace-pre-line">
                    {{ listing.description }}
                </p>
            </section>
            <section class="rounded-lg border p-6">
                <h2 class="!text-2xl">
                    {{ listing.price.currency }} {{ listing.price.amount }}
                </h2>
                <p v-if="listing.price.rental_period">
                    Per {{ listing.price.rental_period }}
                </p>
                <dl class="mt-5 grid grid-cols-2 gap-3">
                    <template v-if="listing.category === 'house'"
                        ><dt v-if="listing.bedrooms !== null">Bedrooms</dt>
                        <dd v-if="listing.bedrooms !== null">
                            {{ listing.bedrooms }}
                        </dd>
                        <dt v-if="listing.bathrooms !== null">Bathrooms</dt>
                        <dd v-if="listing.bathrooms !== null">
                            {{ listing.bathrooms }}
                        </dd></template
                    ><template v-if="listing.size"
                        ><dt>Size</dt>
                        <dd>
                            {{ listing.size }} {{ listing.size_unit }}
                        </dd></template
                    >
                </dl>
            </section>
        </div>
    </article>
</template>
