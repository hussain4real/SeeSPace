import { router, usePage } from '@inertiajs/react';
import { createContext, useCallback, useContext, useEffect, useMemo, useRef, useState } from 'react';
import type { Dispatch, ReactNode, SetStateAction } from 'react';
import { prototypeRoutes } from '@/lib/routes';
import { isScreen, makeFixtures, makeInitialReports } from './model';
import type { DemoRole, Enquiry, Filters, Listing, ListingStatus, Report, Scenario, Screen } from './model';

type PublisherFlags = { owner: boolean; agent: boolean };

type NavigateOptions = {
    preserveScroll?: boolean;
    focusHeading?: boolean;
    onNavigated?: () => void;
};

type PrototypeContextValue = {
    listings: Listing[];
    setListings: Dispatch<SetStateAction<Listing[]>>;
    role: DemoRole;
    setRole: Dispatch<SetStateAction<DemoRole>>;
    scenario: Scenario;
    setScenario: Dispatch<SetStateAction<Scenario>>;
    message: string;
    setMessage: Dispatch<SetStateAction<string>>;
    busy: boolean;
    enquiries: Enquiry[];
    setEnquiries: Dispatch<SetStateAction<Enquiry[]>>;
    reports: Report[];
    setReports: Dispatch<SetStateAction<Report[]>>;
    publisherApproved: PublisherFlags;
    setPublisherApproved: Dispatch<SetStateAction<PublisherFlags>>;
    publisherSuspended: PublisherFlags;
    setPublisherSuspended: Dispatch<SetStateAction<PublisherFlags>>;
    pendingApplication: boolean;
    setPendingApplication: Dispatch<SetStateAction<boolean>>;
    screen: Screen;
    selected: Listing | undefined;
    selectedId: string;
    filters: Filters;
    results: Listing[];
    isPublic: (item: Listing) => boolean;
    href: (target: Screen, extra?: Record<string, string | number | undefined>) => string;
    go: (target: Screen, extra?: Record<string, string | number | undefined>, options?: NavigateOptions) => void;
    canEdit: (item: Listing) => boolean;
    perform: (action: () => void) => boolean;
    updateListing: (id: string, mutate: (item: Listing) => Listing, note: string) => void;
    updateStatus: (id: string, status: ListingStatus, note: string) => void;
    reset: () => void;
    newDraft: () => void;
};

const PrototypeContext = createContext<PrototypeContextValue | null>(null);

function buildPrototypeUrl(target: Screen, extra: Record<string, string | number | undefined> = {}): string {
    const params = new URLSearchParams();
    params.set('screen', target);
    for (const [key, value] of Object.entries(extra)) {
        if (value === undefined || value === '') {
            continue;
        }
        params.set(key, String(value));
    }
    return `${prototypeRoutes.index()}?${params.toString()}`;
}

