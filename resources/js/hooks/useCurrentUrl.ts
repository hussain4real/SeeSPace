import type { InertiaLinkProps } from '@inertiajs/react';
import { usePage } from '@inertiajs/react';
import { useCallback, useMemo } from 'react';
import { toUrl } from '@/lib/utils';

export type UseCurrentUrlReturn = {
    currentUrl: string;
    isCurrentUrl: (
        urlToCheck: NonNullable<InertiaLinkProps['href']>,
        currentUrl?: string,
        startsWith?: boolean,
    ) => boolean;
    isCurrentOrParentUrl: (urlToCheck: NonNullable<InertiaLinkProps['href']>, currentUrl?: string) => boolean;
    whenCurrentUrl: <T, F = null>(urlToCheck: NonNullable<InertiaLinkProps['href']>, ifTrue: T, ifFalse?: F) => T | F;
};

export function useCurrentUrl(): UseCurrentUrlReturn {
    const page = usePage();

    const currentUrl = useMemo(() => {
        const origin = typeof window !== 'undefined' ? window.location.origin : 'http://localhost';
        return new URL(page.url, origin).pathname;
    }, [page.url]);

    const isCurrentUrl = useCallback(
        (urlToCheck: NonNullable<InertiaLinkProps['href']>, overrideUrl?: string, startsWith = false): boolean => {
            const urlToCompare = overrideUrl ?? currentUrl;
            const urlString = toUrl(urlToCheck);

            const comparePath = (path: string): boolean =>
                startsWith ? urlToCompare.startsWith(path) : path === urlToCompare;

            if (!urlString.startsWith('http')) {
                return comparePath(urlString.split('?')[0] ?? urlString);
            }

            try {
                const absoluteUrl = new URL(urlString);
                return comparePath(absoluteUrl.pathname);
            } catch {
                return false;
            }
        },
        [currentUrl],
    );

    const isCurrentOrParentUrl = useCallback(
        (urlToCheck: NonNullable<InertiaLinkProps['href']>, overrideUrl?: string): boolean =>
            isCurrentUrl(urlToCheck, overrideUrl, true),
        [isCurrentUrl],
    );

    const whenCurrentUrl = useCallback(
        <T, F = null>(urlToCheck: NonNullable<InertiaLinkProps['href']>, ifTrue: T, ifFalse: F = null as F): T | F =>
            isCurrentUrl(urlToCheck) ? ifTrue : ifFalse,
        [isCurrentUrl],
    );

    return {
        currentUrl,
        isCurrentUrl,
        isCurrentOrParentUrl,
        whenCurrentUrl,
    };
}
