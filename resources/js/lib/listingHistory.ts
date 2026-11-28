import { router } from '@inertiajs/vue3';
import { readonly, ref } from 'vue';
import { home } from '@/routes';
import { index, show } from '@/routes/marketplace';
import { displayName } from '@/routes/publisher';
import { review } from '@/routes/publisher/display-name';

const discoveryStatus = ref<'current' | 'refreshing' | 'unavailable'>(
    'current',
);
export const discoveryHistoryStatus = readonly(discoveryStatus);

export function refreshDiscoveryHistory(): void {
    discoveryStatus.value = 'refreshing';
    router.reload({
        only: ['listings', 'pagination'],
        onSuccess: () => {
            discoveryStatus.value = 'current';
        },
        onFinish: () => {
            if (discoveryStatus.value === 'refreshing') {
                discoveryStatus.value = 'unavailable';
            }
        },
        onHttpException: () => false,
        onNetworkError: () => false,
    });
}

export function initializeListingHistory(): void {
    if (typeof window === 'undefined') {
        return;
    }

    const marker = '__history_route_parameter__';
    const pathname = (url: string) => {
        const path =
            new URL(url, window.location.origin).pathname.replace(/\/+$/, '') ||
            '/';
        try {
            return decodeURIComponent(path);
        } catch {
            return path;
        }
    };
    const patterns = [show.url(marker), review.url(marker)].map((url) =>
        pathname(url).split(marker),
    );
    const requiresFreshPage = (path: string) =>
        path === pathname(displayName.url()) ||
        patterns.some(([prefix, suffix]) => {
            const parameter = path.slice(
                prefix.length,
                path.length - suffix.length,
            );
            return (
                path.startsWith(prefix) &&
                path.endsWith(suffix) &&
                !!parameter &&
                !parameter.includes('/')
            );
        });
    const isDiscovery = (path: string) =>
        path === pathname(home.url()) || path === pathname(index.url());

    const currentPath = () => pathname(window.location.href);
    const restoredDocument = performance
        .getEntriesByType('navigation')
        .some(
            (entry) =>
                entry instanceof PerformanceNavigationTiming &&
                entry.type === 'back_forward',
        );
    if (restoredDocument && requiresFreshPage(currentPath())) {
        // Use the new document's server response instead of the previous Inertia snapshot.
        window.history.replaceState(null, '');
    }

    router.on('navigate', ({ detail: { page, type } }) => {
        if (
            type === 'history' &&
            (page.component === 'marketplace/Home' ||
                page.component === 'marketplace/Index')
        ) {
            refreshDiscoveryHistory();
        } else {
            discoveryStatus.value = 'current';
        }
    });

    window.addEventListener(
        'popstate',
        (event) => {
            if (requiresFreshPage(currentPath())) {
                event.stopImmediatePropagation();
                window.location.reload();
            }
        },
        true,
    );
    window.addEventListener('pageshow', (event) => {
        if (!event.persisted) return;
        const path = currentPath();
        if (requiresFreshPage(path)) {
            window.location.reload();
        } else if (isDiscovery(path)) {
            refreshDiscoveryHistory();
        }
    });
}
