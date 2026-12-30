import { useState } from 'react';
import type { ReactNode } from 'react';
import type { PublicListingMedia } from '@/types/marketplace';

export function ListingCover({
    image,
    decorative = false,
    children,
}: {
    image?: PublicListingMedia;
    decorative?: boolean;
    children?: ReactNode;
}) {
    const [failedUrl, setFailedUrl] = useState<string | null>(null);

    if (!image || failedUrl === image.url) {
        return <>{children}</>;
    }

    return (
        <img
            src={image.url}
            alt={decorative ? '' : image.alt}
            loading={decorative ? 'lazy' : 'eager'}
            className="listing-cover"
            onError={() => setFailedUrl(image.url)}
        />
    );
}
