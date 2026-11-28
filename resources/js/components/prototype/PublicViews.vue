<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, reactive, ref, watch } from 'vue';
import { Button } from '@/components/ui/button';
import ListingCard from './ListingCard.vue';
import {
    operationScreens,
    photos,
    priceLabel,
    publisherScreens,
} from './model';
import PrototypeModal from './PrototypeModal.vue';
import SearchPanel from './SearchPanel.vue';
import DiscoveryMap from './DiscoveryMap.vue';
import NeighbourhoodDiscovery from './NeighbourhoodDiscovery.vue';
import type { Purpose } from './model';
import PriceDisplay from './PriceDisplay.vue';
import { usePrototype } from './usePrototype';
const state = usePrototype();
const {
    screen,
    selected,
    filters,
    results,
    scenario,
    busy,
    enquiries,
    reports,
    role,
    go,
    href,
    isPublic,
    perform,
    message,
} = state;
const search = reactive({ ...filters.value });
watch(filters, (value) => Object.assign(search, value));
const filterOpen = ref(false);
const galleryOpen = ref(false);
const photoIndex = ref(0);
const form = reactive({
    name: '',
    email: '',
    message: '',
    consent: false,
    reason: 'Incorrect information',
    detail: '',
});
const errors = ref<Record<string, string>>({});
const receipt = ref('');
const applicant = ref<'owner' | 'agent'>('owner');
watch(
    () => `${screen.value}:${selected.value?.id}`,
    () => {
        receipt.value = '';
        errors.value = {};
        galleryOpen.value = false;
        photoIndex.value = 0;
    },
);
const publiclyVisible = computed(
    () => selected.value && isPublic(selected.value),
);
const unavailable = computed(
    () =>
        selected.value &&
        ['withdrawn', 'rented', 'sold'].includes(selected.value.status),
);
const visibleResults = computed(() =>
    results.value.slice((filters.value.page - 1) * 3, filters.value.page * 3),
);
const pages = computed(() => Math.max(1, Math.ceil(results.value.length / 3)));
const mapVisible = ref(true);
const mapSelection = ref<string | null>(null);
const mapHighlight = ref<string | null>(null);
let searchTransition: ViewTransition | undefined;
let searchSequence = 0;
const extraFilters = computed(() =>
    [
        filters.value.maximum
            ? `up to ₦${Number(filters.value.maximum).toLocaleString()}`
            : '',
        filters.value.beds ? `${filters.value.beds}+ beds` : '',
    ]
        .filter(Boolean)
        .join(' · '),
);
watch(results, (rows) => {
    if (!rows.some((row) => row.id === mapSelection.value))
        mapSelection.value = null;
    mapHighlight.value = null;
});
onBeforeUnmount(() => searchTransition?.skipTransition());
function openFilters() {
    Object.assign(search, filters.value);
    filterOpen.value = true;
}
function closeFilters() {
    filterOpen.value = false;
    Object.assign(search, filters.value);
}
function searchSpaces(page = 1) {
    if (search.kind === 'land') search.beds = '';
    const query = { ...search, page };
    const sequence = ++searchSequence;
    filterOpen.value = false;
    searchTransition?.skipTransition();
    if (
        screen.value === 'home' &&
        typeof document.startViewTransition === 'function' &&
        !matchMedia('(prefers-reduced-motion: reduce)').matches
    ) {
        searchTransition = document.startViewTransition(
            () =>
                new Promise<void>((resolve) => {
                    if (sequence !== searchSequence) {
                        resolve();
                        return;
                    }
                    go('results', query, { onNavigated: resolve });
                }),
        );
        void searchTransition.ready.catch(() => {});
        void searchTransition.finished.catch(() => {});
    } else go('results', query);
}
function exploreArea(area: string, purpose: Purpose, kind: 'all' | 'land') {
    Object.assign(search, {
        area,
        purpose,
        kind,
        maximum: '',
        beds: '',
        sort: 'newest',
        page: 1,
    });
    searchSpaces();
}
function highlightListing(id: string | null) {
    mapHighlight.value =
        id ??
        document.activeElement
            ?.closest('[data-map-listing]')
            ?.getAttribute('data-map-listing') ??
        null;
}
function selectMapListing(
    id: string,
    destination: 'map' | 'list' | 'none' = 'none',
) {
    const at = results.value.findIndex((row) => row.id === id);
    if (at < 0) return;
    mapSelection.value = id;
    mapVisible.value = true;
    const focus = () => {
        if (destination === 'none') return;
        void nextTick(() => {
            const target = document.getElementById(
                `${destination === 'map' ? 'map' : 'space-link'}-${id}`,
            );
            target?.focus({ preventScroll: true });
            target?.scrollIntoView({
                block: 'center',
                behavior: matchMedia('(prefers-reduced-motion: reduce)').matches
                    ? 'instant'
                    : 'smooth',
            });
        });
    };
    const page = Math.floor(at / 3) + 1;
    if (page !== filters.value.page)
        go(
            'results',
            { ...filters.value, page },
            { preserveScroll: true, focusHeading: false, onNavigated: focus },
        );
    else focus();
}
function submitEnquiry() {
    if (
        receipt.value ||
        busy.value ||
        !selected.value ||
        !isPublic(selected.value)
    )
        return;
    errors.value = {};
    if (!form.name.trim())
        errors.value.name = 'Enter a name for the publisher.';
    if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(form.email))
        errors.value.email =
            'Enter an email address, such as seeker@example.invalid.';
    if (form.message.trim().length < 10)
        errors.value.message =
            'Write at least 10 characters about what you would like to know.';
    if (!form.consent)
        errors.value.consent =
            'Confirm that the publisher may receive this enquiry.';
    if (Object.keys(errors.value).length) {
        message.value = 'Please correct the highlighted enquiry fields.';
        return;
    }
    const listingId = selected.value.id;
    perform(() => {
        const item = state.listings.value.find(
            (listing) => listing.id === listingId,
        );
        if (!item || !isPublic(item)) {
            message.value =
                'This listing is no longer available. Your enquiry was not saved.';
            return;
        }
        const id = `E${String(enquiries.value.length + 1).padStart(3, '0')}`;
        enquiries.value.unshift({
            id,
            listingId,
            name: form.name,
            email: form.email,
            message: form.message,
            delivery:
                scenario.value === 'delivery-failure' ? 'failed' : 'queued',
            read: false,
        });
        receipt.value = id;
        form.message = '';
        form.email = '';
        form.name = '';
        form.consent = false;
    });
}
function submitReport() {
    if (receipt.value || busy.value || !selected.value) return;
    if (form.detail.trim().length < 10) {
        errors.value = {
            detail: 'Please describe the concern in at least 10 characters.',
        };
        return;
    }
    const listingId = selected.value.id;
    perform(() => {
        const id = `R${String(reports.value.length + 1).padStart(3, '0')}`;
        reports.value.push({
            id,
            listingId,
            reason: form.reason,
            detail: form.detail,
            resolved: false,
        });
        receipt.value = id;
        form.detail = '';
    });
}
</script>

