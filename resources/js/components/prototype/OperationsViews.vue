<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import { Button } from '@/components/ui/button';
import { operationScreens } from './model';
import PriceDisplay from './PriceDisplay.vue';
import type { Listing } from './model';
import { usePrototype } from './usePrototype';
const state = usePrototype();
const {
    role,
    screen,
    listings,
    selected,
    scenario,
    message,
    busy,
    reports,
    enquiries,
    publisherApproved,
    publisherSuspended,
    pendingApplication,
    perform,
    update,
    go,
} = state;
const reason = ref('');
const reviewedRevision = ref(0);
watch(
    selected,
    (item) => {
        reviewedRevision.value = item?.revision ?? 0;
        reason.value = '';
    },
    { immediate: true },
);
const queue = computed(() =>
    listings.value.filter((item) => item.status === 'pending'),
);
function decide(approved: boolean) {
    const item = selected.value;
    if (!item || role.value !== 'operator' || busy.value) return;
    if (!approved && reason.value.trim().length < 10) {
        message.value =
            'Add clear feedback of at least 10 characters for the publisher.';
        return;
    }
    if (
        scenario.value === 'stale' ||
        reviewedRevision.value !== item.revision ||
        item.status !== 'pending'
    ) {
        message.value =
            'This submission changed. No decision was applied. Load the current revision and review it again.';
        return;
    }
    perform(() => {
        if (
            item.revision !== reviewedRevision.value ||
            item.status !== 'pending' ||
            role.value !== 'operator'
        ) {
            message.value =
                'The revision changed while saving. No decision was applied.';
            return;
        }
        if (
            approved &&
            (!publisherApproved[item.owner] || publisherSuspended[item.owner])
        ) {
            message.value =
                'Publisher approval and active access are required before publication.';
            return;
        }
        item.feedback = approved ? '' : reason.value.trim();
        update(
            item,
            approved ? 'published' : 'rejected',
            approved
                ? 'Exact reviewed revision approved for the sample public catalogue.'
                : `Changes requested: ${item.feedback}`,
        );
    });
}
function suspend(item: Listing) {
    if (role.value !== 'operator' || !reason.value.trim()) {
        message.value = 'Add a reason before changing listing availability.';
        return;
    }
    perform(() =>
        update(
            item,
            'suspended',
            `Suspended by sample operator: ${reason.value}`,
        ),
    );
}
function restore(item: Listing) {
    if (role.value !== 'operator') return;
    perform(() => {
        item.revision++;
        update(item, 'pending', 'Restored to review queue. Not yet public.');
    });
}
</script>
<template>
    <section
        v-if="operationScreens.includes(screen)"
        class="workspace-content operations-content"
    >
        <template v-if="role !== 'operator'"
            ><p class="eyebrow">403 · Internal workspace</p>
            <h1 id="prototype-heading" tabindex="-1">
                Operator access is required.
            </h1>
            <p>
                Use the sample operator in review controls to explore this
                simulated workspace.
            </p></template
        >
        <template v-else-if="screen === 'queue'"
            ><p class="eyebrow">Operations · Listings</p>
            <h1 id="prototype-heading" tabindex="-1">
                Ready for a careful look.
            </h1>
            <p class="muted">
                {{ queue.length }} submissions await a decision. Review the
                exact submitted revision.
            </p>
            <div v-if="!queue.length" class="empty-state">
                <h2>You’re up to date.</h2>
                <p>New submissions will appear here.</p>
            </div>
            <article v-for="item in queue" :key="item.id" class="workspace-row">
                <img v-if="item.photos[0]" :src="item.photos[0]" alt="" />
                <div class="row-main">
                    <span class="status-badge"
                        >Pending review · Revision {{ item.revision }}</span
                    >
                    <h2>{{ item.title }}</h2>
                    <p>
                        {{ item.id }} ·
                        {{
                            item.owner === 'owner'
                                ? 'Demo Owner A'
                                : 'Demo Agent B'
                        }}
                    </p>
                </div>
                <Button
                    class="primary-button"
                    @click="go('review', { listing: item.id })"
                    >Review submission</Button
                >
            </article></template
        >
        <template v-else-if="screen === 'review'"
            ><button class="text-button" @click="go('queue')">
                ← Review queue</button
            ><template v-if="selected"
                ><p class="eyebrow">
                    {{ selected.id }} · Reviewing revision
                    {{ reviewedRevision }}
                </p>
                <h1 id="prototype-heading" tabindex="-1">
                    {{ selected.title }}
                </h1>
                <div class="review-layout">
                    <div>
                        <img
                            v-if="selected.photos[0]"
                            class="preview-photo"
                            :src="selected.photos[0]"
                            alt="Illustrative property exterior"
                        />
                        <p class="detail-price">
                            <PriceDisplay
                                :price="selected.price"
                                :purpose="selected.purpose"
                            />
                        </p>
                        <p>
                            {{ selected.kind }} · {{ selected.area }} ·
                            {{ selected.size }} m²<template
                                v-if="selected.kind === 'house'"
                            >
                                · {{ selected.beds }} beds ·
                                {{ selected.baths }} baths</template
                            >
                        </p>
                        <p>{{ selected.description }}</p>
                        <h2>Decision history</h2>
                        <ol class="history-list">
                            <li v-for="entry in selected.history" :key="entry">
                                {{ entry }}
                            </li>
                        </ol>
                    </div>
                    <aside class="review-panel">
                        <h2>Review decision</h2>
                        <p class="status-badge">{{ selected.status }}</p>
                        <p>
                            Check clarity, completeness and publication
                            eligibility. Approval does not verify ownership or
                            title.
                        </p>
                        <div class="stack-form">
                            <div>
                                <label for="review-reason"
                                    >Feedback / reason</label
                                ><textarea
                                    id="review-reason"
                                    v-model="reason"
                                    rows="5"
                                    placeholder="Describe what the publisher needs to change"
                                />
                            </div>
                            <template v-if="selected.status === 'pending'"
                                ><Button
                                    class="primary-button"
                                    :disabled="busy"
                                    @click="decide(true)"
                                    >Approve revision
                                    {{ reviewedRevision }}</Button
                                ><Button
                                    class="secondary-button"
                                    :disabled="busy"
                                    @click="decide(false)"
                                    >Request changes</Button
                                ></template
                            ><Button
                                v-if="selected.status === 'published'"
                                class="secondary-button"
                                :disabled="busy"
                                @click="suspend(selected)"
                                >Suspend listing</Button
                            ><Button
                                v-if="selected.status === 'suspended'"
                                class="secondary-button"
                                :disabled="busy"
                                @click="restore(selected)"
                                >Restore to review</Button
                            ><Button
                                v-if="scenario === 'stale'"
                                class="secondary-button"
                                @click="
                                    reviewedRevision = selected.revision;
                                    scenario = 'normal';
                                    message =
                                        'Current revision loaded. Review before deciding.';
                                "
                                >Load current revision</Button
                            >
                        </div>
                    </aside>
                </div></template
            ><template v-else
                ><h1 id="prototype-heading" tabindex="-1">
                    Submission not found.
                </h1></template
            ></template
        >
        <template v-else-if="screen === 'reports'"
            ><p class="eyebrow">Operations · Trust &amp; safety</p>
            <h1 id="prototype-heading" tabindex="-1">Listen. Review. Act.</h1>
            <p class="muted">
                Reports are concerns to investigate, not automatic proof of a
                violation.
            </p>
            <div v-if="!reports.length" class="empty-state">
                <h2>No reports to review.</h2>
            </div>
            <article
                v-for="report in reports"
                :key="report.id"
                class="inbox-item"
            >
                <div class="section-heading">
                    <h2>{{ report.reason }}</h2>
                    <span class="status-badge">{{
                        report.resolved ? 'Resolved' : 'Open'
                    }}</span>
                </div>
                <p>{{ report.id }} · {{ report.listingId }}</p>
                <p>{{ report.detail }}</p>
                <div class="button-row">
                    <Button
                        class="primary-button"
                        @click="go('review', { listing: report.listingId })"
                        >Review listing</Button
                    ><button
                        class="text-button"
                        @click="report.resolved = !report.resolved"
                    >
                        {{
                            report.resolved ? 'Reopen report' : 'Mark resolved'
                        }}
                    </button>
                </div>
            </article></template
        >
        <template v-else-if="screen === 'publishers'"
            ><p class="eyebrow">Operations · Publisher access</p>
            <h1 id="prototype-heading" tabindex="-1">Who can share a space?</h1>
            <p class="notice">
                These are sample marketplace roles. Real account and team
                permissions are unchanged.
            </p>
            <p v-if="pendingApplication" class="feedback">
                A new sample publisher application is awaiting review.
            </p>
            <article
                v-for="publisher in ['owner', 'agent'] as const"
                :key="publisher"
                class="inbox-item"
            >
                <h2>
                    {{
                        publisher === 'owner' ? 'Demo Owner A' : 'Demo Agent B'
                    }}
                </h2>
                <p>
                    {{
                        publisherApproved[publisher]
                            ? 'Approved publisher'
                            : 'Awaiting approval'
                    }}
                    ·
                    {{ publisherSuspended[publisher] ? 'Suspended' : 'Active' }}
                </p>
                <p v-if="publisher === 'agent'">
                    Scope: SS102 and SS104. Revoked-mandate scenario blocks this
                    workspace without changing team membership.
                </p>
                <div class="button-row">
                    <Button
                        v-if="!publisherApproved[publisher]"
                        class="primary-button"
                        :disabled="busy"
                        @click="
                            perform(() => {
                                publisherApproved[publisher] = true;
                                pendingApplication = false;
                                message = 'Sample publisher approved.';
                            })
                        "
                        >Approve publisher</Button
                    ><Button
                        class="secondary-button"
                        :disabled="busy"
                        @click="
                            perform(() => {
                                publisherSuspended[publisher] =
                                    !publisherSuspended[publisher];
                                message = publisherSuspended[publisher]
                                    ? 'Publisher suspended. Their public listings are hidden.'
                                    : 'Publisher access restored in this simulation.';
                            })
                        "
                        >{{
                            publisherSuspended[publisher]
                                ? 'Restore access'
                                : 'Suspend access'
                        }}</Button
                    ><button
                        v-if="publisher === 'agent'"
                        class="text-button"
                        @click="
                            scenario =
                                scenario === 'revoked' ? 'normal' : 'revoked'
                        "
                    >
                        {{
                            scenario === 'revoked'
                                ? 'Restore sample mandate'
                                : 'Revoke sample mandate'
                        }}
                    </button>
                </div>
            </article></template
        >
        <template v-else-if="screen === 'deliveries'"
            ><p class="eyebrow">Operations · Notifications</p>
            <h1 id="prototype-heading" tabindex="-1">
                Saved isn’t the same as sent.
            </h1>
            <p class="muted">
                A failed email does not remove an enquiry from its publisher’s
                inbox. Retry only the notification, never create another
                enquiry.
            </p>
            <div v-if="!enquiries.length" class="empty-state">
                <h2>No notification attempts yet.</h2>
                <p>Send a sample enquiry to see its delivery state here.</p>
            </div>
            <article
                v-for="enquiry in enquiries"
                :key="enquiry.id"
                class="workspace-row"
            >
                <div class="row-main">
                    <h2>{{ enquiry.id }} · {{ enquiry.listingId }}</h2>
                    <p>Enquiry saved · Notification {{ enquiry.delivery }}</p>
                </div>
                <Button
                    v-if="enquiry.delivery !== 'delivered'"
                    class="secondary-button"
                    :disabled="busy"
                    @click="
                        perform(() => {
                            enquiry.delivery = 'delivered';
                            message =
                                'Sample notification marked delivered. No real email was sent.';
                        })
                    "
                    >{{
                        enquiry.delivery === 'failed'
                            ? 'Retry notification'
                            : 'Simulate delivery'
                    }}</Button
                >
            </article></template
        >
    </section>
</template>
