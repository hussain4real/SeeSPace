import { router } from '@inertiajs/vue3';
import { nextTick, onMounted, onUnmounted, provide, ref } from 'vue';
import type { InjectionKey } from 'vue';
import { index } from '@/routes/marketplace';

export const preserveSearchDraftKey: InjectionKey<() => boolean> = Symbol(
    'preserveSearchDraft',
);

export function useMarketplaceSearchFeedback() {
    const announcement = ref('');
    let intent = false;
    let intentTimer: ReturnType<typeof setTimeout> | undefined;
    let generation = 0;
    let pending: { id: string; editing: boolean } | null = null;
    const removeListeners: (() => void)[] = [];
    provide(preserveSearchDraftKey, () => pending?.editing ?? false);

    function captureIntent(event: Event) {
        if (!(event.target instanceof Element)) return;
        const target = event.target.closest<
            HTMLAnchorElement | HTMLFormElement
        >(event.type === 'submit' ? 'form' : 'a');
        if (!target) return;
        if (
            event instanceof MouseEvent &&
            (event.button !== 0 ||
                event.metaKey ||
                event.ctrlKey ||
                event.shiftKey ||
                event.altKey)
        )
            return;
        if (
            target instanceof HTMLAnchorElement &&
            (target.target || target.hasAttribute('download'))
        )
            return;
        const destination = new URL(
            target instanceof HTMLFormElement ? target.action : target.href,
            window.location.href,
        );
        intent =
            destination.origin === window.location.origin &&
            destination.pathname === index.url();
        clearTimeout(intentTimer);
        // Native keyboard clicks can run a microtask checkpoint between capture and Link handling.
        intentTimer = setTimeout(() => {
            intent = false;
        }, 0);
    }

    function noticeEditing(event: Event) {
        if (
            pending &&
            event.target instanceof Element &&
            event.target.closest('.marketplace-search, .home-search')
        ) {
            pending.editing = true;
        }
    }

    function reset() {
        generation++;
        pending = null;
        announcement.value = '';
    }

    onMounted(() => {
        removeListeners.push(
            router.on('start', ({ detail: { visit } }) => {
                if (visit.async || visit.prefetch) return;
                reset();
                if (
                    intent &&
                    visit.method === 'get' &&
                    visit.url.pathname === index.url()
                ) {
                    pending = { id: visit.id, editing: false };
                }
                intent = false;
            }),
            router.on('success', ({ detail: { page, visitId } }) => {
                if (
                    !pending ||
                    pending.id !== visitId ||
                    page.component !== 'marketplace/Index'
                )
                    return;
                const request = pending;
                const currentGeneration = generation;
                const listings = page.props.listings;
                if (!Array.isArray(listings)) return;
                void nextTick(() => {
                    if (generation !== currentGeneration) return;
                    if (!request.editing) {
                        const heading =
                            document.getElementById('results-heading');
                        heading?.focus({ preventScroll: true });
                        heading?.scrollIntoView({
                            block: 'start',
                            behavior: 'instant',
                        });
                    }
                    announcement.value =
                        listings.length === 0
                            ? 'No spaces found. Try different filters.'
                            : `${listings.length} ${listings.length === 1 ? 'space' : 'spaces'} on this page.`;
                });
            }),
            router.on('finish', ({ detail: { visit } }) => {
                if (pending?.id !== visit.id) return;
                if (visit.cancelled || visit.interrupted) reset();
                else pending = null;
            }),
        );
        window.addEventListener('popstate', reset);
        document.addEventListener('input', noticeEditing, true);
        document.addEventListener('focusin', noticeEditing, true);
    });
    onUnmounted(() => {
        clearTimeout(intentTimer);
        reset();
        removeListeners.forEach((remove) => remove());
        window.removeEventListener('popstate', reset);
        document.removeEventListener('input', noticeEditing, true);
        document.removeEventListener('focusin', noticeEditing, true);
    });
    return { announcement, captureIntent };
}
