<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue';
import { Button } from '@/components/ui/button';
import { photos, priceLabel, publisherScreens } from './model';
import type { Listing, ListingStatus } from './model';
import PrototypeModal from './PrototypeModal.vue';
import EditorStepper from './EditorStepper.vue';
import PriceDisplay from './PriceDisplay.vue';
import { usePrototype } from './usePrototype';
const state = usePrototype();
const {
    role,
    selected,
    screen,
    listings,
    enquiries,
    scenario,
    message,
    busy,
    canEdit,
    perform,
    update,
    go,
    publisherApproved,
    publisherSuspended,
} = state;
const tab = ref<ListingStatus | 'all'>('all');
const drafts = reactive<Record<string, Listing>>({});
const step = ref(1);
const errors = ref<Record<string, string>>({});
const confirmation = ref<'withdrawn' | 'rented' | 'sold' | null>(null);
const active = computed(() => role.value === 'owner' || role.value === 'agent');
const ownListings = computed(() =>
    listings.value.filter(
        (item) =>
            item.owner === role.value &&
            (tab.value === 'all' || item.status === tab.value),
    ),
);
const ownEnquiries = computed(() =>
    enquiries.value.filter((item) =>
        listings.value.some(
            (listing) => listing.id === item.listingId && canEdit(listing),
        ),
    ),
);
watch(
    selected,
    (item) => {
        if (item && !drafts[item.id])
            drafts[item.id] = {
                ...item,
                photos: [...item.photos],
                history: [...item.history],
            };
        step.value = 1;
        errors.value = {};
    },
    { immediate: true },
);
const draft = computed(() =>
    selected.value ? drafts[selected.value.id] : undefined,
);
const blocked = computed(
    () =>
        !active.value ||
        (role.value === 'agent' && scenario.value === 'revoked') ||
        ((role.value === 'owner' || role.value === 'agent') &&
            publisherSuspended[role.value]),
);
const steps = [
    'The basics',
    'Location & price',
    'Property details',
    'Photos',
    'Review',
];
function validate() {
    const item = draft.value;
    errors.value = {};
    if (!item) return false;
    if (!item.title.trim()) errors.value.title = 'Add a clear listing title.';
    if (!item.area.trim()) errors.value.area = 'Add the approximate area.';
    if (!Number.isFinite(item.price) || item.price <= 0)
        errors.value.price = 'Enter a price greater than zero.';
    if (!Number.isFinite(item.size) || item.size <= 0)
        errors.value.size = 'Enter the area in square metres.';
    if (item.description.trim().length < 20)
        errors.value.description =
            'Describe the space in at least 20 characters.';
    if (
        item.kind === 'house' &&
        (!Number.isInteger(item.beds) || item.beds < 1)
    )
        errors.value.beds = 'Enter at least one bedroom as a whole number.';
    if (
        item.kind === 'house' &&
        (!Number.isInteger(item.baths) || item.baths < 0)
    )
        errors.value.baths = 'Enter bathrooms as a nonnegative whole number.';
    if (!item.photos.length)
        errors.value.photos = 'Add at least one sample photo.';
    return Object.keys(errors.value).length === 0;
}
function changeKind(value: string) {
    const item = draft.value;
    if (!item) return;
    const base = {
        id: item.id,
        title: item.title,
        purpose: item.purpose,
        price: item.price,
        area: item.area,
        size: item.size,
        description: item.description,
        status: item.status,
        owner: item.owner,
        photos: item.photos,
        revision: item.revision,
        feedback: item.feedback,
        history: item.history,
    };
    drafts[item.id] =
        value === 'land'
            ? { ...base, kind: 'land' }
            : {
                  ...base,
                  kind: 'house',
                  beds: 1,
                  baths: 1,
                  furnishing: 'Unfurnished',
              };
}
function save(submit: boolean) {
    const item = draft.value;
    const current = selected.value;
    if (!item || !current || !canEdit(current) || busy.value) return;
    if (submit && !validate()) {
        message.value =
            'Please complete the highlighted fields before submitting.';
        step.value = 5;
        return;
    }
    if (submit && !publisherApproved[item.owner]) {
        message.value =
            'Your publisher application must be approved before submission.';
        return;
    }
    if (scenario.value === 'stale' || item.revision !== current.revision) {
        message.value =
            'This draft has changed since you opened it. Your input is kept. Load the latest revision before trying again.';
        return;
    }
    perform(() => {
        if (!canEdit(current)) {
            message.value = 'Your access changed. This draft was not saved.';
            return;
        }
        const next: Listing = {
            ...item,
            photos: [...item.photos],
            revision: current.revision + 1,
            status: submit ? 'pending' : 'draft',
            history: [...current.history],
        };
        update(
            next,
            next.status,
            submit
                ? 'Submitted for review. It is not publicly visible.'
                : 'Draft saved in this browser tab.',
        );
        const at = listings.value.findIndex((row) => row.id === current.id);
        listings.value[at] = next;
        drafts[next.id] = {
            ...next,
            photos: [...next.photos],
            history: [...next.history],
        };
        if (submit) go('listings');
    });
}
function reload() {
    const item = selected.value;
    if (!item) return;
    drafts[item.id] = {
        ...item,
        photos: [...item.photos],
        history: [...item.history],
    };
    scenario.value = 'normal';
    message.value =
        'Latest sample revision loaded. Unsaved changes were replaced.';
}
function addPhoto() {
    if (!draft.value || busy.value) return;
    if (scenario.value === 'upload-failure') {
        errors.value.photos =
            'The sample photo could not be added. Your other changes are safe. Retry when ready.';
        return;
    }
    const item = draft.value;
    perform(() => {
        item.photos.push(
            item.kind === 'land'
                ? photos.land
                : item.photos.length
                  ? photos.family
                  : photos.courtyard,
        );
        errors.value.photos = '';
    });
}
function movePhoto(index: number, offset: number) {
    const values = draft.value?.photos;
    if (!values) return;
    const value = values[index];
    if (!value || index + offset < 0 || index + offset >= values.length) return;
    values.splice(index, 1);
    values.splice(index + offset, 0, value);
    message.value = `Photo moved to position ${index + offset + 1}.`;
}
function availability() {
    const status = confirmation.value;
    const item = selected.value;
    if (!status || !item || !canEdit(item)) return;
    perform(() => {
        if (!canEdit(item)) return;
        update(item, status, `Marked ${status}. Public enquiries are closed.`);
        confirmation.value = null;
    });
}
</script>

