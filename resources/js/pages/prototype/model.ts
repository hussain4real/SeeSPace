import courtyard from '@/assets/prototype/courtyard-house.png';
import family from '@/assets/prototype/family-house.png';
import land from '@/assets/prototype/land-plot.png';

export type Purpose = 'rent' | 'sale';
export type ListingStatus =
    | 'draft'
    | 'pending'
    | 'published'
    | 'rejected'
    | 'withdrawn'
    | 'rented'
    | 'sold'
    | 'suspended';
export type DemoRole = 'guest' | 'owner' | 'agent' | 'operator';
export type Screen =
    | 'home'
    | 'results'
    | 'detail'
    | 'enquiry'
    | 'report'
    | 'onboarding'
    | 'listings'
    | 'editor'
    | 'preview'
    | 'inbox'
    | 'queue'
    | 'review'
    | 'reports'
    | 'publishers'
    | 'deliveries'
    | 'help'
    | 'privacy'
    | 'terms'
    | 'missing';
export type Scenario =
    | 'normal'
    | 'loading'
    | 'empty'
    | 'offline'
    | 'expired'
    | 'stale'
    | 'upload-failure'
    | 'delivery-failure'
    | 'revoked';

type ListingBase = {
    id: string;
    title: string;
    purpose: Purpose;
    price: number;
    area: string;
    size: number;
    description: string;
    status: ListingStatus;
    owner: 'owner' | 'agent';
    photos: string[];
    revision: number;
    feedback: string;
    history: string[];
};

export type Listing = ListingBase &
    ({ kind: 'house'; beds: number; baths: number; furnishing: string } | { kind: 'land' });

export type Enquiry = {
    id: string;
    listingId: string;
    name: string;
    email: string;
    message: string;
    delivery: 'queued' | 'failed' | 'delivered';
    read: boolean;
};

export type Report = {
    id: string;
    listingId: string;
    reason: string;
    detail: string;
    resolved: boolean;
};

export type Filters = {
    purpose: Purpose;
    kind: 'all' | 'house' | 'land';
    area: string;
    maximum: string;
    beds: string;
    sort: 'newest' | 'price-low' | 'price-high';
    page: number;
};

export const photos = { courtyard, family, land };

export const screenNames: Record<Screen, string> = {
    home: 'A place for your next chapter',
    results: 'Find your space',
    detail: 'Property details',
    enquiry: 'Enquire about this space',
    report: 'Report this listing',
    onboarding: 'Start listing with SeeSpace',
    listings: 'Your listings',
    editor: 'Prepare your listing',
    preview: 'Review your draft',
    inbox: 'Your enquiries',
    queue: 'Review queue',
    review: 'Review a submission',
    reports: 'Listing reports',
    publishers: 'Publisher access',
    deliveries: 'Notification delivery',
    help: 'Help with SeeSpace',
    privacy: 'Privacy notice',
    terms: 'Terms of use',
    missing: 'Page not found',
};

export const scenarioNames: Record<Scenario, string> = {
    normal: 'Normal',
    loading: 'Loading',
    empty: 'Empty results',
    offline: 'Offline / retry',
    expired: 'Expired session',
    stale: 'Stale edit / review',
    'upload-failure': 'Failed photo',
    'delivery-failure': 'Failed notification',
    revoked: 'Revoked agent mandate',
};

export const publisherScreens: Screen[] = ['listings', 'editor', 'preview', 'inbox'];
export const operationScreens: Screen[] = ['queue', 'review', 'reports', 'publishers', 'deliveries'];

export function isScreen(value: string | null): value is Screen {
    return value !== null && Object.hasOwn(screenNames, value);
}

export function priceLabel(item: Pick<Listing, 'price' | 'purpose'>): string {
    return `₦${new Intl.NumberFormat('en-NG').format(item.price)}${item.purpose === 'rent' ? ' / month' : ''}`;
}

export function makeInitialReports(): Report[] {
    return [
        {
            id: 'R001',
            listingId: 'SS102',
            reason: 'Incorrect information',
            detail: 'Sample report: the advertised area needs clarification.',
            resolved: false,
        },
    ];
}

export function makeFixtures(): Listing[] {
    const base = {
        revision: 1,
        feedback: '',
        history: ['Draft created · sample history'],
        description:
            'An easy place to settle into, with natural light and room for everyday life. Explore the illustrative photos, then ask the publisher about availability and arrange a viewing. The area shown is approximate. All details are fictional.',
        photos: [courtyard],
        size: 145,
        area: 'Garden District',
        price: 250000,
        purpose: 'rent' as const,
        status: 'published' as const,
        owner: 'owner' as const,
    };

    return [
        {
            ...base,
            id: 'SS101',
            title: 'Garden courtyard house',
            kind: 'house',
            beds: 3,
            baths: 2,
            furnishing: 'Unfurnished',
        },
        {
            ...base,
            id: 'SS102',
            title: 'Hillview family house',
            kind: 'house',
            beds: 4,
            baths: 3,
            furnishing: 'Semi-furnished',
            area: 'Hillview',
            size: 220,
            price: 85000000,
            purpose: 'sale',
            owner: 'agent',
            photos: [family],
        },
        {
            ...base,
            id: 'SS103',
            title: 'Riverside compact house',
            kind: 'house',
            beds: 2,
            baths: 1,
            furnishing: 'Unfurnished',
            area: 'Riverside',
            size: 95,
            price: 180000,
            status: 'draft',
            photos: [],
        },
        {
            ...base,
            id: 'SS104',
            title: 'Cedar corner plot',
            kind: 'land',
            area: 'Cedar Quarter',
            size: 600,
            price: 12000000,
            purpose: 'sale',
            status: 'pending',
            owner: 'agent',
            photos: [land],
            history: ['Revision 1 submitted for review · sample history'],
        },
        {
            ...base,
            id: 'SS105',
            title: 'Parkside house',
            kind: 'house',
            beds: 3,
            baths: 2,
            furnishing: 'Unfurnished',
            area: 'Parkside',
            size: 125,
            price: 210000,
            status: 'rented',
            photos: [family],
        },
        {
            ...base,
            id: 'SS106',
            title: 'Terrace house',
            kind: 'house',
            beds: 3,
            baths: 2,
            furnishing: 'Unfurnished',
            area: 'Hillview',
            size: 175,
            price: 74000000,
            purpose: 'sale',
            status: 'rejected',
            feedback: 'Add a clear exterior photo and describe the approximate area.',
            photos: [family],
        },
        {
            ...base,
            id: 'SS107',
            title: 'Meadow neighbourhood plot',
            kind: 'land',
            area: 'Meadow',
            size: 450,
            price: 9500000,
            purpose: 'sale',
            photos: [land],
        },
        {
            ...base,
            id: 'SS108',
            title: 'Garden growing plot',
            kind: 'land',
            area: 'Garden District',
            size: 300,
            price: 45000,
            photos: [land],
        },
        {
            ...base,
            id: 'SS109',
            title: 'Quiet courtyard home',
            kind: 'house',
            beds: 2,
            baths: 2,
            furnishing: 'Unfurnished',
            area: 'Parkside',
            size: 110,
            price: 190000,
        },
        {
            ...base,
            id: 'SS110',
            title: 'Sunlit garden house',
            kind: 'house',
            beds: 3,
            baths: 2,
            furnishing: 'Unfurnished',
            area: 'Hillview',
            size: 140,
            price: 290000,
            photos: [family],
        },
    ];
}
