export type PublicListing = {
    reference: string;
    url: string;
    title: string;
    description: string;
    purpose: 'rent' | 'sale';
    category: 'house' | 'land';
    city: string;
    area: string;
    price: { amount: string; currency: string; rental_period: string | null };
    bedrooms: number | null;
    bathrooms: number | null;
    size: string | null;
    size_unit: string | null;
    media: { url: string; alt: string }[];
    publisher_display_name: string | null;
};
export type MarketplaceMetadata = {
    title: string;
    description: string;
    canonical: string;
};
