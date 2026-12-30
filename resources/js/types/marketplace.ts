export type PublicListingPrice = {
    amount: string;
    currency: string;
    rental_period: 'month' | 'year' | null;
};

export type PublicListingMedia = {
    url: string;
    alt: string;
};

export type PublicListing = {
    reference: string;
    url: string;
    title: string;
    description: string;
    purpose: 'rent' | 'sale';
    category: 'house' | 'land';
    city: string;
    area: string;
    price: PublicListingPrice;
    bedrooms: number | null;
    bathrooms: number | null;
    size: string | null;
    size_unit: string | null;
    media: PublicListingMedia[];
    publisher_display_name: string | null;
};

export type MarketplaceMetadata = {
    title: string;
    description: string;
    canonical: string;
};

export type MarketplacePagination = {
    next: string | null;
    previous: string | null;
};

export type MarketplaceOptions = {
    currencies: string[];
    rental_periods: ('month' | 'year')[];
};

export type MarketplaceFilters = Record<string, string>;
