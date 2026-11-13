import { show } from '@/routes/marketplace';

/** Revalidate detail history before Inertia can restore an obsolete public snapshot. */
export function initializeListingHistory(): void {
    if (typeof window === 'undefined') {
        return;
    }

    const marker = '__listing_reference__';
    const prefix = new URL(
        show.url(marker),
        window.location.origin,
    ).pathname.split(marker)[0];
    const isDetail = () => {
        const path = window.location.pathname;
        const reference = path.slice(prefix.length);
        return (
            path.startsWith(prefix) &&
            reference.length > 0 &&
            !reference.includes('/')
        );
    };

    window.addEventListener(
        'popstate',
        (event) => {
            if (isDetail()) {
                event.stopImmediatePropagation();
                window.location.reload();
            }
        },
        true,
    );
    window.addEventListener('pageshow', (event) => {
        if (event.persisted && isDetail()) {
            window.location.reload();
        }
    });
}