<template>
    <section v-if="publisherScreens.includes(screen)" class="workspace-content">
        <template v-if="blocked"
            ><p class="eyebrow">403 · Access unavailable</p>
            <h1 id="prototype-heading" tabindex="-1">
                This workspace isn’t available.
            </h1>
            <p>
                {{
                    scenario === 'revoked'
                        ? 'The sample agent mandate has been revoked. Editing and enquiries are no longer accessible.'
                        : 'Choose an authorised sample publisher in review controls to explore their workspace.'
                }}
            </p>
            <Button class="secondary-button" @click="go('home')"
                >Return to public spaces</Button
            ></template
        >
        <template v-else-if="screen === 'listings'"
            ><p class="eyebrow">
                Publisher workspace ·
                {{ role === 'owner' ? 'Demo Owner A' : 'Demo Agent B' }}
            </p>
            <div class="section-heading">
                <div>
                    <h1 id="prototype-heading" tabindex="-1">
                        Room for your listings.
                    </h1>
                    <p class="muted">
                        Keep every space up to date, from first draft to its
                        next chapter.
                    </p>
                </div>
                <Button class="primary-button" @click="state.newDraft()"
                    >Create listing +</Button
                >
            </div>
            <p
                v-if="!publisherApproved[role === 'agent' ? 'agent' : 'owner']"
                class="notice"
            >
                Your publisher application awaits approval. You can prepare
                drafts.
            </p>
            <div class="status-tabs" aria-label="Filter listings">
                <button
                    v-for="status in [
                        'all',
                        'draft',
                        'pending',
                        'published',
                        'rejected',
                        'withdrawn',
                        'rented',
                        'sold',
                        'suspended',
                    ] as const"
                    :key="status"
                    :aria-pressed="tab === status"
                    @click="tab = status"
                >
                    {{ status === 'all' ? 'All listings' : status }}
                </button>
            </div>
            <div v-if="!ownListings.length" class="empty-state">
                <h2>No {{ tab === 'all' ? '' : tab }} listings yet.</h2>
                <p>Your next listing starts with a few details.</p>
                <Button class="primary-button" @click="state.newDraft()"
                    >Start a draft</Button
                >
            </div>
            <div
                v-for="item in ownListings"
                :key="item.id"
                class="workspace-row"
            >
                <img
                    v-if="item.photos[0]"
                    :src="item.photos[0]"
                    alt=""
                    width="160"
                    height="110"
                />
                <div class="row-main">
                    <span class="status-badge">{{ item.status }}</span>
                    <h2>{{ item.title || 'Untitled draft' }}</h2>
                    <p class="muted">
                        {{ item.id }} · {{ item.area || 'Area needed' }} ·
                        {{ priceLabel(item) }}
                    </p>
                    <p v-if="item.feedback" class="feedback">
                        Review feedback: {{ item.feedback }}
                    </p>
                </div>
                <Button
                    class="secondary-button"
                    @click="go('editor', { listing: item.id })"
                    >Manage listing</Button
                >
            </div></template
        >

        <template v-else-if="screen === 'inbox'"
            ><p class="eyebrow">Private publisher inbox</p>
            <h1 id="prototype-heading" tabindex="-1">
                A conversation starts here.
            </h1>
            <p class="muted">
                Enquiries are saved separately from email delivery. No real
                messages are sent.
            </p>
            <div v-if="!ownEnquiries.length" class="empty-state">
                <h2>No enquiries yet.</h2>
                <p>
                    Public enquiries about your available spaces will appear
                    here.
                </p>
                <Button class="secondary-button" @click="go('home')"
                    >Explore the public journey</Button
                >
            </div>
            <article
                v-for="enquiry in ownEnquiries"
                :key="enquiry.id"
                class="inbox-item"
            >
                <div class="section-heading">
                    <h2>{{ enquiry.name }}</h2>
                    <span class="status-badge">{{
                        enquiry.read ? 'Read' : 'New'
                    }}</span>
                </div>
                <p>
                    {{ enquiry.id }} · {{ enquiry.listingId }} · Notification
                    {{ enquiry.delivery }}
                </p>
                <p class="contact-line">{{ enquiry.email }}</p>
                <p class="body-copy">{{ enquiry.message }}</p>
                <button
                    class="text-button"
                    @click="enquiry.read = !enquiry.read"
                >
                    Mark {{ enquiry.read ? 'unread' : 'read' }}
                </button>
                <p class="small muted">
                    Reply channel is a pending product decision (D07). This
                    prototype does not send replies.
                </p>
            </article></template
        >

        <template v-else-if="!selected || !draft || !canEdit(selected)"
            ><p class="eyebrow">403 · Listing access</p>
            <h1 id="prototype-heading" tabindex="-1">
                This listing belongs to another publisher.
            </h1>
            <p>
                Private draft details and enquiries aren’t available in this
                workspace.
            </p></template
        >
        <template v-else>
            <button class="text-button" @click="go('listings')">
                ← Your listings
            </button>
            <p class="eyebrow">
                {{ selected.id }} · Revision {{ selected.revision }} ·
                {{ selected.status }}
            </p>
            <h1 id="prototype-heading" tabindex="-1">
                {{
                    screen === 'preview'
                        ? 'One last look.'
                        : selected.title || 'A fresh space to share.'
                }}
            </h1>
            <p class="notice">
                Changes remain in this open tab, including when you move between
                prototype screens. Refresh resets them. Saving an edited live
                listing hides it in this simulation; D05 revision policy is
                still open.
            </p>
            <p v-if="selected.feedback" class="feedback">
                Review feedback: {{ selected.feedback }}
            </p>
            <div
                v-if="
                    selected.status === 'pending' ||
                    selected.status === 'suspended'
                "
                class="notice"
            >
                <h2>
                    {{
                        selected.status === 'pending'
                            ? 'This revision is in review.'
                            : 'This listing is suspended.'
                    }}
                </h2>
                <p>
                    {{
                        selected.status === 'pending'
                            ? 'The operator reviews this exact revision. Editing is paused until a decision or withdrawal.'
                            : 'Contact the operator for review. Publisher editing is paused.'
                    }}
                </p>
                <Button
                    v-if="selected.status === 'pending'"
                    class="secondary-button"
                    @click="confirmation = 'withdrawn'"
                    >Withdraw submission</Button
                >
            </div>
            <template v-else
                ><EditorStepper
                    :current="step"
                    :steps="steps"
                    @select="
                        step = $event;
                        if (screen === 'preview')
                            go('editor', { listing: selected.id });
                    "
                />
                <form
                    class="editor-form stack-form"
                    @submit.prevent="save(false)"
                >
                    <template v-if="step === 1 && screen !== 'preview'"
                        ><h2>The basics</h2>
                        <div>
                            <label for="listing-title">Listing title</label
                            ><input
                                id="listing-title"
                                v-model="draft.title"
                                :aria-invalid="!!errors.title"
                                aria-describedby="title-error"
                            />
                            <p id="title-error" class="field-error">
                                {{ errors.title }}
                            </p>
                        </div>
                        <div class="form-grid">
                            <div>
                                <label for="listing-kind">Property type</label
                                ><select
                                    id="listing-kind"
                                    :value="draft.kind"
                                    @change="
                                        changeKind(
                                            ($event.target as HTMLSelectElement)
                                                .value,
                                        )
                                    "
                                >
                                    <option value="house">House</option>
                                    <option value="land">Land</option>
                                </select>
                            </div>
                            <div>
                                <label for="listing-purpose">Offer</label
                                ><select
                                    id="listing-purpose"
                                    v-model="draft.purpose"
                                >
                                    <option value="rent">For rent</option>
                                    <option value="sale">For sale</option>
                                </select>
                            </div>
                        </div></template
                    >
                    <template v-else-if="step === 2 && screen !== 'preview'"
                        ><h2>Location &amp; price</h2>
                        <div>
                            <label for="listing-area"
                                >Approximate area in Demo City</label
                            ><input
                                id="listing-area"
                                v-model="draft.area"
                                :aria-invalid="!!errors.area"
                                aria-describedby="area-error"
                            />
                            <p id="area-error" class="field-error">
                                {{ errors.area }}
                            </p>
                        </div>
                        <div>
                            <label for="listing-price"
                                >Price in NGN
                                {{
                                    draft.purpose === 'rent'
                                        ? 'per month'
                                        : '(total)'
                                }}</label
                            ><input
                                id="listing-price"
                                v-model.number="draft.price"
                                type="number"
                                min="1"
                                :aria-invalid="!!errors.price"
                                aria-describedby="price-error"
                            />
                            <p id="price-error" class="field-error">
                                {{ errors.price }}
                            </p>
                        </div>
                        <p class="small muted">
                            Currency, rent periods and fee rules shown here are
                            demo assumptions (D03).
                        </p></template
                    >
                    <template v-else-if="step === 3 && screen !== 'preview'"
                        ><h2>A little more detail</h2>
                        <div class="form-grid">
                            <div>
                                <label for="listing-size">Area (m²)</label
                                ><input
                                    id="listing-size"
                                    v-model.number="draft.size"
                                    type="number"
                                    min="1"
                                    :aria-invalid="!!errors.size"
                                    aria-describedby="size-error"
                                />
                                <p id="size-error" class="field-error">
                                    {{ errors.size }}
                                </p>
                            </div>
                            <template v-if="draft.kind === 'house'"
                                ><div>
                                    <label for="listing-beds">Bedrooms</label
                                    ><input
                                        id="listing-beds"
                                        v-model.number="draft.beds"
                                        type="number"
                                        min="1"
                                    />
                                </div>
                                <div>
                                    <label for="listing-baths">Bathrooms</label
                                    ><input
                                        id="listing-baths"
                                        v-model.number="draft.baths"
                                        type="number"
                                        min="0"
                                    />
                                </div>
                                <div>
                                    <label for="listing-furnishing"
                                        >Furnishing</label
                                    ><select
                                        id="listing-furnishing"
                                        v-model="draft.furnishing"
                                    >
                                        <option>Unfurnished</option>
                                        <option>Semi-furnished</option>
                                        <option>Furnished</option>
                                    </select>
                                </div></template
                            >
                        </div>
                        <div>
                            <label for="listing-description"
                                >Describe the space</label
                            ><textarea
                                id="listing-description"
                                v-model="draft.description"
                                rows="6"
                                :aria-invalid="!!errors.description"
                                aria-describedby="description-error"
                            />
                            <p id="description-error" class="field-error">
                                {{ errors.description }}
                            </p>
                        </div></template
                    >
                    <template v-else-if="step === 4 && screen !== 'preview'"
                        ><h2>Make a good first impression.</h2>
                        <p>
                            Use the supplied fictional photos to try adding,
                            removing and ordering images. No device files are
                            read or uploaded.
                        </p>
                        <div class="photo-uploader">
                            <Button
                                type="button"
                                class="secondary-button"
                                :disabled="busy || draft.photos.length >= 5"
                                @click="addPhoto"
                                >{{
                                    busy
                                        ? 'Adding sample photo…'
                                        : 'Add sample photo +'
                                }}</Button
                            >
                            <p class="small">
                                Review limit: 5 sample photos. Production upload
                                limits remain open (D11).
                            </p>
                            <p class="field-error" role="status">
                                {{ errors.photos }}
                            </p>
                            <Button
                                v-if="
                                    scenario === 'upload-failure' &&
                                    errors.photos
                                "
                                type="button"
                                class="secondary-button"
                                @click="
                                    scenario = 'normal';
                                    addPhoto();
                                "
                                >Retry photo</Button
                            >
                        </div>
                        <ol class="upload-list">
                            <li
                                v-for="(photo, index) in draft.photos"
                                :key="`${index}-${photo}`"
                            >
                                <img
                                    :src="photo"
                                    :alt="`Sample photo ${index + 1}`"
                                    width="120"
                                    height="80"
                                />
                                <div>
                                    <p>
                                        {{
                                            index === 0
                                                ? 'Cover photo'
                                                : `Photo ${index + 1}`
                                        }}
                                    </p>
                                    <div class="button-row">
                                        <button
                                            type="button"
                                            class="text-button"
                                            :disabled="index === 0"
                                            :aria-label="`Move photo ${index + 1} earlier`"
                                            @click="movePhoto(index, -1)"
                                        >
                                            Move earlier</button
                                        ><button
                                            type="button"
                                            class="text-button"
                                            :disabled="
                                                index ===
                                                draft.photos.length - 1
                                            "
                                            :aria-label="`Move photo ${index + 1} later`"
                                            @click="movePhoto(index, 1)"
                                        >
                                            Move later</button
                                        ><button
                                            type="button"
                                            class="text-button"
                                            :aria-label="`Remove photo ${index + 1}`"
                                            @click="
                                                draft.photos.splice(index, 1)
                                            "
                                        >
                                            Remove
                                        </button>
                                    </div>
                                </div>
                            </li>
                        </ol></template
                    >
                    <template v-else
                        ><h2>{{ draft.title || 'Untitled draft' }}</h2>
                        <img
                            v-if="draft.photos[0]"
                            class="preview-photo"
                            :src="draft.photos[0]"
                            alt="Illustrative cover photo"
                        />
                        <p class="detail-price">
                            <PriceDisplay
                                :price="draft.price"
                                :purpose="draft.purpose"
                            />
                        </p>
                        <p>
                            {{ draft.kind }} ·
                            {{ draft.area || 'Area needed' }} ·
                            {{ draft.size }} m²<template
                                v-if="draft.kind === 'house'"
                            >
                                · {{ draft.beds }} beds ·
                                {{ draft.baths }} baths</template
                            >
                        </p>
                        <p class="body-copy">
                            {{
                                draft.description || 'A description is needed.'
                            }}
                        </p>
                        <div
                            v-if="Object.keys(errors).length"
                            class="feedback"
                            role="alert"
                        >
                            <h3>Before you submit</h3>
                            <ul>
                                <li
                                    v-for="error in Object.values(errors)"
                                    :key="error"
                                >
                                    {{ error }}
                                </li>
                            </ul>
                        </div>
                        <p class="muted">
                            This is a private preview. Submission sends this
                            exact revision to the review queue.
                        </p></template
                    >
                    <div class="editor-actions">
                        <Button
                            type="submit"
                            class="secondary-button"
                            :disabled="busy"
                            >{{ busy ? 'Saving…' : 'Save draft' }}</Button
                        ><Button
                            v-if="step < 5 && screen !== 'preview'"
                            type="button"
                            class="primary-button"
                            @click="step++"
                            >Continue →</Button
                        ><Button
                            v-else
                            type="button"
                            class="primary-button"
                            :disabled="busy"
                            @click="save(true)"
                            >Submit for review</Button
                        ><button
                            type="button"
                            class="text-button"
                            @click="go('preview', { listing: selected.id })"
                        >
                            Preview
                        </button>
                    </div>
                    <Button
                        v-if="scenario === 'stale'"
                        type="button"
                        class="secondary-button"
                        @click="reload"
                        >Discard input &amp; load latest revision</Button
                    >
                </form>
                <section
                    v-if="selected.status === 'published'"
                    class="availability"
                >
                    <h2>Keep availability up to date</h2>
                    <p>
                        Closing a listing removes it from discovery and stops
                        new enquiries.
                    </p>
                    <div class="button-row">
                        <Button
                            class="secondary-button"
                            @click="
                                confirmation =
                                    selected.purpose === 'rent'
                                        ? 'rented'
                                        : 'sold'
                            "
                            >Mark
                            {{
                                selected.purpose === 'rent' ? 'rented' : 'sold'
                            }}</Button
                        ><button
                            class="text-button"
                            @click="confirmation = 'withdrawn'"
                        >
                            Withdraw listing
                        </button>
                    </div>
                </section>
            </template>
            <details class="history">
                <summary>Revision history</summary>
                <ol>
                    <li v-for="entry in selected.history" :key="entry">
                        {{ entry }}
                    </li>
                </ol>
            </details>
        </template>
        <PrototypeModal
            :open="confirmation !== null"
            title="Close this listing?"
            @close="confirmation = null"
            ><p>
                Marking this listing {{ confirmation }} removes it from public
                discovery and closes new enquiries.
            </p>
            <div class="button-row">
                <Button class="secondary-button" @click="confirmation = null"
                    >Keep listing</Button
                ><Button
                    class="primary-button"
                    :disabled="busy"
                    @click="availability"
                    >Confirm {{ confirmation }}</Button
                >
            </div></PrototypeModal
        >
    </section>
</template>
