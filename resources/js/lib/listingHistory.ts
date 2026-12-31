import { router } from '@inertiajs/react';
import { useSyncExternalStore } from 'react';
import { home, marketplaceRoutes, publisherRoutes } from '@/lib/routes';

export type DiscoveryHistoryStatus = 'current' | 'refreshing' | 'unavailable';

let currentStatus: DiscoveryHistoryStatus = 'current';
let initialized = false;
const listeners = new Set<() => void>();

function setStatus(next: DiscoveryHistoryStatus): void {
    if (currentStatus === next) {
        return;
    }

    currentStatus = next;
    listeners.forEach((listener) => listener());
}

function subscribe(listener: () => void): () => void {
    listeners.add(listener);
    return () => {
        listeners.delete(listener);
    };
}

export function getDiscoveryHistoryStatus(): DiscoveryHistoryStatus {
    return currentStatus;
}

export function useDiscoveryHistoryStatus(): DiscoveryHistoryStatus {
    return useSyncExternalStore(subscribe, getDiscoveryHistoryStatus, () => 'current');
}

export function refreshDiscoveryHistory(): void {
    setStatus('refreshing');
    router.reload({
        only: ['listings', 'pagination'],
        onSuccess: () => {
            setStatus('current');
        },
        onFinish: () => {
            if (currentStatus === 'refreshing') {
                setStatus('unavailable');
            }
        },
        onHttpException: () => false,
        onNetworkError: () => false,
    });
}

export function initializeListingHistory(): void {
    if (typeof window === 'undefined' || initialized) {
        return;
    }

    initialized = true;

    const marker = '__history_route_parameter__';
    const pathname = (url: string): string => {
        const path = new URL(url, window.location.origin).pathname.replace(/\/+$/, '') || '/';
        try {
            return decodeURIComponent(path);
        } catch {
            return path;
        }
    };

    const patterns = [marketplaceRoutes.show(marker), publisherRoutes.displayNameReview(marker)].map((url) =>
        pathname(url).split(marker),
    );

    const requiresFreshPage = (path: string): boolean =>
        path === pathname(publisherRoutes.displayName()) ||
        patterns.some(([prefix, suffix]) => {
            if (!prefix || suffix === undefined) {
                return false;
            }
            const parameter = path.slice(prefix.length, path.length - suffix.length);
            return path.startsWith(prefix) && path.endsWith(suffix) && !!parameter && !parameter.includes('/');
        });

    const isDiscovery = (path: string): boolean =>
        path === pathname(home()) || path === pathname(marketplaceRoutes.index());

    const currentPath = (): string => pathname(window.location.href);
    const restoredDocument = performance
        .getEntriesByType('navigation')
        .some((entry) => entry instanceof PerformanceNavigationTiming && entry.type === 'back_forward');

    if (restoredDocument && requiresFreshPage(currentPath())) {
        window.history.replaceState(null, '');
    }

    router.on('navigate', ({ detail: { page, type } }) => {
        if (type === 'history' && (page.component === 'marketplace/Home' || page.component === 'marketplace/Index')) {
            refreshDiscoveryHistory();
        } else {
            setStatus('current');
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
        if (!event.persisted) {
            return;
        }

        const path = currentPath();
        if (requiresFreshPage(path)) {
            window.location.reload();
        } else if (isDiscovery(path)) {
            refreshDiscoveryHistory();
        }
    });
}