export function PrototypeProvider({ children }: { children: ReactNode }) {
    const page = usePage();
    const [listings, setListings] = useState<Listing[]>(() => makeFixtures());
    const [role, setRole] = useState<DemoRole>('guest');
    const [scenario, setScenario] = useState<Scenario>('normal');
    const [message, setMessage] = useState('');
    const [busy, setBusy] = useState(false);
    const [enquiries, setEnquiries] = useState<Enquiry[]>([]);
    const [reports, setReports] = useState<Report[]>(() => makeInitialReports());
    const [publisherApproved, setPublisherApproved] = useState<PublisherFlags>({ owner: true, agent: true });
    const [publisherSuspended, setPublisherSuspended] = useState<PublisherFlags>({ owner: false, agent: false });
    const [pendingApplication, setPendingApplication] = useState(false);

    const timerRef = useRef<ReturnType<typeof setTimeout> | undefined>(undefined);
    const sequenceRef = useRef(0);
    const busyRef = useRef(false);
    const scenarioRef = useRef(scenario);
    const roleRef = useRef(role);
    const publisherSuspendedRef = useRef(publisherSuspended);

    useEffect(() => {
        busyRef.current = busy;
    }, [busy]);
    useEffect(() => {
        scenarioRef.current = scenario;
    }, [scenario]);
    useEffect(() => {
        roleRef.current = role;
    }, [role]);
    useEffect(() => {
        publisherSuspendedRef.current = publisherSuspended;
    }, [publisherSuspended]);

    useEffect(() => {
        return () => {
            if (timerRef.current !== undefined) {
                clearTimeout(timerRef.current);
            }
        };
    }, []);

    const params = useMemo(() => new URLSearchParams(page.url.split('?')[1] ?? ''), [page.url]);

    const screen = useMemo<Screen>(() => {
        const value = params.get('screen');
        return value === null ? 'home' : isScreen(value) ? value : 'missing';
    }, [params]);

    const selectedId = params.get('listing') ?? 'SS101';
    const selected = useMemo(() => listings.find((item) => item.id === selectedId), [listings, selectedId]);

    const filters = useMemo<Filters>(
        () => ({
            purpose: params.get('purpose') === 'sale' ? 'sale' : 'rent',
            kind: params.get('kind') === 'house' ? 'house' : params.get('kind') === 'land' ? 'land' : 'all',
            area: params.get('area') ?? '',
            maximum: params.get('maximum') ?? '',
            beds: params.get('beds') ?? '',
            sort:
                params.get('sort') === 'price-low'
                    ? 'price-low'
                    : params.get('sort') === 'price-high'
                      ? 'price-high'
                      : 'newest',
            page: Math.max(1, Number.parseInt(params.get('page') ?? '1', 10) || 1),
        }),
        [params],
    );

    const isPublic = useCallback(
        (item: Listing) => item.status === 'published' && !publisherSuspended[item.owner],
        [publisherSuspended],
    );

    const results = useMemo(() => {
        if (scenario === 'empty') {
            return [];
        }
        return listings
            .filter(
                (item) =>
                    isPublic(item) &&
                    item.purpose === filters.purpose &&
                    (filters.kind === 'all' || item.kind === filters.kind) &&
                    item.area.toLowerCase().includes(filters.area.toLowerCase()) &&
                    (!filters.maximum || item.price <= Number(filters.maximum)) &&
                    (!filters.beds || (item.kind === 'house' && item.beds >= Number(filters.beds))),
            )
            .sort((a, b) =>
                filters.sort === 'price-low'
                    ? a.price - b.price
                    : filters.sort === 'price-high'
                      ? b.price - a.price
                      : b.id.localeCompare(a.id),
            );
    }, [filters, isPublic, listings, scenario]);

    const href = useCallback(
        (target: Screen, extra: Record<string, string | number | undefined> = {}) => buildPrototypeUrl(target, extra),
        [],
    );

    const go = useCallback(
        (target: Screen, extra: Record<string, string | number | undefined> = {}, options: NavigateOptions = {}) => {
            setMessage('');
            router.push({
                url: buildPrototypeUrl(target, extra),
                preserveState: true,
                preserveScroll: options.preserveScroll ?? false,
                onSuccess: () => {
                    queueMicrotask(() => {
                        if (options.focusHeading !== false) {
                            document.querySelector<HTMLElement>('#prototype-heading')?.focus();
                        }
                        options.onNavigated?.();
                    });
                },
            });
        },
        [],
    );

    const canEdit = useCallback(
        (item: Listing) =>
            (roleRef.current === 'owner' || roleRef.current === 'agent') &&
            item.owner === roleRef.current &&
            !publisherSuspendedRef.current[item.owner] &&
            !(roleRef.current === 'agent' && scenarioRef.current === 'revoked'),
        [],
    );

    const perform = useCallback((action: () => void): boolean => {
        if (busyRef.current) {
            return false;
        }
        if (scenarioRef.current === 'offline') {
            setMessage(
                'You appear to be offline. Your input is still here. Choose Normal in review controls and retry.',
            );
            return false;
        }
        if (scenarioRef.current === 'expired') {
            setMessage(
                'Your demo session expired. Input is kept in this open page. Restore the demo session to continue.',
            );
            return false;
        }
        busyRef.current = true;
        setBusy(true);
        timerRef.current = setTimeout(() => {
            busyRef.current = false;
            setBusy(false);
            action();
        }, 450);
        return true;
    }, []);

    const updateListing = useCallback((id: string, mutate: (item: Listing) => Listing, note: string) => {
        setListings((prev) =>
            prev.map((item) => {
                if (item.id !== id) {
                    return item;
                }
                const next = mutate(item);
                return {
                    ...next,
                    history: [`Revision ${next.revision} · ${note}`, ...next.history],
                };
            }),
        );
        setMessage(note);
    }, []);

    const updateStatus = useCallback(
        (id: string, status: ListingStatus, note: string) => {
            updateListing(id, (item) => ({ ...item, status }), note);
        },
        [updateListing],
    );

    const reset = useCallback(() => {
        if (timerRef.current !== undefined) {
            clearTimeout(timerRef.current);
        }
        busyRef.current = false;
        setBusy(false);
        sequenceRef.current += 1;
        setListings(makeFixtures());
        setEnquiries([]);
        setReports(makeInitialReports());
        setRole('guest');
        setScenario('normal');
        setPublisherApproved({ owner: true, agent: true });
        setPublisherSuspended({ owner: false, agent: false });
        setPendingApplication(false);
        go('home');
        setMessage('Sample data reset. Nothing was sent or saved to a server.');
    }, [go]);

    const newDraft = useCallback(() => {
        if (roleRef.current !== 'owner' && roleRef.current !== 'agent') {
            return;
        }
        sequenceRef.current += 1;
        const id = `DEMO${sequenceRef.current}`;
        const item: Listing = {
            id,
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
            owner: roleRef.current,
            photos: [],
            revision: 1,
            feedback: '',
            history: ['Draft created in this browser tab'],
        };
        setListings((prev) => [...prev, item]);
        go('editor', { listing: id });
    }, [go]);

    const value = useMemo<PrototypeContextValue>(
        () => ({
            listings,
            setListings,
            role,
            setRole,
            scenario,
            setScenario,
            message,
            setMessage,
            busy,
            enquiries,
            setEnquiries,
            reports,
            setReports,
            publisherApproved,
            setPublisherApproved,
            publisherSuspended,
            setPublisherSuspended,
            pendingApplication,
            setPendingApplication,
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
            updateListing,
            updateStatus,
            reset,
            newDraft,
        }),
        [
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
            updateListing,
            updateStatus,
            reset,
            newDraft,
        ],
    );

    return <PrototypeContext.Provider value={value}>{children}</PrototypeContext.Provider>;
}

export function usePrototype(): PrototypeContextValue {
    const context = useContext(PrototypeContext);
    if (!context) {
        throw new Error('Prototype provider is missing');
    }
    return context;
}
