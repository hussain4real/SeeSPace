<script setup lang="ts">
import { Head } from '@inertiajs/vue3';
import { computed, ref } from 'vue';
import OperationsViews from '@/components/prototype/OperationsViews.vue';
import PublicViews from '@/components/prototype/PublicViews.vue';
import PublisherViews from '@/components/prototype/PublisherViews.vue';
import {
    operationScreens,
    publisherScreens,
    scenarioNames,
    screenNames,
} from '@/components/prototype/model';
import type { DemoRole, Screen } from '@/components/prototype/model';
import { providePrototype } from '@/components/prototype/usePrototype';
import { login, register } from '@/routes';
import '../../../css/prototype.css';
const state = providePrototype();
const { role, scenario, screen, go, href, message } = state;
const menuOpen = ref(false);
const resetCount = ref(0);
const isOperations = computed(() => operationScreens.includes(screen.value));
const isPublisher = computed(() => publisherScreens.includes(screen.value));
const isWorkspace = computed(() => isOperations.value || isPublisher.value);
const sidebar = computed<{ label: string; screen: Screen }[]>(() =>
    isOperations.value
        ? [
              { label: 'Review queue', screen: 'queue' },
              { label: 'Reports', screen: 'reports' },
              { label: 'Publisher access', screen: 'publishers' },
              { label: 'Notification delivery', screen: 'deliveries' },
          ]
        : [
              { label: 'Your listings', screen: 'listings' },
              { label: 'Enquiries', screen: 'inbox' },
          ],
);
function selectRole(value: DemoRole) {
    role.value = value;
    menuOpen.value = false;
    go(
        value === 'operator'
            ? 'queue'
            : value === 'guest'
              ? 'home'
              : 'listings',
    );
}
function jump(target: Screen, listing?: string) {
    menuOpen.value = false;
    go(target, listing ? { listing } : {});
}
</script>
<template>
    <div
        class="prototype"
        :class="{
            'workspace-page': isWorkspace,
            'operations-page': isOperations,
        }"
    >
        <Head :title="`${screenNames[screen]} · SeeSpace design review`" />
        <a class="skip-link" href="#prototype-heading">Skip to content</a>
        <aside class="review-controls" aria-label="Prototype review controls">
            <details>
                <summary>
                    <span>DESIGN REVIEW</span> Open Courtyard · Sample data only
                    <span class="review-toggle">Review controls +</span>
                </summary>
                <div class="review-tools">
                    <div class="review-selects">
                        <div>
                            <label for="demo-role">Simulated role</label
                            ><select
                                id="demo-role"
                                :value="role"
                                @change="
                                    selectRole(
                                        ($event.target as HTMLSelectElement)
                                            .value as DemoRole,
                                    )
                                "
                            >
                                <option value="guest">Public guest</option>
                                <option value="owner">Demo Owner A</option>
                                <option value="agent">Demo Agent B</option>
                                <option value="operator">Demo operator</option>
                            </select>
                        </div>
                        <div>
                            <label for="demo-scenario"
                                >Failure / state scenario</label
                            ><select id="demo-scenario" v-model="scenario">
                                <option
                                    v-for="(label, value) in scenarioNames"
                                    :key="value"
                                    :value="value"
                                >
                                    {{ label }}
                                </option>
                            </select>
                        </div>
                        <button
                            class="text-button"
                            @click="
                                state.reset();
                                resetCount++;
                            "
                        >
                            Reset all sample data
                        </button>
                    </div>
                    <p>
                        Only screen and search settings enter the URL. Drafts,
                        messages and role choices exist in memory; refresh
                        resets them. No permissions, emails, bookings or uploads
                        are real.
                    </p>
                    <div class="flow-links">
                        <button
                            @click="
                                role = 'guest';
                                go('results', {
                                    purpose: 'rent',
                                    kind: 'house',
                                });
                            "
                        >
                            F01 · Rent &amp; enquire</button
                        ><button
                            @click="
                                role = 'guest';
                                go('results', {
                                    purpose: 'sale',
                                    kind: 'land',
                                });
                            "
                        >
                            F02 · Buy land</button
                        ><button
                            @click="
                                role = 'owner';
                                go('onboarding');
                            "
                        >
                            F03 · Publish a listing</button
                        ><button
                            @click="
                                role = 'owner';
                                go('editor', { listing: 'SS101' });
                            "
                        >
                            F04 · Availability</button
                        ><button
                            @click="
                                role = 'owner';
                                scenario = 'upload-failure';
                                go('editor', { listing: 'SS103' });
                            "
                        >
                            F05 · Recovery states</button
                        ><button
                            @click="
                                role = 'guest';
                                go('detail', { listing: 'SS103' });
                            "
                        >
                            F06 · Private draft boundary</button
                        ><button
                            @click="
                                role = 'guest';
                                go('report', { listing: 'SS102' });
                            "
                        >
                            F07 · Report &amp; review
                        </button>
                        <button
                            @click="
                                role = 'owner';
                                go('editor', { listing: 'SS102' });
                            "
                        >
                            Unrelated publisher · 403
                        </button>
                        <button
                            @click="
                                role = 'guest';
                                go('detail', { listing: 'SS105' });
                            "
                        >
                            Unavailable listing
                        </button>
                    </div>
                    <p class="small">
                        Open decisions: D01–D12 remain as recorded. In
                        particular, edited live listings hide during review in
                        this simulation; D05 policy is not approved. Real
                        account links: <a :href="login.url()">Sign in</a> ·
                        <a :href="register.url()">Create account</a>.
                    </p>
                </div>
            </details>
        </aside>
        <header class="site-header">
            <div class="wrap header-inner">
                <a
                    class="wordmark"
                    :href="href('home')"
                    @click.prevent="jump('home')"
                    ><span class="brand-mark" aria-hidden="true">⌑</span
                    >SeeSpace<span class="brand-dot">.</span></a
                ><span v-if="isWorkspace" class="workspace-label">{{
                    isOperations ? 'Operations' : 'Publisher workspace'
                }}</span>
                <nav class="desktop-nav" aria-label="Primary">
                    <template v-if="!isWorkspace"
                        ><a
                            :href="href('results', { purpose: 'rent' })"
                            @click.prevent="go('results', { purpose: 'rent' })"
                            >Rent</a
                        ><a
                            :href="href('results', { purpose: 'sale' })"
                            @click.prevent="go('results', { purpose: 'sale' })"
                            >Buy</a
                        ><a
                            :href="href('onboarding')"
                            @click.prevent="go('onboarding')"
                            >List a property
                            <span aria-hidden="true">↗</span></a
                        ><a class="sign-in" :href="login.url()"
                            >Sign in</a
                        ></template
                    ><a
                        v-else
                        :href="href('home')"
                        @click.prevent="jump('home')"
                        >View public site ↗</a
                    >
                </nav>
                <button
                    class="mobile-menu text-button"
                    :aria-expanded="menuOpen"
                    aria-controls="mobile-navigation"
                    @click="menuOpen = !menuOpen"
                >
                    {{ menuOpen ? 'Close menu −' : 'Menu +' }}
                </button>
            </div>
            <nav
                v-if="menuOpen"
                id="mobile-navigation"
                class="mobile-navigation"
                aria-label="Mobile"
            >
                <template v-if="isWorkspace"
                    ><a
                        v-for="item in sidebar"
                        :key="item.screen"
                        :href="href(item.screen)"
                        @click.prevent="jump(item.screen)"
                        >{{ item.label }}</a
                    ><a :href="href('home')" @click.prevent="jump('home')"
                        >View public site</a
                    ></template
                ><template v-else
                    ><a
                        :href="href('results', { purpose: 'rent' })"
                        @click.prevent="
                            menuOpen = false;
                            go('results', { purpose: 'rent' });
                        "
                        >Rent</a
                    ><a
                        :href="href('results', { purpose: 'sale' })"
                        @click.prevent="
                            menuOpen = false;
                            go('results', { purpose: 'sale' });
                        "
                        >Buy</a
                    ><a
                        :href="href('onboarding')"
                        @click.prevent="jump('onboarding')"
                        >List a property</a
                    ><a :href="login.url()">Sign in</a></template
                >
            </nav>
        </header>
        <div class="status-region" role="status" aria-live="polite">
            <div v-if="message" class="wrap status-message">{{ message }}</div>
        </div>
        <div
            v-if="scenario === 'expired'"
            class="wrap scenario-alert"
            role="alert"
        >
            The sample session has expired. Input remains in this tab.
            <button
                class="text-button"
                @click="
                    scenario = 'normal';
                    message = 'Sample session restored.';
                "
            >
                Restore demo session
            </button>
        </div>
        <div :class="{ 'workspace-layout wrap': isWorkspace }">
            <aside v-if="isWorkspace" class="workspace-sidebar">
                <p class="eyebrow">
                    {{ isOperations ? 'Internal review' : 'Your workspace' }}
                </p>
                <nav aria-label="Workspace">
                    <a
                        v-for="item in sidebar"
                        :key="item.screen"
                        :href="href(item.screen)"
                        :aria-current="
                            screen === item.screen ? 'page' : undefined
                        "
                        @click.prevent="jump(item.screen)"
                        >{{ item.label }}</a
                    >
                </nav>
                <p class="small muted">
                    Sample {{ role }}<br />No real account privileges
                </p>
            </aside>
            <main :key="resetCount">
                <PublicViews v-show="!isWorkspace" /><PublisherViews
                    v-show="isPublisher"
                /><OperationsViews v-show="isOperations" />
            </main>
        </div>
        <footer class="site-footer">
            <div class="wrap footer-inner">
                <div>
                    <a
                        class="wordmark"
                        :href="href('home')"
                        @click.prevent="jump('home')"
                        >SeeSpace<span class="brand-dot">.</span></a
                    >
                    <p>A place for your next chapter.</p>
                </div>
                <nav aria-label="Footer">
                    <a
                        v-for="target in ['help', 'privacy', 'terms'] as const"
                        :key="target"
                        :href="href(target)"
                        @click.prevent="jump(target)"
                        >{{
                            target === 'help'
                                ? 'Help'
                                : target === 'privacy'
                                  ? 'Privacy'
                                  : 'Terms'
                        }}</a
                    >
                </nav>
                <p class="small muted">
                    Fictional listings &amp; generated photography.<br />Design
                    prototype · No real enquiries sent.
                </p>
            </div>
        </footer>
    </div>
</template>
