import { Head, Link } from '@inertiajs/react';
import { ImageOff } from 'lucide-react';
import { ListingCover } from '@/components/marketplace/ListingCover';
import { ListingLink } from '@/components/marketplace/ListingLink';
import { marketplaceRoutes } from '@/lib/routes';
import { formatListingSize, formatNgnPrice, formatPriceBasis } from '@/lib/utils';
import type { MarketplaceMetadata, PublicListing } from '@/types/marketplace';

export interface MarketplaceShowProps {
    listing: PublicListing;
    metadata: MarketplaceMetadata;
}

const headKey = (key: string) => ({ 'head-key': key });

export default function MarketplaceShow({ listing, metadata }: MarketplaceShowProps) {
    const cover = listing.media[0];
    const sizeText = formatListingSize(listing.size, listing.size_unit);
    const priceBasis = listing.price.rental_period ? formatPriceBasis(listing.price) : 'Sale total';
    const hasBedrooms = listing.category === 'house' && listing.bedrooms !== null;
    const hasBathrooms = listing.category === 'house' && listing.bathrooms !== null;

    return (
        <article>
            <Head title={metadata.title}>
                <meta {...headKey('description')} name="description" content={metadata.description} />
                <link {...headKey('canonical')} rel="canonical" href={metadata.canonical} />
                <meta {...headKey('og:title')} property="og:title" content={metadata.title} />
                <meta {...headKey('og:description')} property="og:description" content={metadata.description} />
                <meta {...headKey('og:url')} property="og:url" content={metadata.canonical} />
            </Head>

            <div className="detail-heading">
                <Link href={marketplaceRoutes.index()} className="text-button">
                    ← Browse spaces
                </Link>
                <p className="hero-note">
                    {listing.category === 'house' ? 'House' : 'Land'} for {listing.purpose === 'sale' ? 'sale' : 'rent'}
                </p>
                <h1>{listing.title}</h1>
                <p className="detail-location">
                    {listing.area}, {listing.city}
                </p>
                {listing.publisher_display_name && (
                    <p className="muted public-publisher">Listed by {listing.publisher_display_name}</p>
                )}
            </div>

            <div className="marketplace-detail">
                <div>
                    <div className={`detail-media media-${listing.category}`}>
                        <ListingCover key={cover?.url} image={cover}>
                            <ImageOff size={32} aria-hidden="true" />
                            <p>Photos not available</p>
                            <span>There are no photos to view for this listing.</span>
                        </ListingCover>
                    </div>

                    <section className="detail-description">
                        <h2>About this space</h2>
                        <p>{listing.description}</p>
                    </section>

                    <section className="detail-area">
                        <h2>{listing.area}</h2>
                        <p>{listing.city}</p>
                        <p className="muted">
                            Location is shared at city and area level. A precise map location is not available.
                        </p>
                        <Link
                            href={marketplaceRoutes.index({
                                city: listing.city,
                                area: listing.area,
                            })}
                            className="text-button"
                        >
                            Explore spaces in this area
                        </Link>
                    </section>
                </div>

                <aside className="detail-summary" aria-label="Price and property features">
                    <p>{listing.purpose === 'sale' ? 'Asking price' : 'Rental price'}</p>
                    <h2 className="public-price">{formatNgnPrice(listing.price)}</h2>
                    <p className="capitalize">
                        {listing.price.currency} · {priceBasis}
                    </p>
                    <dl>
                        {hasBedrooms && (
                            <>
                                <dt>Bedrooms</dt>
                                <dd>{listing.bedrooms}</dd>
                            </>
                        )}
                        {hasBathrooms && (
                            <>
                                <dt>Bathrooms</dt>
                                <dd>{listing.bathrooms}</dd>
                            </>
                        )}
                        {sizeText && (
                            <>
                                <dt>Size</dt>
                                <dd>{sizeText}</dd>
                            </>
                        )}
                        <dt>Property</dt>
                        <dd>{listing.category === 'house' ? 'House' : 'Land'}</dd>
                    </dl>
                    <p className="small muted mb-4">
                        Enquiries are nonbinding requests for information or a viewing. SeeSpace does not take online
                        bookings or payments.
                    </p>
                    <ListingLink url={listing.url} title={listing.title} />
                </aside>
            </div>
        </article>
    );
}
