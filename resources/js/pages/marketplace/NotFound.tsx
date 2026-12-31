import { Head, Link } from '@inertiajs/react';
import { home, marketplaceRoutes } from '@/lib/routes';

const robotsMeta = { 'head-key': 'robots' };

export default function NotFound() {
    return (
        <section className="marketplace-status">
            <Head title="Listing unavailable">
                <meta {...robotsMeta} name="robots" content="noindex" />
            </Head>
            <h1>Listing unavailable</h1>
            <p className="muted py-6">This listing is not available to view.</p>
            <div className="flex flex-wrap items-center gap-4">
                <Link href={marketplaceRoutes.index()} className="primary-button">
                    Browse available listings
                </Link>
                <Link href={home()} className="secondary-button">
                    Go home
                </Link>
            </div>
        </section>
    );
}
