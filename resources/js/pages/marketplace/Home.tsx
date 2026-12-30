import { Form, Head, Link, useRemember } from '@inertiajs/react';
import { useId, useMemo } from 'react';
import courtyard from '@/assets/prototype/courtyard-house.png';
import { DiscoveryHistoryStatus } from '@/components/marketplace/DiscoveryHistoryStatus';
import { ListingCard } from '@/components/marketplace/ListingCard';
import { useReducedMotion } from '@/hooks/useReducedMotion';
import { useDiscoveryHistoryStatus } from '@/lib/listingHistory';
import { marketplaceRoutes } from '@/lib/routes';
import type { MarketplaceMetadata, PublicListing } from '@/types/marketplace';

export interface MarketplaceHomeProps {
    listings: PublicListing[];
    metadata: MarketplaceMetadata;
}

const headKey = (key: string) => ({ 'head-key': key });

function stripEmptyFields(data: Record<string, unknown>): Record<string, string> {
    const cleaned: Record<string, string> = {};
    for (const [key, value] of Object.entries(data)) {
        if (typeof value === 'string' && value.trim() !== '') {
            cleaned[key] = value;
        }
    }
    return cleaned;
}

export default function MarketplaceHome({ listings: initialListings, metadata }: MarketplaceHomeProps) {
    const formIdPrefix = useId();
    const reducedMotion = useReducedMotion();
    const historyStatus = useDiscoveryHistoryStatus();
    const [search, setSearch] = useRemember(
        { purpose: 'rent', category: '', city: '', area: '' },
        'marketplace.home.search',
    );

    const listings = historyStatus === 'current' ? initialListings : [];

    const areas = useMemo(() => {
        const groups = new Map<string, { city: string; area: string; count: number; land: number }>();
        for (const listing of listings) {
            const key = JSON.stringify([listing.city, listing.area]);
            const area = groups.get(key) ?? {
                city: listing.city,
                area: listing.area,
                count: 0,
                land: 0,
            };
            area.count += 1;
            if (listing.category === 'land') {
                area.land += 1;
            }
            groups.set(key, area);
        }
        return [...groups.values()];
    }, [listings]);

    return (
        <div className="marketplace-home">
            <Head title={metadata.title}>
                <meta {...headKey('description')} name="description" content={metadata.description} />
                <link {...headKey('canonical')} rel="canonical" href={metadata.canonical} />
                <meta {...headKey('og:title')} property="og:title" content={metadata.title} />
                <meta {...headKey('og:description')} property="og:description" content={metadata.description} />
                <meta {...headKey('og:url')} property="og:url" content={metadata.canonical} />
            </Head>

            <section className="hero home-hero" aria-labelledby="home-heading">
                <div className="hero-copy">
                    <p className="hero-note">A little more room for life</p>
                    <h1 id="home-heading">
                        Find a space.
                        <br />
                        Make it yours.
                    </h1>
                    <p className="hero-intro">
                        Houses to call home. Land to build on.
                        <br />
                        Your next chapter starts with a place.
                    </p>
                    <search aria-label="Find your next space" className="block">
                        <Form
                            action={marketplaceRoutes.index()}
                            method="get"
                            transform={stripEmptyFields}
                            className="search-box home-search"
                            options={{ viewTransition: !reducedMotion }}
                            aria-label="Find your next space"
                        >
                            {({ processing }) => (
                                <>
                                    <fieldset className="purpose-switch">
                                        <legend className="sr-only">Find a place to</legend>
                                        <label htmlFor={`${formIdPrefix}-rent`}>
                                            <input
                                                id={`${formIdPrefix}-rent`}
                                                type="radio"
                                                name="purpose"
                                                value="rent"
                                                checked={search.purpose === 'rent'}
                                                onChange={() => setSearch((prev) => ({ ...prev, purpose: 'rent' }))}
                                            />
                                            Rent
                                        </label>
                                        <label htmlFor={`${formIdPrefix}-sale`}>
                                            <input
                                                id={`${formIdPrefix}-sale`}
                                                type="radio"
                                                name="purpose"
                                                value="sale"
                                                checked={search.purpose === 'sale'}
                                                onChange={() => setSearch((prev) => ({ ...prev, purpose: 'sale' }))}
                                            />
                                            Buy
                                        </label>
                                    </fieldset>
                                    <div className="home-search-fields">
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
                                            />
                                        </div>
                                        <div>
                                            <label htmlFor={`${formIdPrefix}-area`}>
                                                Area <span className="muted">(optional)</span>
                                            </label>
                                            <input
                                                id={`${formIdPrefix}-area`}
                                                name="area"
                                                value={search.area}
                                                onChange={(event) =>
                                                    setSearch((prev) => ({ ...prev, area: event.target.value }))
                                                }
                                                maxLength={100}
                                                enterKeyHint="next"
                                            />
                                        </div>
                                        <div className="home-property">
                                            <label htmlFor={`${formIdPrefix}-category`}>Property type</label>
                                            <select
                                                id={`${formIdPrefix}-category`}
                                                name="category"
                                                value={search.category}
                                                onChange={(event) =>
                                                    setSearch((prev) => ({ ...prev, category: event.target.value }))
                                                }
                                            >
                                                <option value="">Houses &amp; land</option>
                                                <option value="house">Houses</option>
                                                <option value="land">Land</option>
                                            </select>
                                        </div>
                                        <button type="submit" className="primary-button" disabled={processing}>
                                            {processing ? 'Finding spaces…' : 'Find a space'}
                                            <span aria-hidden="true">↗</span>
                                        </button>
                                    </div>
                                </>
                            )}
                        </Form>
                    </search>
                    <p className="small muted">Explore published spaces. No account needed to browse.</p>
                </div>

                <figure className="hero-photo">
                    <img
                        src={courtyard}
                        alt="Illustration of a courtyard home with a shaded veranda and palms"
                        width={1536}
                        height={1024}
                        fetchPriority="high"
                    />
                    <figcaption>
                        <span>Room to begin again.</span>
                        <span>Illustration · not a listed property</span>
                    </figcaption>
                </figure>
            </section>

            <section className="home-listings" aria-labelledby="home-listings-heading">
                <div className="section-heading">
                    <div>
                        <p className="hero-note">A few places to start</p>
                        <h2 id="home-listings-heading">Space for what comes next.</h2>
                    </div>
                    <Link href={marketplaceRoutes.index()}>
                        Explore all spaces <span aria-hidden="true">↗</span>
                    </Link>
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
                    <div className="home-empty">
                        <h3>There&rsquo;s room for the first space.</h3>
                        <p>
                            No published listings are available right now. You can still explore the search and choose
                            the kind of space you&rsquo;re looking for.
                        </p>
                        <Link href={marketplaceRoutes.index()} className="text-button">
                            Browse spaces <span aria-hidden="true">↗</span>
                        </Link>
                    </div>
                )}
            </section>

            <section className="promise home-promise" aria-labelledby="home-promise-heading">
                <h2 id="home-promise-heading">A clearer way to look.</h2>
                <div>
                    <h3>Choose your kind of space</h3>
                    <p>Rent or buy. Houses or land. Start with what matters to you.</p>
                </div>
                <div>
                    <h3>See the details that matter</h3>
                    <p>Compare the asking price and its basis, the area and the space available.</p>
                </div>
            </section>

            <section className="home-discovery" aria-labelledby="home-discovery-heading">
                <div className="area-heading">
                    <h2 id="home-discovery-heading">Room for your plans.</h2>
                    <p>Two ways to begin. Choose the space that fits what comes next.</p>
                </div>
                <div className="home-discovery-grid">
                    <Link
                        href={marketplaceRoutes.index({ category: 'house', purpose: 'rent' })}
                        className="home-discovery-card home-discovery-house"
                    >
                        <span>Houses</span>
                        <h3>A place to settle in.</h3>
                        <p>Look for a house to rent, with monthly or yearly asking prices.</p>
                        <span className="area-action">
                            Explore houses for rent <span aria-hidden="true">↗</span>
                        </span>
                    </Link>
                    <Link
                        href={marketplaceRoutes.index({ category: 'land', purpose: 'sale' })}
                        className="home-discovery-card home-discovery-land"
                    >
                        <span>Land</span>
                        <h3>Start with a possibility.</h3>
                        <p>Browse land for sale, with plot size and total asking price.</p>
                        <span className="area-action">
                            Explore land for sale <span aria-hidden="true">↗</span>
                        </span>
                    </Link>
                </div>
            </section>

            {areas.length > 0 && (
                <section className="marketplace-areas" aria-labelledby="home-areas-heading">
                    <div className="area-heading">
                        <h2 id="home-areas-heading">Find your kind of neighbourhood.</h2>
                        <p>
                            Areas in the listings above. Counts describe these featured spaces, not the whole
                            neighbourhood.
                        </p>
                    </div>
                    <div className="area-grid">
                        {areas.map((area) => (
                            <Link
                                key={JSON.stringify([area.city, area.area])}
                                href={marketplaceRoutes.index({ city: area.city, area: area.area })}
                                className={area.land === area.count ? 'area-card area-land' : 'area-card'}
                            >
                                <span>{area.city}</span>
                                <h3>{area.area}</h3>
                                <p>
                                    {area.count} {area.count === 1 ? 'featured space' : 'featured spaces'}
                                </p>
                                <span className="area-action">
                                    Explore this area <span aria-hidden="true">↗</span>
                                </span>
                            </Link>
                        ))}
                    </div>
                </section>
            )}
        </div>
    );
}
