import { Link } from '@inertiajs/react';
import { ImageOff } from 'lucide-react';
import { ListingCover } from '@/components/marketplace/ListingCover';
import { ListingLink } from '@/components/marketplace/ListingLink';
import { formatListingSize, formatPriceBasis } from '@/lib/utils';
import type { PublicListing } from '@/types/marketplace';

export function ListingCard({ listing }: { listing: PublicListing }) {
    const sizeText = formatListingSize(listing.size, listing.size_unit);
    const hasFacts =
        (listing.category === 'house' && (listing.bedrooms !== null || listing.bathrooms !== null)) ||
        sizeText !== null;

    return (
        <article className={`space-card public-card space-${listing.category}`}>
            <div className={`public-media media-${listing.category}`}>
                <span className="listing-purpose">
                    {listing.category === 'house' ? 'House' : 'Land'} for {listing.purpose === 'sale' ? 'sale' : 'rent'}
                </span>
                <ListingCover image={listing.media[0]} decorative>
                    <div className="media-unavailable">
                        <ImageOff size={24} aria-hidden="true" />
                        <span>Photos not available</span>
                    </div>
                </ListingCover>
            </div>
            <div className="public-card-content">
                <p className="public-price">
                    {listing.price.currency} {listing.price.amount} <span>{formatPriceBasis(listing.price)}</span>
                </p>
                <h2>
                    <Link href={listing.url}>{listing.title}</Link>
                </h2>
                <p className="muted">
                    {listing.area}, {listing.city}
                </p>
                {listing.publisher_display_name && (
                    <p className="muted public-publisher">Listed by {listing.publisher_display_name}</p>
                )}
                {hasFacts && (
                    <ul className="public-facts" aria-label="Property features">
                        {listing.category === 'house' && listing.bedrooms !== null && <li>{listing.bedrooms} beds</li>}
                        {listing.category === 'house' && listing.bathrooms !== null && (
                            <li>{listing.bathrooms} baths</li>
                        )}
                        {sizeText && <li>{sizeText}</li>}
                    </ul>
                )}
                <div className="public-card-actions">
                    <Link href={listing.url} aria-label={`View ${listing.title}`}>
                        View space <span aria-hidden="true">↗</span>
                    </Link>
                    <ListingLink url={listing.url} title={listing.title} />
                </div>
            </div>
        </article>
    );
}
