import { router, usePage } from '@inertiajs/vue3';
import {
    computed,
    inject,
    nextTick,
    onBeforeUnmount,
    provide,
    reactive,
    ref,
} from 'vue';
import type { InjectionKey } from 'vue';
import { index } from '@/routes/prototype';
import { isScreen, makeFixtures } from './model';
import type {
    DemoRole,
    Enquiry,
    Filters,
    Listing,
    Report,
    Scenario,
    Screen,
} from './model';

function createPrototype() {
    const page = usePage();
    const listings = ref(makeFixtures());
    const role = ref<DemoRole>('guest');
    const scenario = ref<Scenario>('normal');
    const message = ref('');
    const busy = ref(false);
    const enquiries = ref<Enquiry[]>([]);
    const reports = ref<Report[]>([
        {
            id: 'R001',
            listingId: 'SS102',
            reason: 'Incorrect information',
            detail: 'Sample report: the advertised area needs clarification.',
            resolved: false,
        },
    ]);
    const publisherApproved = reactive({ owner: true, agent: true });
    const publisherSuspended = reactive({ owner: false, agent: false });
    const pendingApplication = ref(false);
    let timer: ReturnType<typeof setTimeout> | undefined;
    let sequence = 0;
    const params = computed(
        () => new URLSearchParams(page.url.split('?')[1] ?? ''),
    );
    const screen = computed<Screen>(() => {
        const value = params.value.get('screen');
        return value === null ? 'home' : isScreen(value) ? value : 'missing';
    });
    const selectedId = computed(() => params.value.get('listing') ?? 'SS101');
    const selected = computed(() =>
        listings.value.find((item) => item.id === selectedId.value),
    );
    const filters = computed<Filters>(() => ({
        purpose: params.value.get('purpose') === 'sale' ? 'sale' : 'rent',
        kind:
            params.value.get('kind') === 'house'
                ? 'house'
                : params.value.get('kind') === 'land'
                  ? 'land'
                  : 'all',
        area: params.value.get('area') ?? '',
        maximum: params.value.get('maximum') ?? '',
        beds: params.value.get('beds') ?? '',
        sort:
            params.value.get('sort') === 'price-low'
                ? 'price-low'
                : params.value.get('sort') === 'price-high'
                  ? 'price-high'
                  : 'newest',
        page: Math.max(
            1,
            Number.parseInt(params.value.get('page') ?? '1', 10) || 1,
        ),
    }));
    function isPublic(item: Listing) {
        return item.status === 'published' && !publisherSuspended[item.owner];
    }
    const results = computed(() => {
        if (scenario.value === 'empty') return [];
        const f = filters.value;
        return listings.value
            .filter(
                (item) =>
                    isPublic(item) &&
                    item.purpose === f.purpose &&
                    (f.kind === 'all' || item.kind === f.kind) &&
                    item.area.toLowerCase().includes(f.area.toLowerCase()) &&
                    (!f.maximum || item.price <= Number(f.maximum)) &&
                    (!f.beds ||
                        (item.kind === 'house' && item.beds >= Number(f.beds))),
            )
            .sort((a, b) =>
                f.sort === 'price-low'
                    ? a.price - b.price
                    : f.sort === 'price-high'
                      ? b.price - a.price
                      : b.id.localeCompare(a.id),
            );
    });
    function href(target: Screen, extra: Record<string, string | number> = {}) {
        return index.url({ query: { screen: target, ...extra } });
    }
    function go(
        target: Screen,
        extra: Record<string, string | number> = {},
        options: {
            preserveScroll?: boolean;
            focusHeading?: boolean;
            onNavigated?: () => void;
        } = {},
    ) {
        message.value = '';
        router.push({
            url: href(target, extra),
            preserveState: true,
            preserveScroll: options.preserveScroll ?? false,
            onSuccess: () => {
                void nextTick(() => {
                    if (options.focusHeading !== false)
                        document
                            .querySelector<HTMLElement>('#prototype-heading')
                            ?.focus();
                    options.onNavigated?.();
                });
            },
        });
    }
    function canEdit(item: Listing) {
        return (
            (role.value === 'owner' || role.value === 'agent') &&
            item.owner === role.value &&
            !publisherSuspended[item.owner] &&
            !(role.value === 'agent' && scenario.value === 'revoked')
        );
    }
    function perform(action: () => void): boolean {
        if (busy.value) return false;
        if (scenario.value === 'offline') {
            message.value =
                'You appear to be offline. Your input is still here. Choose Normal in review controls and retry.';
            return false;
        }
        if (scenario.value === 'expired') {
            message.value =
                'Your demo session expired. Input is kept in this open page. Restore the demo session to continue.';
            return false;
        }
        busy.value = true;
        timer = setTimeout(() => {
            busy.value = false;
            action();
        }, 450);
        return true;
    }
    function update(item: Listing, status: Listing['status'], note: string) {
        item.status = status;
        item.history.unshift(`Revision ${item.revision} · ${note}`);
        message.value = note;
    }
    function reset() {
        if (timer) clearTimeout(timer);
        busy.value = false;
        sequence++;
        listings.value = makeFixtures();
        enquiries.value = [];
        reports.value = [
            {
                id: 'R001',
                listingId: 'SS102',
                reason: 'Incorrect information',
                detail: 'Sample report: the advertised area needs clarification.',
                resolved: false,
            },
        ];
        role.value = 'guest';
        scenario.value = 'normal';
        publisherApproved.owner = publisherApproved.agent = true;
        publisherSuspended.owner = publisherSuspended.agent = false;
        pendingApplication.value = false;
        go('home');
        message.value =
            'Sample data reset. Nothing was sent or saved to a server.';
    }
    function newDraft() {
        if (role.value !== 'owner' && role.value !== 'agent') return;
        const item: Listing = {
            id: `DEMO${++sequence}`,
            title: '',
            kind: 'house',
            beds: 1,
            baths: 1,
            furnishing: 'Unfurnished',
            purpose: 'rent',
            price: 0,
            size: 0,
            area: '',
            description: '',
            status: 'draft',
            owner: role.value,
            photos: [],
            revision: 1,
            feedback: '',
            history: ['Draft created in this browser tab'],
        };
        listings.value.push(item);
        go('editor', { listing: item.id });
    }
    onBeforeUnmount(() => {
        if (timer) clearTimeout(timer);
    });
    return {
        listings,
        role,
        scenario,
        message,
        busy,
        enquiries,
        reports,
        publisherApproved,
        publisherSuspended,
        pendingApplication,
        screen,
        selected,
        selectedId,
        filters,
        results,
        isPublic,
        href,
        go,
        canEdit,
        perform,
        update,
        reset,
        newDraft,
    };
}
const prototypeKey: InjectionKey<ReturnType<typeof createPrototype>> =
    Symbol('prototype');
export function providePrototype() {
    const state = createPrototype();
    provide(prototypeKey, state);
    return state;
}
export function usePrototype() {
    const state = inject(prototypeKey);
    if (!state) throw new Error('Prototype provider is missing');
    return state;
}
