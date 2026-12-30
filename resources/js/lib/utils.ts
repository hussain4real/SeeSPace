import type { InertiaLinkProps } from '@inertiajs/react';
import { clsx } from 'clsx';
import type { ClassValue } from 'clsx';
import { twMerge } from 'tailwind-merge';
import type { PublicListingPrice } from '@/types/marketplace';

export function cn(...inputs: ClassValue[]): string {
    return twMerge(clsx(inputs));
}

export function toUrl(href: NonNullable<InertiaLinkProps['href']>): string {
    return typeof href === 'string' ? href : href.url;
}

export function formatNgnPrice(price: Pick<PublicListingPrice, 'amount' | 'currency'>): string {
    const [whole = '0', fraction] = price.amount.split('.');
    const grouped = whole.replace(/\B(?=(\d{3})+(?!\d))/g, ',');
    const trimmedFraction = fraction ? fraction.replace(/0+$/, '') : '';
    const formattedAmount = trimmedFraction ? `${grouped}.${trimmedFraction}` : grouped;

    return price.currency === 'NGN' ? `₦${formattedAmount}` : `${price.currency} ${formattedAmount}`;
}

export function formatPriceBasis(price: Pick<PublicListingPrice, 'rental_period'>): string {
    return price.rental_period ? `per ${price.rental_period}` : 'total';
}

export function formatListingSize(size: string | null, unit: string | null): string | null {
    if (!size) {
        return null;
    }

    return unit ? `${size} ${unit}` : size;
}
