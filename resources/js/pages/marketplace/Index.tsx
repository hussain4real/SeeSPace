import { Form, Head, Link, useRemember } from '@inertiajs/react';
import { useEffect, useId, useMemo, useRef, useState } from 'react';
import { DiscoveryHistoryStatus } from '@/components/marketplace/DiscoveryHistoryStatus';
import { ListingCard } from '@/components/marketplace/ListingCard';
import { usePreserveSearchDraft } from '@/hooks/useMarketplaceSearchFeedback';
import { useDiscoveryHistoryStatus } from '@/lib/listingHistory';
import { marketplaceRoutes } from '@/lib/routes';
import type {
    MarketplaceFilters,
    MarketplaceMetadata,
    MarketplaceOptions,
    MarketplacePagination,
    PublicListing,
} from '@/types/marketplace';

export interface MarketplaceIndexProps {
    listings: PublicListing[];
    filters: MarketplaceFilters;
    pagination: MarketplacePagination;
    options: MarketplaceOptions;
    metadata: MarketplaceMetadata;
}

const headKey = (key: string) => ({ 'head-key': key });

function editableFilters(filters: MarketplaceFilters) {
    return {
        purpose: filters.purpose ?? '',
        category: filters.category ?? '',
        city: filters.city ?? '',
        area: filters.area ?? '',
        currency: filters.currency ?? '',
        rental_period: filters.rental_period ?? '',
        min_price: filters.min_price ?? '',
        max_price: filters.max_price ?? '',
        bedrooms: filters.bedrooms ?? '',
        bathrooms: filters.bathrooms ?? '',
        sort: filters.sort ?? 'newest',
    };
}

function hasAdvancedFilters(filters: MarketplaceFilters): boolean {
    return Boolean(
        filters.currency ||
        filters.rental_period ||
        filters.min_price ||
        filters.max_price ||
        filters.bedrooms ||
        filters.bathrooms ||
        (filters.sort && filters.sort !== 'newest'),
    );
}

function cleanFilterPayload(data: Record<string, unknown>): Record<string, string> {
    const cleaned: Record<string, string> = {};
    const purpose = typeof data.purpose === 'string' ? data.purpose : '';
    const category = typeof data.category === 'string' ? data.category : '';

    for (const [key, value] of Object.entries(data)) {
        if (typeof value !== 'string' || value.trim() === '') {
            continue;
        }
        if (key === 'rental_period' && purpose !== 'rent') {
            continue;
        }
        if ((key === 'bedrooms' || key === 'bathrooms') && category !== 'house') {
            continue;
        }
        if (key === 'sort' && value === 'newest') {
            continue;
        }
        cleaned[key] = value;
    }

    return cleaned;
}