<template>
    <div
        v-if="
            !publisherScreens.includes(screen) &&
            !operationScreens.includes(screen)
        "
    >
        <template v-if="screen === 'home'">
            <section class="hero wrap">
                <div class="hero-copy">
                    <p class="eyebrow">A little more room for life</p>
                    <h1 id="prototype-heading" tabindex="-1">
                        Find a space.<br />Make it yours.
                    </h1>
                    <p class="hero-intro">
                        Houses to call home. Land to build on.<br />Your next
                        chapter starts with a place.
                    </p>
                    <SearchPanel
                        v-model:purpose="search.purpose"
                        v-model:area="search.area"
                        v-model:kind="search.kind"
                        @search="searchSpaces()"
                    />
                    <p class="small muted">
                        Explore fictional listings in Demo City. No payments or
                        bookings.
                    </p>
                </div>
                <figure class="hero-photo">
                    <img
                        :src="photos.courtyard"
                        alt="Illustrative courtyard home with a shaded veranda and palm trees"
                        width="1536"
                        height="1024"
                        fetchpriority="high"
                    />
                    <figcaption>
                        <span>Room to begin again.</span
                        ><span>Garden District · Demo City</span>
                    </figcaption>
                </figure>
            </section>
            <section class="wrap home-listings">
                <div class="section-heading">
                    <div>
                        <p class="eyebrow">A few places to start</p>
                        <h2>Space for what comes next.</h2>
                    </div>
                    <a :href="href('results')" @click.prevent="go('results')"
                        >Explore all spaces <span aria-hidden="true">↗</span></a
                    >
                </div>
                <div class="property-grid">
                    <ListingCard
                        v-for="item in state.listings.value
                            .filter(isPublic)
                            .slice(0, 3)"
                        :key="item.id"
                        :listing="item"
                    />
                </div>
            </section>
            <section class="wrap promise">
                <div>
                    <span class="section-number">01</span>
                    <h2>A clearer way to look.</h2>
                </div>
                <div>
                    <h3>Choose your kind of space</h3>
                    <p>
                        Rent or buy. Houses or land. Start with what matters to
                        you.
                    </p>
                </div>
                <div>
                    <h3>Ask before you decide</h3>
                    <p>
                        Send a private enquiry, ask your questions and arrange a
                        viewing with the publisher.
                    </p>
                </div>
            </section>
            <NeighbourhoodDiscovery @explore="exploreArea" />
            <section class="wrap publisher-callout">
                <div>
                    <p class="eyebrow">Have a place to share?</p>
                    <h2>Help someone find<br />their next beginning.</h2>
                </div>
                <div>
                    <p>
                        Prepare a listing, add the details and send it for
                        review before it goes live.
                    </p>
                    <Button class="primary-button" @click="go('onboarding')"
                        >List your property
                        <span aria-hidden="true">↗</span></Button
                    >
                </div>
            </section>
        </template>

        <section
            v-else-if="screen === 'results'"
            class="wrap page-section results-page"
        >
            <div class="sticky-search">
                <SearchPanel
                    v-model:purpose="search.purpose"
                    v-model:area="search.area"
                    v-model:kind="search.kind"
                    compact
                    :extra="extraFilters"
                    @search="searchSpaces()"
                    @edit="openFilters"
                />
            </div>
            <p class="eyebrow">Your search, a little simpler</p>
            <div class="section-heading">
                <h1 id="prototype-heading" tabindex="-1">
                    {{
                        filters.purpose === 'rent'
                            ? 'A place to settle in.'
                            : 'Room for your plans.'
                    }}
                </h1>
                <Button
                    v-if="
                        visibleResults.length &&
                        !['loading', 'offline'].includes(scenario)
                    "
                    class="secondary-button map-toggle"
                    :aria-expanded="mapVisible"
                    aria-controls="results-map"
                    @click="mapVisible = !mapVisible"
                    >{{ mapVisible ? 'Hide map' : 'Show map' }}</Button
                >
            </div>
            <p class="muted">
                {{
                    filters.kind === 'all'
                        ? 'Houses & land'
                        : filters.kind === 'land'
                          ? 'Land'
                          : 'Houses'
                }}
                for {{ filters.purpose }} · {{ filters.area || 'Demo City' }} ·
                {{ results.length }} spaces
            </p>
            <div class="active-filters">
                <span v-if="filters.maximum"
                    >Up to ₦{{ Number(filters.maximum).toLocaleString() }}</span
                ><span v-if="filters.beds">{{ filters.beds }}+ bedrooms</span
                ><button
                    v-if="
                        filters.area ||
                        filters.maximum ||
                        filters.beds ||
                        filters.kind !== 'all'
                    "
                    class="text-button"
                    @click="go('results', { purpose: filters.purpose })"
                >
                    Clear filters
                </button>
            </div>
            <div v-if="scenario === 'loading'" class="loading-block">
                <progress aria-label="Loading sample listings" />
                <p>Finding your spaces…</p>
                <Button class="secondary-button" @click="scenario = 'normal'"
                    >Finish loading</Button
                >
            </div>
            <div v-else-if="scenario === 'offline'" class="empty-state">
                <h2>We couldn’t load the spaces.</h2>
                <p>Your filters are still here. Reconnect and try again.</p>
                <Button class="primary-button" @click="scenario = 'normal'"
                    >Retry sample search</Button
                >
            </div>
            <template v-else
                ><div
                    v-if="visibleResults.length"
                    class="results-layout"
                    :class="{ 'list-only': !mapVisible }"
                >
                    <div class="results-list">
                        <div class="property-grid results-grid">
                            <ListingCard
                                v-for="item in visibleResults"
                                :key="item.id"
                                :listing="item"
                                selectable
                                :selected="mapSelection === item.id"
                                :highlighted="mapHighlight === item.id"
                                @select="selectMapListing($event, 'map')"
                                @highlight="highlightListing"
                            />
                        </div>
                    </div>
                    <DiscoveryMap
                        v-show="mapVisible"
                        id="results-map"
                        :listings="results"
                        :selected-id="mapSelection"
                        :highlighted-id="mapHighlight"
                        @select="selectMapListing($event)"
                        @highlight="highlightListing"
                        @locate="selectMapListing($event, 'list')"
                    />
                </div>
                <div v-else class="empty-state">
                    <h2>A little more room in your search?</h2>
                    <p>
                        No spaces match these filters. Try another area or a
                        higher budget.
                    </p>
                    <Button
                        class="primary-button"
                        @click="
                            scenario = 'normal';
                            go('results', { purpose: filters.purpose });
                        "
                        >Reset search</Button
                    >
                </div>
                <nav
                    v-if="pages > 1"
                    class="pagination"
                    aria-label="Results pages"
                >
                    <button
                        v-for="number in pages"
                        :key="number"
                        :aria-current="
                            number === filters.page ? 'page' : undefined
                        "
                        @click="searchSpaces(number)"
                    >
                        {{ number }}
                    </button>
                </nav></template
            >
        </section>

        <section
            v-else-if="['detail', 'enquiry', 'report'].includes(screen)"
            class="wrap page-section"
        >
            <template v-if="!selected || (!publiclyVisible && !unavailable)"
                ><p class="eyebrow">404 · Listing not found</p>
                <h1 id="prototype-heading" tabindex="-1">
                    That space isn’t here.
                </h1>
                <p>It may have moved or may not be publicly available.</p>
                <Button class="primary-button" @click="go('results')"
                    >Explore available spaces</Button
                ></template
            >
            <template v-else-if="unavailable"
                ><p class="eyebrow">No longer available</p>
                <h1 id="prototype-heading" tabindex="-1">
                    This space has a new chapter.
                </h1>
                <p>
                    This listing is {{ selected.status }} and is no longer
                    accepting enquiries.
                </p>
                <Button class="primary-button" @click="go('results')"
                    >Find another space</Button
                ></template
            >
            <template v-else-if="screen === 'detail'">
                <a
                    :href="href('results', { ...filters })"
                    @click.prevent="go('results', { ...filters })"
                    >← Back to spaces</a
                >
                <div class="detail-top">
                    <div>
                        <p class="eyebrow">
                            {{ selected.kind }} · For {{ selected.purpose }}
                        </p>
                        <h1 id="prototype-heading" tabindex="-1">
                            {{ selected.title }}
                        </h1>
                        <p class="muted">
                            {{ selected.area }}, Demo City · Approximate area
                        </p>
                    </div>
                    <p class="detail-price">
                        <PriceDisplay
                            :price="selected.price"
                            :purpose="selected.purpose"
                        />
                    </p>
                </div>
                <button
                    class="detail-gallery"
                    aria-label="Open property photo gallery"
                    @click="galleryOpen = true"
                >
                    <img
                        :src="selected.photos[0]"
                        :alt="`Illustrative ${selected.kind} exterior`"
                        width="1536"
                        height="1024"
                    /><span
                        >View {{ selected.photos.length }}
                        {{ selected.photos.length === 1 ? 'photo' : 'photos' }}
                        ↗</span
                    >
                </button>
                <div class="detail-columns">
                    <div>
                        <dl class="facts">
                            <template v-if="selected.kind === 'house'"
                                ><div>
                                    <dt>Bedrooms</dt>
                                    <dd>{{ selected.beds }}</dd>
                                </div>
                                <div>
                                    <dt>Bathrooms</dt>
                                    <dd>{{ selected.baths }}</dd>
                                </div>
                                <div>
                                    <dt>Furnishing</dt>
                                    <dd>{{ selected.furnishing }}</dd>
                                </div></template
                            >
                            <div>
                                <dt>Area</dt>
                                <dd>{{ selected.size }} m²</dd>
                            </div>
                        </dl>
                        <h2>A little about this space</h2>
                        <p class="body-copy">{{ selected.description }}</p>
                        <h2>Before you make a decision</h2>
                        <p class="body-copy">
                            Ask about availability, all fees and the terms of
                            the offer. View the property and carry out your own
                            checks. Listing review does not verify ownership or
                            title.
                        </p>
                        <button
                            class="text-button"
                            @click="
                                go('report', {
                                    ...filters,
                                    listing: selected.id,
                                })
                            "
                        >
                            Report this listing
                        </button>
                    </div>
                    <aside class="enquiry-card">
                        <p class="eyebrow">
                            Listed by
                            {{
                                selected.owner === 'owner'
                                    ? 'an owner'
                                    : 'an agent'
                            }}
                        </p>
                        <h2>
                            {{
                                selected.owner === 'owner'
                                    ? 'Demo Owner A'
                                    : 'Demo Agent B'
                            }}
                        </h2>
                        <p>
                            Interested? Ask a question or arrange a viewing
                            directly with the publisher.
                        </p>
                        <Button
                            class="primary-button"
                            @click="
                                go('enquiry', {
                                    ...filters,
                                    listing: selected.id,
                                })
                            "
                            >Enquire about this space</Button
                        >
                        <p class="small muted">
                            An enquiry is not a booking. SeeSpace does not
                            collect payments.
                        </p>
                    </aside>
                </div>
            </template>
            <template v-else-if="receipt"
                ><div class="narrow">
                    <p class="eyebrow">{{ receipt }}</p>
                    <h1 id="prototype-heading" tabindex="-1">
                        {{
                            screen === 'enquiry'
                                ? 'Your enquiry is saved.'
                                : 'Thank you for letting us know.'
                        }}
                    </h1>
                    <p>
                        {{
                            screen === 'enquiry'
                                ? 'The sample enquiry is in the publisher inbox. Notification delivery is separate and has not been confirmed. This is not a booking.'
                                : 'Your sample report is in the operations queue for review.'
                        }}
                    </p>
                    <p class="notice">
                        Prototype only: nothing was sent or saved to a server.
                    </p>
                    <Button
                        class="primary-button"
                        @click="
                            go('detail', { ...filters, listing: selected.id })
                        "
                        >Back to the space</Button
                    >
                </div></template
            >
            <template v-else
                ><div class="narrow">
                    <a
                        :href="
                            href('detail', { ...filters, listing: selected.id })
                        "
                        @click.prevent="
                            go('detail', { ...filters, listing: selected.id })
                        "
                        >← {{ selected.title }}</a
                    >
                    <p class="eyebrow">
                        {{ selected.area }} ·
                        <PriceDisplay
                            :price="selected.price"
                            :purpose="selected.purpose"
                        />
                    </p>
                    <h1 id="prototype-heading" tabindex="-1">
                        {{
                            screen === 'enquiry'
                                ? 'Let’s start a conversation.'
                                : 'Something doesn’t look right?'
                        }}
                    </h1>
                    <p class="notice">
                        Use fictional details only. Input stays in this open tab
                        and disappears on refresh.
                    </p>
                    <form
                        v-if="screen === 'enquiry'"
                        class="stack-form"
                        novalidate
                        @submit.prevent="submitEnquiry"
                    >
                        <div>
                            <label for="enquiry-name">Your name</label
                            ><input
                                id="enquiry-name"
                                v-model="form.name"
                                autocomplete="name"
                                required
                                :aria-invalid="!!errors.name"
                                aria-describedby="name-error"
                            />
                            <p id="name-error" class="field-error">
                                {{ errors.name }}
                            </p>
                        </div>
                        <div>
                            <label for="enquiry-email">Email address</label
                            ><input
                                id="enquiry-email"
                                v-model="form.email"
                                type="email"
                                autocomplete="email"
                                placeholder="seeker@example.invalid"
                                required
                                :aria-invalid="!!errors.email"
                                aria-describedby="email-error"
                            />
                            <p id="email-error" class="field-error">
                                {{ errors.email }}
                            </p>
                        </div>
                        <div>
                            <label for="enquiry-message"
                                >What would you like to know?</label
                            ><textarea
                                id="enquiry-message"
                                v-model="form.message"
                                rows="5"
                                required
                                minlength="10"
                                :aria-invalid="!!errors.message"
                                aria-describedby="message-error"
                            />
                            <p id="message-error" class="field-error">
                                {{ errors.message }}
                            </p>
                        </div>
                        <div>
                            <label class="check-label" for="enquiry-consent"
                                ><input
                                    id="enquiry-consent"
                                    v-model="form.consent"
                                    type="checkbox"
                                    required
                                    :aria-invalid="!!errors.consent"
                                    aria-describedby="consent-error"
                                />Share this enquiry with the listing publisher
                                so they can respond.</label
                            >
                            <p id="consent-error" class="field-error">
                                {{ errors.consent }}
                            </p>
                        </div>
                        <Button
                            type="submit"
                            class="primary-button"
                            :disabled="busy"
                            >{{
                                busy ? 'Saving enquiry…' : 'Send sample enquiry'
                            }}</Button
                        >
                    </form>
                    <form
                        v-else
                        class="stack-form"
                        novalidate
                        @submit.prevent="submitReport"
                    >
                        <div>
                            <label for="report-reason"
                                >What is the concern?</label
                            ><select id="report-reason" v-model="form.reason">
                                <option>Incorrect information</option>
                                <option>Suspicious listing</option>
                                <option>Already unavailable</option>
                                <option>Something else</option>
                            </select>
                        </div>
                        <div>
                            <label for="report-detail"
                                >Tell us a little more</label
                            ><textarea
                                id="report-detail"
                                v-model="form.detail"
                                rows="5"
                                required
                                minlength="10"
                                :aria-invalid="!!errors.detail"
                                aria-describedby="report-error"
                            />
                            <p id="report-error" class="field-error">
                                {{ errors.detail }}
                            </p>
                        </div>
                        <Button
                            type="submit"
                            class="primary-button"
                            :disabled="busy"
                            >{{
                                busy ? 'Saving report…' : 'Send sample report'
                            }}</Button
                        >
                    </form>
                </div></template
            >
        </section>

        <section
            v-else-if="screen === 'onboarding'"
            class="wrap page-section narrow"
        >
            <p class="eyebrow">A good listing starts with you</p>
            <h1 id="prototype-heading" tabindex="-1">
                Make room for<br />a new beginning.
            </h1>
            <p>
                Owners and authorised agents can prepare listings. Publisher
                approval and each listing review are separate steps.
            </p>
            <p class="notice">
                This application is a simulation. Marketplace roles are separate
                from your real account’s team roles.
            </p>
            <form
                class="stack-form"
                @submit.prevent="
                    perform(() => {
                        role = applicant;
                        state.publisherApproved[applicant] = false;
                        state.pendingApplication.value = true;
                        message =
                            'Application received in the demo. An operator can review it under Publisher access.';
                    })
                "
            >
                <div>
                    <label for="publisher-kind">I am listing as</label
                    ><select id="publisher-kind" v-model="applicant">
                        <option value="owner">Property owner</option>
                        <option value="agent">Authorised agent</option>
                    </select>
                </div>
                <label class="check-label" for="authority-confirm"
                    ><input id="authority-confirm" type="checkbox" required />I
                    have authority to advertise this property.</label
                ><Button
                    type="submit"
                    class="primary-button"
                    :disabled="busy || state.pendingApplication.value"
                    >{{
                        state.pendingApplication.value
                            ? 'Application awaiting review'
                            : 'Submit sample application'
                    }}</Button
                ><Button
                    v-if="
                        (role === 'owner' || role === 'agent') &&
                        state.publisherApproved[role]
                    "
                    type="button"
                    class="secondary-button"
                    @click="go('listings')"
                    >Open publisher workspace</Button
                >
            </form>
        </section>

        <section v-else class="wrap page-section narrow">
            <p class="eyebrow">SeeSpace · Design review</p>
            <h1 id="prototype-heading" tabindex="-1">
                {{
                    screen === 'help'
                        ? 'A little guidance.'
                        : screen === 'privacy'
                          ? 'Your privacy matters.'
                          : screen === 'terms'
                            ? 'Before you use SeeSpace.'
                            : 'Page not found.'
                }}
            </h1>
            <p v-if="screen === 'help'">
                Search for houses or land, read the listing and send a private
                enquiry. The publisher can help you arrange a viewing. For
                concerns, use “Report this listing”.
            </p>
            <p v-else-if="screen === 'privacy'">
                Draft notice: enquiry contact details belong in the private
                publisher inbox, not on public listings. Retention, reply
                channels, operator identity and disclosure details remain
                subject to approval (D01, D07, D10).
            </p>
            <p v-else-if="screen === 'terms'">
                Draft terms: this prototype does not arrange bookings, collect
                payments or verify property ownership. Operator identity,
                commercial terms and legal disclosures require approval before
                launch.
            </p>
            <p v-else>The requested page is not part of this review.</p>
            <Button class="primary-button" @click="go('home')"
                >Back to SeeSpace</Button
            >
        </section>

        <PrototypeModal
            :open="filterOpen"
            title="Find your kind of space"
            @close="closeFilters"
            ><form class="stack-form" @submit.prevent="searchSpaces()">
                <div class="form-grid">
                    <div>
                        <label for="filter-purpose">I want to</label
                        ><select id="filter-purpose" v-model="search.purpose">
                            <option value="rent">Rent</option>
                            <option value="sale">Buy</option>
                        </select>
                    </div>
                    <div>
                        <label for="filter-kind">Property type</label
                        ><select id="filter-kind" v-model="search.kind">
                            <option value="all">Houses &amp; land</option>
                            <option value="house">Houses</option>
                            <option value="land">Land</option>
                        </select>
                    </div>
                </div>
                <div>
                    <label for="filter-area">Area in Demo City</label
                    ><input id="filter-area" v-model="search.area" />
                </div>
                <div class="form-grid">
                    <div>
                        <label for="filter-maximum"
                            >Maximum price (NGN{{
                                search.purpose === 'rent'
                                    ? ' / month'
                                    : ' total'
                            }})</label
                        ><input
                            id="filter-maximum"
                            v-model="search.maximum"
                            type="number"
                            min="0"
                        />
                    </div>
                    <div v-if="search.kind !== 'land'">
                        <label for="filter-beds">Minimum bedrooms</label
                        ><select id="filter-beds" v-model="search.beds">
                            <option value="">Any</option>
                            <option value="1">1+</option>
                            <option value="2">2+</option>
                            <option value="3">3+</option>
                            <option value="4">4+</option>
                        </select>
                    </div>
                </div>
                <div>
                    <label for="filter-sort">Sort by</label
                    ><select id="filter-sort" v-model="search.sort">
                        <option value="newest">Newest first</option>
                        <option value="price-low">Price: low to high</option>
                        <option value="price-high">Price: high to low</option>
                    </select>
                </div>
                <Button class="primary-button" type="submit"
                    >Show spaces</Button
                >
            </form></PrototypeModal
        >
        <PrototypeModal
            :open="galleryOpen"
            title="Property photos"
            @close="galleryOpen = false"
            ><template v-if="selected"
                ><img
                    class="gallery-image"
                    :src="selected.photos[photoIndex]"
                    :alt="`Illustrative ${selected.kind}, photo ${photoIndex + 1}`"
                />
                <div class="section-heading">
                    <button
                        :disabled="photoIndex === 0"
                        class="text-button"
                        @click="photoIndex--"
                    >
                        Previous</button
                    ><span
                        >{{ photoIndex + 1 }} of
                        {{ selected.photos.length }}</span
                    ><button
                        :disabled="photoIndex >= selected.photos.length - 1"
                        class="text-button"
                        @click="photoIndex++"
                    >
                        Next
                    </button>
                </div>
                <p class="small muted">
                    Generated sample photography; no real property is
                    advertised.
                </p></template
            ></PrototypeModal
        >
    </div>
</template>
