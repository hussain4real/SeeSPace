import { Head, Link } from '@inertiajs/react';
import { marketplaceRoutes } from '@/lib/routes';

export interface InvalidFiltersProps {
    filterErrors: string[];
}

const robotsMeta = { 'head-key': 'robots' };

export default function InvalidFilters({ filterErrors }: InvalidFiltersProps) {
    return (
        <section className="marketplace-status">
            <Head title="Check your search">
                <meta {...robotsMeta} name="robots" content="noindex" />
            </Head>
            <h1>Check your search</h1>
            <ul className="list-disc space-y-3 py-6 pl-6">
                {filterErrors.map((error) => (
                    <li key={error}>{error}</li>
                ))}
            </ul>
            <Link href={marketplaceRoutes.index()} className="primary-button">
                Start a new search
            </Link>
        </section>
    );
}