export default function MarketplaceIndex({
    listings: initialListings,
    filters,
    pagination,
    options,
    metadata,
}: MarketplaceIndexProps) {
    const formIdPrefix = useId();
    const historyStatus = useDiscoveryHistoryStatus();
    const preserveSearchDraft = usePreserveSearchDraft();
    const [search, setSearch] = useRemember(editableFilters(filters), 'marketplace.index.search');
    const searchPanelRef = useRef<HTMLElement>(null);
    const [condensed, setCondensed] = useState(false);

    const filtersKey = JSON.stringify(filters);
    const lastFiltersKeyRef = useRef(filtersKey);

    useEffect(() => {
        if (lastFiltersKeyRef.current === filtersKey) {
            return;
        }
        lastFiltersKeyRef.current = filtersKey;

        if (!preserveSearchDraft()) {
            setSearch(editableFilters(filters));
        }
    }, [filters, filtersKey, preserveSearchDraft, setSearch]);

    useEffect(() => {
        const panel = searchPanelRef.current;
        if (!panel || typeof IntersectionObserver === 'undefined') {
            return;
        }

        const observer = new IntersectionObserver(([entry]) => {
            setCondensed(!entry.isIntersecting && entry.boundingClientRect.bottom < 0);
        });
        observer.observe(panel);
        return () => observer.disconnect();
    }, []);

    const listings = historyStatus === 'current' ? initialListings : [];
    const priceComparison = search.min_price !== '' || search.max_price !== '' || search.sort !== 'newest';
    const defaultDetailsOpen = hasAdvancedFilters(filters);

    function editSearch() {
        const panel = searchPanelRef.current;
        panel?.querySelector<HTMLSelectElement>('[name="purpose"]')?.focus({ preventScroll: true });
        panel?.scrollIntoView({
            behavior: window.matchMedia('(prefers-reduced-motion: reduce)').matches ? 'instant' : 'smooth',
            block: 'start',
        });
    }

    const searchSummary = useMemo(
        () =>
            [
                filters.purpose === 'rent' ? 'For rent' : filters.purpose === 'sale' ? 'For sale' : 'Rent & buy',
                filters.category === 'house' ? 'Houses' : filters.category === 'land' ? 'Land' : '',
                filters.area,
                filters.city,
            ]
                .filter(Boolean)
                .join(' · '),
        [filters.area, filters.category, filters.city, filters.purpose],
    );

    const areas = useMemo(() => {
        const groups = new Map<string, { city: string; area: string; count: number; houses: number; land: number }>();
        for (const listing of listings) {
            const key = JSON.stringify([listing.city, listing.area]);
            const group = groups.get(key) ?? {
                city: listing.city,
                area: listing.area,
                count: 0,
                houses: 0,
                land: 0,
            };
            group.count += 1;
            if (listing.category === 'house') {
                group.houses += 1;
            } else {
                group.land += 1;
            }
            groups.set(key, group);
        }
        return [...groups.values()].slice(0, 3);
    }, [listings]);

    function areaUrl(city: string, area: string) {
        return marketplaceRoutes.index({
            ...filters,
            cursor: undefined,
            city,
            area,
        });
    }

    return (
        <section style={{ overflowAnchor: 'none' }}>
            <Head title={metadata.title}>
                <meta {...headKey('description')} name="description" content={metadata.description} />
                <link {...headKey('canonical')} rel="canonical" href={metadata.canonical} />
                <meta {...headKey('og:title')} property="og:title" content={metadata.title} />
                <meta {...headKey('og:description')} property="og:description" content={metadata.description} />
                <meta {...headKey('og:url')} property="og:url" content={metadata.canonical} />
            </Head>

            <div className="marketplace-hero">
                <div>
                    <p className="hero-note">Room for your next chapter</p>
                    <h1>
                        Find a space.
                        <br />
                        Make it yours.
                    </h1>
                    <p className="hero-description">Houses and land, with room to imagine what comes next.</p>
                </div>
                <div className="hero-paths" aria-label="Start your search">
                    <Link href={marketplaceRoutes.index({ purpose: 'rent' })}>
                        <span>Somewhere to settle</span>
                        <strong>Find a rental</strong>
                        <span aria-hidden="true">↗</span>
                    </Link>
                    <Link href={marketplaceRoutes.index({ purpose: 'sale' })}>
                        <span>A place to make your own</span>
                        <strong>Explore for sale</strong>
                        <span aria-hidden="true">↗</span>
                    </Link>
                </div>
            </div>

            <search
                id="search-panel"
                ref={searchPanelRef}
                className="marketplace-search block"
                aria-label="Search houses and land"
            >
                <Form
                    action={marketplaceRoutes.index()}
                    method="get"
                    transform={cleanFilterPayload}
                    className="marketplace-search-form"
                    options={{ preserveState: true }}
                >
                    {({ processing }) => (
                        <>
                            <div className="search-fields">
                                <div>
                                    <label htmlFor={`${formIdPrefix}-purpose`}>Purpose</label>
                                    <select
                                        id={`${formIdPrefix}-purpose`}
                                        name="purpose"
                                        value={search.purpose}
                                        onChange={(event) => {
                                            const purpose = event.target.value;
                                            setSearch((prev) => ({
                                                ...prev,
                                                purpose,
                                                rental_period: purpose === 'rent' ? prev.rental_period : '',
                                            }));
                                        }}
                                        required={priceComparison}
                                        className="search-control"
                                    >
                                        <option value="">Rent &amp; buy</option>
                                        <option value="rent">Rent</option>
                                        <option value="sale">Buy</option>
                                    </select>
                                </div>
                                <div>
                                    <label htmlFor={`${formIdPrefix}-category`}>Property</label>
                                    <select
                                        id={`${formIdPrefix}-category`}
                                        name="category"
                                        value={search.category}
                                        onChange={(event) => {
                                            const category = event.target.value;
                                            setSearch((prev) => ({
                                                ...prev,
                                                category,
                                                bedrooms: category === 'house' ? prev.bedrooms : '',
                                                bathrooms: category === 'house' ? prev.bathrooms : '',
                                            }));
                                        }}
                                        className="search-control"
                                    >
                                        <option value="">Houses &amp; land</option>
                                        <option value="house">Houses</option>
                                        <option value="land">Land</option>
                                    </select>
                                </div>
                                <div>
                                    <label htmlFor={`${formIdPrefix}-city`}>City</label>
                                    <input
                                        id={`${formIdPrefix}-city`}
                                        name="city"
                                        value={search.city}
                                        onChange={(event) =>
                                            setSearch((prev) => ({ ...prev, city: event.target.value }))
                                        }
                                        maxLength={100}
                                        autoComplete="address-level2"
                                        enterKeyHint="next"
                                        className="search-control"
                                    />
                                </div>
                                <div>
                                    <label htmlFor={`${formIdPrefix}-area`}>Area</label>
                                    <input
                                        id={`${formIdPrefix}-area`}
                                        name="area"
                                        value={search.area}
                                        onChange={(event) =>
                                            setSearch((prev) => ({ ...prev, area: event.target.value }))
                                        }
                                        maxLength={100}
                                        enterKeyHint="search"
                                        className="search-control"
                                    />
                                </div>
                            </div>

                            <details className="search-more" open={defaultDetailsOpen || undefined}>
                                <summary className="cursor-pointer">Price &amp; more filters</summary>
                                <div className="search-fields search-extra">
                                    {options.currencies.length > 0 && (
                                        <>
                                            <div>
                                                <label htmlFor={`${formIdPrefix}-currency`}>Currency</label>
                                                <select
                                                    id={`${formIdPrefix}-currency`}
                                                    name="currency"
                                                    value={search.currency}
                                                    onChange={(event) =>
                                                        setSearch((prev) => ({ ...prev, currency: event.target.value }))
                                                    }
                                                    required={priceComparison}
                                                    className="search-control"
                                                >
                                                    <option value="">Choose currency</option>
                                                    {options.currencies.map((currency) => (
                                                        <option key={currency} value={currency}>
                                                            {currency}
                                                        </option>
                                                    ))}
                                                </select>
                                            </div>
                                            {search.purpose === 'rent' && (
                                                <div>
                                                    <label htmlFor={`${formIdPrefix}-rental-period`}>
                                                        Rental period
                                                    </label>
                                                    <select
                                                        id={`${formIdPrefix}-rental-period`}
                                                        name="rental_period"
                                                        value={search.rental_period}
                                                        onChange={(event) =>
                                                            setSearch((prev) => ({
                                                                ...prev,
                                                                rental_period: event.target.value,
                                                            }))
                                                        }
                                                        required={priceComparison}
                                                        className="search-control"
                                                    >
                                                        <option value="">Choose period</option>
                                                        {options.rental_periods.map((period) => (
                                                            <option key={period} value={period}>
                                                                Per {period}
                                                            </option>
                                                        ))}
                                                    </select>
                                                </div>
                                            )}
                                            <div>
                                                <label htmlFor={`${formIdPrefix}-min-price`}>Minimum price</label>
                                                <input
                                                    id={`${formIdPrefix}-min-price`}
                                                    name="min_price"
                                                    value={search.min_price}
                                                    onChange={(event) =>
                                                        setSearch((prev) => ({
                                                            ...prev,
                                                            min_price: event.target.value,
                                                        }))
                                                    }
                                                    inputMode="decimal"
                                                    pattern="(0|[1-9][0-9]{0,12})(\.[0-9]{1,4})?"
                                                    className="search-control"
                                                />
                                            </div>
                                            <div>
                                                <label htmlFor={`${formIdPrefix}-max-price`}>Maximum price</label>
                                                <input
                                                    id={`${formIdPrefix}-max-price`}
                                                    name="max_price"
                                                    value={search.max_price}
                                                    onChange={(event) =>
                                                        setSearch((prev) => ({
                                                            ...prev,
                                                            max_price: event.target.value,
                                                        }))
                                                    }
                                                    inputMode="decimal"
                                                    pattern="(0|[1-9][0-9]{0,12})(\.[0-9]{1,4})?"
                                                    className="search-control"
                                                />
                                            </div>
                                        </>
                                    )}

                                    {search.category === 'house' && (
                                        <>
                                            <div>
                                                <label htmlFor={`${formIdPrefix}-bedrooms`}>Minimum bedrooms</label>
                                                <input
                                                    id={`${formIdPrefix}-bedrooms`}
                                                    name="bedrooms"
                                                    value={search.bedrooms}
                                                    onChange={(event) =>
                                                        setSearch((prev) => ({ ...prev, bedrooms: event.target.value }))
                                                    }
                                                    type="number"
                                                    min={1}
                                                    max={65535}
                                                    className="search-control"
                                                />
                                            </div>
                                            <div>
                                                <label htmlFor={`${formIdPrefix}-bathrooms`}>Minimum bathrooms</label>
                                                <input
                                                    id={`${formIdPrefix}-bathrooms`}
                                                    name="bathrooms"
                                                    value={search.bathrooms}
                                                    onChange={(event) =>
                                                        setSearch((prev) => ({
                                                            ...prev,
                                                            bathrooms: event.target.value,
                                                        }))
                                                    }
                                                    type="number"
                                                    min={1}
                                                    max={65535}
                                                    className="search-control"
                                                />
                                            </div>
                                        </>
                                    )}

                                    <div>
                                        <label htmlFor={`${formIdPrefix}-sort`}>Sort</label>
                                        <select
                                            id={`${formIdPrefix}-sort`}
                                            name="sort"
                                            value={search.sort}
                                            onChange={(event) =>
                                                setSearch((prev) => ({ ...prev, sort: event.target.value }))
                                            }
                                            className="search-control"
                                        >
                                            <option value="newest">Newest approved</option>
                                            {options.currencies.length > 0 && (
                                                <option value="price_asc">Price: low to high</option>
                                            )}
                                            {options.currencies.length > 0 && (
                                                <option value="price_desc">Price: high to low</option>
                                            )}
                                        </select>
                                    </div>
                                </div>
                                {options.currencies.length === 0 ? (
                                    <p className="small muted pt-3">Price filters are not available right now.</p>
                                ) : (
                                    <p className="small muted pt-3">
                                        Compare prices within one purpose, currency and rental period.
                                    </p>
                                )}
                            </details>

                            <div className="search-actions">
                                <button type="submit" className="primary-button" disabled={processing}>
                                    {processing ? 'Searching…' : 'Find a space'}
                                </button>
                                <Link href={marketplaceRoutes.index()}>Clear filters</Link>
                            </div>
                        </>
                    )}
                </Form>
            </search>

            <div className={condensed ? 'results-toolbar is-condensed' : 'results-toolbar'}>
                <div>
                    <h2 id="results-heading" tabIndex={-1}>
                        {listings.length > 0 ? 'Spaces to consider' : 'Your search'}
                    </h2>
                    <p>{searchSummary}</p>
                </div>
                <div className="results-tools">
                    {historyStatus === 'current' && (
                        <span className="small">
                            {listings.length} {listings.length === 1 ? 'space' : 'spaces'} on this page
                        </span>
                    )}
                    {condensed && (
                        <button
                            type="button"
                            className="secondary-button"
                            aria-controls="search-panel"
                            onClick={editSearch}
                        >
                            Edit search
                        </button>
                    )}
                </div>
            </div>

            {historyStatus !== 'current' ? (
                <DiscoveryHistoryStatus />
            ) : listings.length > 0 ? (
                <div className="marketplace-grid">
                    {listings.map((listing) => (
                        <ListingCard key={listing.reference} listing={listing} />
                    ))}
                </div>
            ) : (
                <div className="marketplace-empty">
                    <p className="hero-note">A little more room to look</p>
                    <h2>No spaces found</h2>
                    <p>
                        There are no published spaces matching this search right now. Try another city or area, or start
                        again.
                    </p>
                    <Link href={marketplaceRoutes.index()} className="secondary-button">
                        Browse all spaces
                    </Link>
                </div>
            )}

            {historyStatus === 'current' && (pagination.previous || pagination.next) && (
                <nav className="marketplace-pagination" aria-label="Results pages">
                    {pagination.previous ? (
                        <Link href={pagination.previous} className="secondary-button">
                            Previous
                        </Link>
                    ) : (
                        <span />
                    )}
                    {pagination.next && (
                        <Link href={pagination.next} className="secondary-button">
                            Next
                        </Link>
                    )}
                </nav>
            )}

            {areas.length > 0 && (
                <section className="marketplace-areas" aria-labelledby="area-heading">
                    <div className="area-heading">
                        <h2 id="area-heading">Start with an area.</h2>
                        <p>
                            Places represented on this page. Counts describe these results, not the whole neighbourhood.
                        </p>
                    </div>
                    <div className="area-grid">
                        {areas.map((area) => (
                            <Link
                                key={JSON.stringify([area.city, area.area])}
                                href={areaUrl(area.city, area.area)}
                                className={area.land > area.houses ? 'area-card area-land' : 'area-card'}
                            >
                                <span>{area.city}</span>
                                <h3>{area.area}</h3>
                                <p>
                                    {area.count} {area.count === 1 ? 'space' : 'spaces'} on this page
                                </p>
                                <p className="small">
                                    {area.houses > 0 && `${area.houses} ${area.houses === 1 ? 'house' : 'houses'}`}
                                    {area.houses > 0 && area.land > 0 && ' · '}
                                    {area.land > 0 && `${area.land} land ${area.land === 1 ? 'listing' : 'listings'}`}
                                </p>
                                <span className="area-action">
                                    Explore this area <span aria-hidden="true">↗</span>
                                </span>
                            </Link>
                        ))}
                    </div>
                </section>
            )}
        </section>
    );
}
