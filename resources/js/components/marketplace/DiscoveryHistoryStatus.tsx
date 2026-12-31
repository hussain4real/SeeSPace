import { refreshDiscoveryHistory, useDiscoveryHistoryStatus } from '@/lib/listingHistory';

export function DiscoveryHistoryStatus() {
    const status = useDiscoveryHistoryStatus();

    if (status === 'current') {
        return null;
    }

    return (
        <div role="status">
            {status === 'refreshing' ? (
                <p>Refreshing listings…</p>
            ) : (
                <>
                    <p>Couldn&rsquo;t refresh listings.</p>
                    <button type="button" className="text-button" onClick={refreshDiscoveryHistory}>
                        Try again
                    </button>
                </>
            )}
        </div>
    );
}
