import '../../css/prototype.css';
import '../../css/marketplace.css';
import { Link } from '@inertiajs/react';
import type { ReactNode } from 'react';
import { PreserveSearchDraftContext, useMarketplaceSearchFeedback } from '@/hooks/useMarketplaceSearchFeedback';
import { home, marketplaceRoutes } from '@/lib/routes';

export default function MarketplaceLayout({ children }: { children: ReactNode }) {
    const { announcement, captureIntent, preserveSearchDraft } = useMarketplaceSearchFeedback();

    return (
        <PreserveSearchDraftContext.Provider value={preserveSearchDraft}>
            <div className="prototype marketplace" onClickCapture={captureIntent} onSubmitCapture={captureIntent}>
                <p id="search-status" className="sr-only" role="status" aria-live="polite" aria-atomic="true">
                    {announcement}
                </p>
                <a href="#marketplace-content" className="skip-link">
                    Skip to content
                </a>
                <header className="site-header">
                    <div className="wrap header-inner">
                        <Link href={home()} className="wordmark" aria-label="SeeSpace home">
                            <span className="brand-mark" aria-hidden="true">
                                ⌑
                            </span>
                            SeeSpace<span className="brand-dot">.</span>
                        </Link>
                        <nav className="marketplace-nav" aria-label="Primary">
                            <Link href={marketplaceRoutes.index({ purpose: 'rent' })}>Rent</Link>
                            <Link href={marketplaceRoutes.index({ purpose: 'sale' })}>Buy</Link>
                            <Link href={marketplaceRoutes.index()}>Browse</Link>
                        </nav>
                    </div>
                </header>
                <main id="marketplace-content" className="wrap marketplace-main">
                    {children}
                </main>
                <footer className="wrap marketplace-footer">
                    <span>SeeSpace · Room for your next chapter.</span>
                    <span>Houses and land. Rent or buy.</span>
                </footer>
            </div>
        </PreserveSearchDraftContext.Provider>
    );
}
