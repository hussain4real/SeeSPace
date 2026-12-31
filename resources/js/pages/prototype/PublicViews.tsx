import { useEffect, useId, useMemo, useRef, useState } from 'react';
import type { FormEvent } from 'react';
import { Button } from '@/components/ui/button';
import { operationScreens, photos, publisherScreens } from './model';
import type { Filters, Purpose } from './model';
import {
    DiscoveryMap,
    NeighbourhoodDiscovery,
    PriceDisplay,
    PrototypeListingCard,
    PrototypeModal,
    SearchPanel,
} from './Shared';
import { usePrototype } from './usePrototype';

export function PublicViews() {
    const idPrefix = useId();
    const state = usePrototype();
    const {
        listings,
        screen,
        selected,
        filters,
        results,
        scenario,
        setScenario,
        busy,
        enquiries,
        setEnquiries,
        reports,
        setReports,
        role,
        setRole,
        publisherApproved,
        setPublisherApproved,
        pendingApplication,
        setPendingApplication,
        go,
        href,
        isPublic,
        perform,
        setMessage,
    } = state;

    const [search, setSearch] = useState<Filters>(() => ({ ...filters }));
    const [filterOpen, setFilterOpen] = useState(false);
    const [galleryOpen, setGalleryOpen] = useState(false);
    const [photoIndex, setPhotoIndex] = useState(0);
    const [form, setForm] = useState({
        name: '',
        email: '',
        message: '',
        consent: false,
        reason: 'Incorrect information',
        detail: '',
    });
    const [errors, setErrors] = useState<Record<string, string>>({});
    const [receipt, setReceipt] = useState('');
    const [applicant, setApplicant] = useState<'owner' | 'agent'>('owner');
    const [mapVisible, setMapVisible] = useState(true);
    const [mapSelection, setMapSelection] = useState<string | null>(null);
    const [mapHighlight, setMapHighlight] = useState<string | null>(null);

    const searchTransitionRef = useRef<ViewTransition | undefined>(undefined);
    const searchSequenceRef = useRef(0);

    const filtersKey = JSON.stringify(filters);
    useEffect(() => {
        setSearch({ ...filters });
    }, [filters, filtersKey]);

    const selectedKey = `${screen}:${selected?.id ?? ''}`;
    useEffect(() => {
        setReceipt('');
        setErrors({});
        setGalleryOpen(false);
        setPhotoIndex(0);
    }, [selectedKey]);

    useEffect(() => {
        if (mapSelection && !results.some((row) => row.id === mapSelection)) {
            setMapSelection(null);
        }
        setMapHighlight(null);
    }, [mapSelection, results]);

    useEffect(() => {
        return () => {
            searchTransitionRef.current?.skipTransition();
        };
    }, []);

    const extraFilters = useMemo(
        () =>
            [
                filters.maximum ? `up to ₦${Number(filters.maximum).toLocaleString()}` : '',
                filters.beds ? `${filters.beds}+ beds` : '',
            ]
                .filter(Boolean)
                .join(' · '),
        [filters.beds, filters.maximum],
    );

    if (publisherScreens.includes(screen) || operationScreens.includes(screen)) {
        return null;
    }

    const publiclyVisible = Boolean(selected && isPublic(selected));
    const unavailable = Boolean(selected && ['withdrawn', 'rented', 'sold'].includes(selected.status));
    const visibleResults = results.slice((filters.page - 1) * 3, filters.page * 3);
    const pages = Math.max(1, Math.ceil(results.length / 3));

    function openFilters() {
        setSearch({ ...filters });
        setFilterOpen(true);
    }

    function closeFilters() {
        setFilterOpen(false);
        setSearch({ ...filters });
    }

    function searchSpaces(override?: Partial<Filters>, page = 1) {
        const next: Filters = { ...search, ...override, page };
        if (next.kind === 'land') {
            next.beds = '';
        }
        setSearch(next);
        searchSequenceRef.current += 1;
        const sequence = searchSequenceRef.current;
        setFilterOpen(false);
        searchTransitionRef.current?.skipTransition();

        if (
            screen === 'home' &&
            typeof document.startViewTransition === 'function' &&
            !window.matchMedia('(prefers-reduced-motion: reduce)').matches
        ) {
            searchTransitionRef.current = document.startViewTransition(
                () =>
                    new Promise<void>((resolve) => {
                        if (sequence !== searchSequenceRef.current) {
                            resolve();
                            return;
                        }
                        go('results', next, { onNavigated: resolve });
                    }),
            );
            void searchTransitionRef.current.ready.catch(() => {});
            void searchTransitionRef.current.finished.catch(() => {});
        } else {
            go('results', next);
        }
    }

    function exploreArea(area: string, purpose: Purpose, kind: 'all' | 'land') {
        searchSpaces({ area, purpose, kind, maximum: '', beds: '', sort: 'newest' }, 1);
    }

    function highlightListing(id: string | null) {
        setMapHighlight(
            id ?? document.activeElement?.closest('[data-map-listing]')?.getAttribute('data-map-listing') ?? null,
        );
    }

    function selectMapListing(id: string, destination: 'map' | 'list' | 'none' = 'none') {
        const at = results.findIndex((row) => row.id === id);
        if (at < 0) {
            return;
        }
        setMapSelection(id);
        setMapVisible(true);

        const focusTarget = () => {
            if (destination === 'none') {
                return;
            }
            queueMicrotask(() => {
                const target = document.getElementById(`${destination === 'map' ? 'map' : 'space-link'}-${id}`);
                target?.focus({ preventScroll: true });
                target?.scrollIntoView({
                    block: 'center',
                    behavior: window.matchMedia('(prefers-reduced-motion: reduce)').matches ? 'instant' : 'smooth',
                });
            });
        };

        const targetPage = Math.floor(at / 3) + 1;
        if (targetPage !== filters.page) {
            go(
                'results',
                { ...filters, page: targetPage },
                { preserveScroll: true, focusHeading: false, onNavigated: focusTarget },
            );
        } else {
            focusTarget();
        }
    }

    function submitEnquiry(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        if (receipt || busy || !selected || !isPublic(selected)) {
            return;
        }
        const nextErrors: Record<string, string> = {};
        if (!form.name.trim()) {
            nextErrors.name = 'Enter a name for the publisher.';
        }
        if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(form.email)) {
            nextErrors.email = 'Enter an email address, such as seeker@example.invalid.';
        }
        if (form.message.trim().length < 10) {
            nextErrors.message = 'Write at least 10 characters about what you would like to know.';
        }
        if (!form.consent) {
            nextErrors.consent = 'Confirm that the publisher may receive this enquiry.';
        }
        setErrors(nextErrors);
        if (Object.keys(nextErrors).length > 0) {
            setMessage('Please correct the highlighted enquiry fields.');
            return;
        }

        const listingId = selected.id;
        const snapshot = { name: form.name, email: form.email, message: form.message };
        perform(() => {
            const item = listings.find((entry) => entry.id === listingId);
            if (!item || !isPublic(item)) {
                setMessage('This listing is no longer available. Your enquiry was not saved.');
                return;
            }
            const id = `E${String(enquiries.length + 1).padStart(3, '0')}`;
            setEnquiries((prev) => [
                {
                    id,
                    listingId,
                    name: snapshot.name,
                    email: snapshot.email,
                    message: snapshot.message,
                    delivery: scenario === 'delivery-failure' ? 'failed' : 'queued',
                    read: false,
                },
                ...prev,
            ]);
            setReceipt(id);
            setForm((prev) => ({ ...prev, name: '', email: '', message: '', consent: false }));
        });
    }

    function submitReport(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        if (receipt || busy || !selected) {
            return;
        }
        if (form.detail.trim().length < 10) {
            setErrors({ detail: 'Please describe the concern in at least 10 characters.' });
            return;
        }
        setErrors({});
        const listingId = selected.id;
        const snapshot = { reason: form.reason, detail: form.detail };
        perform(() => {
            const id = `R${String(reports.length + 1).padStart(3, '0')}`;
            setReports((prev) => [
                ...prev,
                {
                    id,
                    listingId,
                    reason: snapshot.reason,
                    detail: snapshot.detail,
                    resolved: false,
                },
            ]);
            setReceipt(id);
            setForm((prev) => ({ ...prev, detail: '' }));
        });
    }

    return (
        <div>
            {screen === 'home' && (
                <>
                    <section className="hero wrap">
                        <div className="hero-copy">
                            <p className="eyebrow">A little more room for life</p>
                            <h1 id="prototype-heading" tabIndex={-1}>
                                Find a space.
                                <br />
                                Make it yours.
                            </h1>
                            <p className="hero-intro">
                                Houses to call home. Land to build on.
                                <br />
                                Your next chapter starts with a place.
                            </p>
                            <SearchPanel
                                purpose={search.purpose}
                                area={search.area}
                                kind={search.kind}
                                onPurposeChange={(purpose) => setSearch((prev) => ({ ...prev, purpose }))}
                                onAreaChange={(area) => setSearch((prev) => ({ ...prev, area }))}
                                onKindChange={(kind) => setSearch((prev) => ({ ...prev, kind }))}
                                onSearch={(nextPurpose) =>
                                    searchSpaces(nextPurpose ? { purpose: nextPurpose } : undefined)
                                }
                            />
                            <p className="small muted">
                                Explore fictional listings in Demo City. No payments or bookings.
                            </p>
                        </div>
                        <figure className="hero-photo">
                            <img
                                src={photos.courtyard}
                                alt="Illustrative courtyard home with a shaded veranda and palm trees"
                                width={1536}
                                height={1024}
                                fetchPriority="high"
                            />
                            <figcaption>
                                <span>Room to begin again.</span>
                                <span>Garden District · Demo City</span>
                            </figcaption>
                        </figure>
                    </section>
                    <section className="wrap home-listings">
                        <div className="section-heading">
                            <div>
                                <p className="eyebrow">A few places to start</p>
                                <h2>Space for what comes next.</h2>
                            </div>
                            <a
                                href={href('results')}
                                onClick={(event) => {
                                    event.preventDefault();
                                    go('results');
                                }}
                            >
                                Explore all spaces <span aria-hidden="true">↗</span>
                            </a>
                        </div>
                        <div className="property-grid">
                            {listings
                                .filter(isPublic)
                                .slice(0, 3)
                                .map((item) => (
                                    <PrototypeListingCard key={item.id} listing={item} />
                                ))}
                        </div>
                    </section>
                    <section className="wrap promise">
                        <div>
                            <span className="section-number">01</span>
                            <h2>A clearer way to look.</h2>
                        </div>
                        <div>
                            <h3>Choose your kind of space</h3>
                            <p>Rent or buy. Houses or land. Start with what matters to you.</p>
                        </div>
                        <div>
                            <h3>Ask before you decide</h3>
                            <p>Send a private enquiry, ask your questions and arrange a viewing with the publisher.</p>
                        </div>
                    </section>
                    <NeighbourhoodDiscovery onExplore={exploreArea} />
                    <section className="wrap publisher-callout">
                        <div>
                            <p className="eyebrow">Have a place to share?</p>
                            <h2>
                                Help someone find
                                <br />
                                their next beginning.
                            </h2>
                        </div>
                        <div>
                            <p>Prepare a listing, add the details and send it for review before it goes live.</p>
                            <Button type="button" className="primary-button" onClick={() => go('onboarding')}>
                                List your property <span aria-hidden="true">↗</span>
                            </Button>
                        </div>
                    </section>
                </>
            )}

            {screen === 'results' && (
                <section className="wrap page-section results-page">
                    <div className="sticky-search">
                        <SearchPanel
                            compact
                            extra={extraFilters}
                            purpose={search.purpose}
                            area={search.area}
                            kind={search.kind}
                            onPurposeChange={(purpose) => setSearch((prev) => ({ ...prev, purpose }))}
                            onAreaChange={(area) => setSearch((prev) => ({ ...prev, area }))}
                            onKindChange={(kind) => setSearch((prev) => ({ ...prev, kind }))}
                            onSearch={(nextPurpose) => searchSpaces(nextPurpose ? { purpose: nextPurpose } : undefined)}
                            onEdit={openFilters}
                        />
                    </div>
                    <p className="eyebrow">Your search, a little simpler</p>
                    <div className="section-heading">
                        <h1 id="prototype-heading" tabIndex={-1}>
                            {filters.purpose === 'rent' ? 'A place to settle in.' : 'Room for your plans.'}
                        </h1>
                        {visibleResults.length > 0 && !['loading', 'offline'].includes(scenario) && (
                            <Button
                                type="button"
                                className="secondary-button map-toggle"
                                aria-expanded={mapVisible}
                                aria-controls="results-map"
                                onClick={() => setMapVisible((prev) => !prev)}
                            >
                                {mapVisible ? 'Hide map' : 'Show map'}
                            </Button>
                        )}
                    </div>
                    <p className="muted">
                        {filters.kind === 'all' ? 'Houses & land' : filters.kind === 'land' ? 'Land' : 'Houses'} for{' '}
                        {filters.purpose} · {filters.area || 'Demo City'} · {results.length} spaces
                    </p>
                    <div className="active-filters">
                        {filters.maximum && <span>Up to ₦{Number(filters.maximum).toLocaleString()}</span>}
                        {filters.beds && <span>{filters.beds}+ bedrooms</span>}
                        {(filters.area || filters.maximum || filters.beds || filters.kind !== 'all') && (
                            <button
                                type="button"
                                className="text-button"
                                onClick={() => go('results', { purpose: filters.purpose })}
                            >
                                Clear filters
                            </button>
                        )}
                    </div>
                    {scenario === 'loading' ? (
                        <div className="loading-block">
                            <progress aria-label="Loading sample listings" />
                            <p>Finding your spaces…</p>
                            <Button type="button" className="secondary-button" onClick={() => setScenario('normal')}>
                                Finish loading
                            </Button>
                        </div>
                    ) : scenario === 'offline' ? (
                        <div className="empty-state">
                            <h2>We couldn&rsquo;t load the spaces.</h2>
                            <p>Your filters are still here. Reconnect and try again.</p>
                            <Button type="button" className="primary-button" onClick={() => setScenario('normal')}>
                                Retry sample search
                            </Button>
                        </div>
                    ) : (
                        <>
                            {visibleResults.length > 0 ? (
                                <div className={mapVisible ? 'results-layout' : 'results-layout list-only'}>
                                    <div className="results-list">
                                        <div className="property-grid results-grid">
                                            {visibleResults.map((item) => (
                                                <PrototypeListingCard
                                                    key={item.id}
                                                    listing={item}
                                                    selectable
                                                    selected={mapSelection === item.id}
                                                    highlighted={mapHighlight === item.id}
                                                    onSelect={(id) => selectMapListing(id, 'map')}
                                                    onHighlight={highlightListing}
                                                />
                                            ))}
                                        </div>
                                    </div>
                                    <DiscoveryMap
                                        id="results-map"
                                        visible={mapVisible}
                                        listings={results}
                                        selectedId={mapSelection}
                                        highlightedId={mapHighlight}
                                        onSelect={(id) => selectMapListing(id)}
                                        onHighlight={highlightListing}
                                        onLocate={(id) => selectMapListing(id, 'list')}
                                    />
                                </div>
                            ) : (
                                <div className="empty-state">
                                    <h2>A little more room in your search?</h2>
                                    <p>No spaces match these filters. Try another area or a higher budget.</p>
                                    <Button
                                        type="button"
                                        className="primary-button"
                                        onClick={() => {
                                            setScenario('normal');
                                            go('results', { purpose: filters.purpose });
                                        }}
                                    >
                                        Reset search
                                    </Button>
                                </div>
                            )}
                            {pages > 1 && (
                                <nav className="pagination" aria-label="Results pages">
                                    {Array.from({ length: pages }, (_, i) => i + 1).map((pageNumber) => (
                                        <button
                                            key={pageNumber}
                                            type="button"
                                            aria-current={pageNumber === filters.page ? 'page' : undefined}
                                            onClick={() => searchSpaces(undefined, pageNumber)}
                                        >
                                            {pageNumber}
                                        </button>
                                    ))}
                                </nav>
                            )}
                        </>
                    )}
                </section>
            )}

            {['detail', 'enquiry', 'report'].includes(screen) && (
                <section className="wrap page-section">
                    {!selected || (!publiclyVisible && !unavailable) ? (
                        <>
                            <p className="eyebrow">404 · Listing not found</p>
                            <h1 id="prototype-heading" tabIndex={-1}>
                                That space isn&rsquo;t here.
                            </h1>
                            <p>It may have moved or may not be publicly available.</p>
                            <Button type="button" className="primary-button" onClick={() => go('results')}>
                                Explore available spaces
                            </Button>
                        </>
                    ) : unavailable ? (
                        <>
                            <p className="eyebrow">No longer available</p>
                            <h1 id="prototype-heading" tabIndex={-1}>
                                This space has a new chapter.
                            </h1>
                            <p>This listing is {selected.status} and is no longer accepting enquiries.</p>
                            <Button type="button" className="primary-button" onClick={() => go('results')}>
                                Find another space
                            </Button>
                        </>
                    ) : screen === 'detail' ? (
                        <>
                            <a
                                href={href('results', { ...filters })}
                                onClick={(event) => {
                                    event.preventDefault();
                                    go('results', { ...filters });
                                }}
                            >
                                ← Back to spaces
                            </a>
                            <div className="detail-top">
                                <div>
                                    <p className="eyebrow">
                                        {selected.kind} · For {selected.purpose}
                                    </p>
                                    <h1 id="prototype-heading" tabIndex={-1}>
                                        {selected.title}
                                    </h1>
                                    <p className="muted">{selected.area}, Demo City · Approximate area</p>
                                </div>
                                <p className="detail-price">
                                    <PriceDisplay price={selected.price} purpose={selected.purpose} />
                                </p>
                            </div>
                            <button
                                type="button"
                                className="detail-gallery"
                                aria-label="Open property photo gallery"
                                onClick={() => setGalleryOpen(true)}
                            >
                                <img
                                    src={selected.photos[0]}
                                    alt={`Illustrative ${selected.kind} exterior`}
                                    width={1536}
                                    height={1024}
                                />
                                <span>
                                    View {selected.photos.length} {selected.photos.length === 1 ? 'photo' : 'photos'} ↗
                                </span>
                            </button>
                            <div className="detail-columns">
                                <div>
                                    <dl className="facts">
                                        {selected.kind === 'house' && (
                                            <>
                                                <div>
                                                    <dt>Bedrooms</dt>
                                                    <dd>{selected.beds}</dd>
                                                </div>
                                                <div>
                                                    <dt>Bathrooms</dt>
                                                    <dd>{selected.baths}</dd>
                                                </div>
                                                <div>
                                                    <dt>Furnishing</dt>
                                                    <dd>{selected.furnishing}</dd>
                                                </div>
                                            </>
                                        )}
                                        <div>
                                            <dt>Area</dt>
                                            <dd>{selected.size} m²</dd>
                                        </div>
                                    </dl>
                                    <h2>A little about this space</h2>
                                    <p className="body-copy">{selected.description}</p>
                                    <h2>Before you make a decision</h2>
                                    <p className="body-copy">
                                        Ask about availability, all fees and the terms of the offer. View the property
                                        and carry out your own checks. Listing review does not verify ownership or
                                        title.
                                    </p>
                                    <button
                                        type="button"
                                        className="text-button"
                                        onClick={() => go('report', { ...filters, listing: selected.id })}
                                    >
                                        Report this listing
                                    </button>
                                </div>
                                <aside className="enquiry-card">
                                    <p className="eyebrow">
                                        Listed by {selected.owner === 'owner' ? 'an owner' : 'an agent'}
                                    </p>
                                    <h2>{selected.owner === 'owner' ? 'Demo Owner A' : 'Demo Agent B'}</h2>
                                    <p>Interested? Ask a question or arrange a viewing directly with the publisher.</p>
                                    <Button
                                        type="button"
                                        className="primary-button"
                                        onClick={() => go('enquiry', { ...filters, listing: selected.id })}
                                    >
                                        Enquire about this space
                                    </Button>
                                    <p className="small muted">
                                        An enquiry is not a booking. SeeSpace does not collect payments.
                                    </p>
                                </aside>
                            </div>
                        </>
                    ) : receipt ? (
                        <div className="narrow">
                            <p className="eyebrow">{receipt}</p>
                            <h1 id="prototype-heading" tabIndex={-1}>
                                {screen === 'enquiry' ? 'Your enquiry is saved.' : 'Thank you for letting us know.'}
                            </h1>
                            <p>
                                {screen === 'enquiry'
                                    ? 'The sample enquiry is in the publisher inbox. Notification delivery is separate and has not been confirmed. This is not a booking.'
                                    : 'Your sample report is in the operations queue for review.'}
                            </p>
                            <p className="notice">Prototype only: nothing was sent or saved to a server.</p>
                            <Button
                                type="button"
                                className="primary-button"
                                onClick={() => go('detail', { ...filters, listing: selected.id })}
                            >
                                Back to the space
                            </Button>
                        </div>
                    ) : (
                        <div className="narrow">
                            <a
                                href={href('detail', { ...filters, listing: selected.id })}
                                onClick={(event) => {
                                    event.preventDefault();
                                    go('detail', { ...filters, listing: selected.id });
                                }}
                            >
                                ← {selected.title}
                            </a>
                            <p className="eyebrow">
                                {selected.area} · <PriceDisplay price={selected.price} purpose={selected.purpose} />
                            </p>
                            <h1 id="prototype-heading" tabIndex={-1}>
                                {screen === 'enquiry'
                                    ? 'Let\u2019s start a conversation.'
                                    : 'Something doesn\u2019t look right?'}
                            </h1>
                            <p className="notice">
                                Use fictional details only. Input stays in this open tab and disappears on refresh.
                            </p>
                            {screen === 'enquiry' ? (
                                <form className="stack-form" noValidate onSubmit={submitEnquiry}>
                                    <div>
                                        <label htmlFor={`${idPrefix}-enquiry-name`}>Your name</label>
                                        <input
                                            id={`${idPrefix}-enquiry-name`}
                                            value={form.name}
                                            onChange={(event) =>
                                                setForm((prev) => ({ ...prev, name: event.target.value }))
                                            }
                                            autoComplete="name"
                                            required
                                            aria-invalid={Boolean(errors.name)}
                                            aria-describedby={errors.name ? `${idPrefix}-name-error` : undefined}
                                        />
                                        {errors.name && (
                                            <p id={`${idPrefix}-name-error`} className="field-error">
                                                {errors.name}
                                            </p>
                                        )}
                                    </div>
                                    <div>
                                        <label htmlFor={`${idPrefix}-enquiry-email`}>Email address</label>
                                        <input
                                            id={`${idPrefix}-enquiry-email`}
                                            type="email"
                                            value={form.email}
                                            onChange={(event) =>
                                                setForm((prev) => ({ ...prev, email: event.target.value }))
                                            }
                                            autoComplete="email"
                                            placeholder="seeker@example.invalid"
                                            required
                                            aria-invalid={Boolean(errors.email)}
                                            aria-describedby={errors.email ? `${idPrefix}-email-error` : undefined}
                                        />
                                        {errors.email && (
                                            <p id={`${idPrefix}-email-error`} className="field-error">
                                                {errors.email}
                                            </p>
                                        )}
                                    </div>
                                    <div>
                                        <label htmlFor={`${idPrefix}-enquiry-message`}>
                                            What would you like to know?
                                        </label>
                                        <textarea
                                            id={`${idPrefix}-enquiry-message`}
                                            rows={5}
                                            value={form.message}
                                            onChange={(event) =>
                                                setForm((prev) => ({ ...prev, message: event.target.value }))
                                            }
                                            required
                                            minLength={10}
                                            aria-invalid={Boolean(errors.message)}
                                            aria-describedby={errors.message ? `${idPrefix}-message-error` : undefined}
                                        />
                                        {errors.message && (
                                            <p id={`${idPrefix}-message-error`} className="field-error">
                                                {errors.message}
                                            </p>
                                        )}
                                    </div>
                                    <div>
                                        <label className="check-label" htmlFor={`${idPrefix}-enquiry-consent`}>
                                            <input
                                                id={`${idPrefix}-enquiry-consent`}
                                                type="checkbox"
                                                checked={form.consent}
                                                onChange={(event) =>
                                                    setForm((prev) => ({ ...prev, consent: event.target.checked }))
                                                }
                                                required
                                                aria-invalid={Boolean(errors.consent)}
                                                aria-describedby={
                                                    errors.consent ? `${idPrefix}-consent-error` : undefined
                                                }
                                            />
                                            Share this enquiry with the listing publisher so they can respond.
                                        </label>
                                        {errors.consent && (
                                            <p id={`${idPrefix}-consent-error`} className="field-error">
                                                {errors.consent}
                                            </p>
                                        )}
                                    </div>
                                    <Button type="submit" className="primary-button" disabled={busy}>
                                        {busy ? 'Saving enquiry…' : 'Send sample enquiry'}
                                    </Button>
                                </form>
                            ) : (
                                <form className="stack-form" noValidate onSubmit={submitReport}>
                                    <div>
                                        <label htmlFor={`${idPrefix}-report-reason`}>What is the concern?</label>
                                        <select
                                            id={`${idPrefix}-report-reason`}
                                            value={form.reason}
                                            onChange={(event) =>
                                                setForm((prev) => ({ ...prev, reason: event.target.value }))
                                            }
                                        >
                                            <option>Incorrect information</option>
                                            <option>Suspicious listing</option>
                                            <option>Already unavailable</option>
                                            <option>Something else</option>
                                        </select>
                                    </div>
                                    <div>
                                        <label htmlFor={`${idPrefix}-report-detail`}>Tell us a little more</label>
                                        <textarea
                                            id={`${idPrefix}-report-detail`}
                                            rows={5}
                                            value={form.detail}
                                            onChange={(event) =>
                                                setForm((prev) => ({ ...prev, detail: event.target.value }))
                                            }
                                            required
                                            minLength={10}
                                            aria-invalid={Boolean(errors.detail)}
                                            aria-describedby={errors.detail ? `${idPrefix}-report-error` : undefined}
                                        />
                                        {errors.detail && (
                                            <p id={`${idPrefix}-report-error`} className="field-error">
                                                {errors.detail}
                                            </p>
                                        )}
                                    </div>
                                    <Button type="submit" className="primary-button" disabled={busy}>
                                        {busy ? 'Saving report…' : 'Send sample report'}
                                    </Button>
                                </form>
                            )}
                        </div>
                    )}
                </section>
            )}

            {screen === 'onboarding' && (
                <section className="wrap page-section narrow">
                    <p className="eyebrow">A good listing starts with you</p>
                    <h1 id="prototype-heading" tabIndex={-1}>
                        Make room for
                        <br />a new beginning.
                    </h1>
                    <p>
                        Owners and authorised agents can prepare listings. Publisher approval and each listing review
                        are separate steps.
                    </p>
                    <p className="notice">
                        This application is a simulation. Marketplace roles are separate from your real account&rsquo;s
                        team roles.
                    </p>
                    <form
                        className="stack-form"
                        onSubmit={(event) => {
                            event.preventDefault();
                            perform(() => {
                                setRole(applicant);
                                setPublisherApproved((prev) => ({ ...prev, [applicant]: false }));
                                setPendingApplication(true);
                                setMessage(
                                    'Application received in the demo. An operator can review it under Publisher access.',
                                );
                            });
                        }}
                    >
                        <div>
                            <label htmlFor={`${idPrefix}-publisher-kind`}>I am listing as</label>
                            <select
                                id={`${idPrefix}-publisher-kind`}
                                value={applicant}
                                onChange={(event) => setApplicant(event.target.value as 'owner' | 'agent')}
                            >
                                <option value="owner">Property owner</option>
                                <option value="agent">Authorised agent</option>
                            </select>
                        </div>
                        <label className="check-label" htmlFor={`${idPrefix}-authority-confirm`}>
                            <input id={`${idPrefix}-authority-confirm`} type="checkbox" required />I have authority to
                            advertise this property.
                        </label>
                        <Button type="submit" className="primary-button" disabled={busy || pendingApplication}>
                            {pendingApplication ? 'Application awaiting review' : 'Submit sample application'}
                        </Button>
                        {(role === 'owner' || role === 'agent') && publisherApproved[role] && (
                            <Button type="button" className="secondary-button" onClick={() => go('listings')}>
                                Open publisher workspace
                            </Button>
                        )}
                    </form>
                </section>
            )}

            {!['home', 'results', 'detail', 'enquiry', 'report', 'onboarding'].includes(screen) && (
                <section className="wrap page-section narrow">
                    <p className="eyebrow">SeeSpace · Design review</p>
                    <h1 id="prototype-heading" tabIndex={-1}>
                        {screen === 'help'
                            ? 'A little guidance.'
                            : screen === 'privacy'
                              ? 'Your privacy matters.'
                              : screen === 'terms'
                                ? 'Before you use SeeSpace.'
                                : 'Page not found.'}
                    </h1>
                    {screen === 'help' ? (
                        <p>
                            Search for houses or land, read the listing and send a private enquiry. The publisher can
                            help you arrange a viewing. For concerns, use &ldquo;Report this listing&rdquo;.
                        </p>
                    ) : screen === 'privacy' ? (
                        <p>
                            Draft notice: enquiry contact details belong in the private publisher inbox, not on public
                            listings. Retention, reply channels, operator identity and disclosure details remain subject
                            to approval (D01, D07, D10).
                        </p>
                    ) : screen === 'terms' ? (
                        <p>
                            Draft terms: this prototype does not arrange bookings, collect payments or verify property
                            ownership. Operator identity, commercial terms and legal disclosures require approval before
                            launch.
                        </p>
                    ) : (
                        <p>The requested page is not part of this review.</p>
                    )}
                    <Button type="button" className="primary-button" onClick={() => go('home')}>
                        Back to SeeSpace
                    </Button>
                </section>
            )}

            <PrototypeModal open={filterOpen} title="Find your kind of space" onClose={closeFilters}>
                <form
                    className="stack-form"
                    onSubmit={(event) => {
                        event.preventDefault();
                        searchSpaces();
                    }}
                >
                    <div className="form-grid">
                        <div>
                            <label htmlFor={`${idPrefix}-filter-purpose`}>I want to</label>
                            <select
                                id={`${idPrefix}-filter-purpose`}
                                value={search.purpose}
                                onChange={(event) =>
                                    setSearch((prev) => ({ ...prev, purpose: event.target.value as Purpose }))
                                }
                            >
                                <option value="rent">Rent</option>
                                <option value="sale">Buy</option>
                            </select>
                        </div>
                        <div>
                            <label htmlFor={`${idPrefix}-filter-kind`}>Property type</label>
                            <select
                                id={`${idPrefix}-filter-kind`}
                                value={search.kind}
                                onChange={(event) =>
                                    setSearch((prev) => ({
                                        ...prev,
                                        kind: event.target.value as Filters['kind'],
                                    }))
                                }
                            >
                                <option value="all">Houses &amp; land</option>
                                <option value="house">Houses</option>
                                <option value="land">Land</option>
                            </select>
                        </div>
                    </div>
                    <div>
                        <label htmlFor={`${idPrefix}-filter-area`}>Area in Demo City</label>
                        <input
                            id={`${idPrefix}-filter-area`}
                            value={search.area}
                            onChange={(event) => setSearch((prev) => ({ ...prev, area: event.target.value }))}
                        />
                    </div>
                    <div className="form-grid">
                        <div>
                            <label htmlFor={`${idPrefix}-filter-maximum`}>
                                Maximum price (NGN{search.purpose === 'rent' ? ' / month' : ' total'})
                            </label>
                            <input
                                id={`${idPrefix}-filter-maximum`}
                                type="number"
                                min={0}
                                value={search.maximum}
                                onChange={(event) => setSearch((prev) => ({ ...prev, maximum: event.target.value }))}
                            />
                        </div>
                        {search.kind !== 'land' && (
                            <div>
                                <label htmlFor={`${idPrefix}-filter-beds`}>Minimum bedrooms</label>
                                <select
                                    id={`${idPrefix}-filter-beds`}
                                    value={search.beds}
                                    onChange={(event) => setSearch((prev) => ({ ...prev, beds: event.target.value }))}
                                >
                                    <option value="">Any</option>
                                    <option value="1">1+</option>
                                    <option value="2">2+</option>
                                    <option value="3">3+</option>
                                    <option value="4">4+</option>
                                </select>
                            </div>
                        )}
                    </div>
                    <div>
                        <label htmlFor={`${idPrefix}-filter-sort`}>Sort by</label>
                        <select
                            id={`${idPrefix}-filter-sort`}
                            value={search.sort}
                            onChange={(event) =>
                                setSearch((prev) => ({ ...prev, sort: event.target.value as Filters['sort'] }))
                            }
                        >
                            <option value="newest">Newest first</option>
                            <option value="price-low">Price: low to high</option>
                            <option value="price-high">Price: high to low</option>
                        </select>
                    </div>
                    <Button type="submit" className="primary-button">
                        Show spaces
                    </Button>
                </form>
            </PrototypeModal>

            <PrototypeModal open={galleryOpen} title="Property photos" onClose={() => setGalleryOpen(false)}>
                {selected && (
                    <>
                        <img
                            className="gallery-image"
                            src={selected.photos[photoIndex]}
                            alt={`Illustrative ${selected.kind}, photo ${photoIndex + 1}`}
                        />
                        <div className="section-heading">
                            <button
                                type="button"
                                className="text-button"
                                disabled={photoIndex === 0}
                                onClick={() => setPhotoIndex((prev) => prev - 1)}
                            >
                                Previous
                            </button>
                            <span>
                                {photoIndex + 1} of {selected.photos.length}
                            </span>
                            <button
                                type="button"
                                className="text-button"
                                disabled={photoIndex >= selected.photos.length - 1}
                                onClick={() => setPhotoIndex((prev) => prev + 1)}
                            >
                                Next
                            </button>
                        </div>
                        <p className="small muted">Generated sample photography; no real property is advertised.</p>
                    </>
                )}
            </PrototypeModal>
        </div>
    );
}
