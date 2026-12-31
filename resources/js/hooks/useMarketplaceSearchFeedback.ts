import { router } from '@inertiajs/react';
import { createContext, useCallback, useContext, useEffect, useRef, useState } from 'react';
import type { SyntheticEvent } from 'react';
import { marketplaceRoutes } from '@/lib/routes';

export const PreserveSearchDraftContext = createContext<() => boolean>(() => false);

export function usePreserveSearchDraft(): () => boolean {
    return useContext(PreserveSearchDraftContext);
}

export function useMarketplaceSearchFeedback() {
    const [announcement, setAnnouncement] = useState('');
    const intentRef = useRef(false);
    const intentTimerRef = useRef<ReturnType<typeof setTimeout> | undefined>(undefined);
    const generationRef = useRef(0);
    const pendingRef = useRef<{ editing: boolean } | null>(null);

    const preserveSearchDraft = useCallback(() => pendingRef.current?.editing ?? false, []);

    const reset = useCallback(() => {
        generationRef.current += 1;
        pendingRef.current = null;
        setAnnouncement('');
    }, []);

    const captureIntent = useCallback((event: SyntheticEvent) => {
        const nativeTarget = event.target;
        if (!(nativeTarget instanceof Element)) {
            return;
        }

        const isSubmit = event.type === 'submit';
        const target = nativeTarget.closest<HTMLAnchorElement | HTMLFormElement>(isSubmit ? 'form' : 'a');
        if (!target) {
            return;
        }

        if (event.nativeEvent instanceof MouseEvent) {
            const mouse = event.nativeEvent;
            if (mouse.button !== 0 || mouse.metaKey || mouse.ctrlKey || mouse.shiftKey || mouse.altKey) {
                return;
            }
        }

        if (target instanceof HTMLAnchorElement && (target.target || target.hasAttribute('download'))) {
            return;
        }

        const rawUrl = target instanceof HTMLFormElement ? target.action : target.href;
        const destination = new URL(rawUrl, window.location.href);
        intentRef.current =
            destination.origin === window.location.origin && destination.pathname === marketplaceRoutes.index();

        if (intentTimerRef.current !== undefined) {
            clearTimeout(intentTimerRef.current);
        }
        intentTimerRef.current = setTimeout(() => {
            intentRef.current = false;
        }, 0);
    }, []);

    useEffect(() => {
        function noticeEditing(event: Event) {
            if (
                pendingRef.current &&
                event.target instanceof Element &&
                event.target.closest('.marketplace-search, .home-search')
            ) {
                pendingRef.current.editing = true;
            }
        }

        const removeStart = router.on('start', ({ detail: { visit } }) => {
            if (visit.async || visit.prefetch) {
                return;
            }

            reset();
            if (intentRef.current && visit.method === 'get' && visit.url.pathname === marketplaceRoutes.index()) {
                pendingRef.current = { editing: false };
            }
            intentRef.current = false;
        });

        const removeSuccess = router.on('success', ({ detail: { page } }) => {
            if (!pendingRef.current || page.component !== 'marketplace/Index') {
                return;
            }

            const request = pendingRef.current;
            const currentGeneration = generationRef.current;
            const listings = page.props.listings;
            if (!Array.isArray(listings)) {
                return;
            }

            queueMicrotask(() => {
                if (generationRef.current !== currentGeneration) {
                    return;
                }

                if (!request.editing) {
                    const heading = document.getElementById('results-heading');
                    heading?.focus({ preventScroll: true });
                    heading?.scrollIntoView({ block: 'start', behavior: 'instant' });
                }

                setAnnouncement(
                    listings.length === 0
                        ? 'No spaces found. Try different filters.'
                        : `${listings.length} ${listings.length === 1 ? 'space' : 'spaces'} on this page.`,
                );
            });
        });

        const removeFinish = router.on('finish', ({ detail: { visit } }) => {
            if (!pendingRef.current) {
                return;
            }

            if (visit.cancelled || visit.interrupted) {
                reset();
            } else {
                pendingRef.current = null;
            }
        });

        window.addEventListener('popstate', reset);
        document.addEventListener('input', noticeEditing, true);
        document.addEventListener('focusin', noticeEditing, true);

        return () => {
            if (intentTimerRef.current !== undefined) {
                clearTimeout(intentTimerRef.current);
            }
            reset();
            removeStart();
            removeSuccess();
            removeFinish();
            window.removeEventListener('popstate', reset);
            document.removeEventListener('input', noticeEditing, true);
            document.removeEventListener('focusin', noticeEditing, true);
        };
    }, [reset]);

    return { announcement, captureIntent, preserveSearchDraft };
}
