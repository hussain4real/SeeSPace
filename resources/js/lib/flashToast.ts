import { router } from '@inertiajs/react';
import { toast } from 'sonner';
import type { FlashToast } from '@/types/ui';

function isFlashToast(value: unknown): value is FlashToast {
    if (typeof value !== 'object' || value === null) {
        return false;
    }

    const candidate = value as Record<string, unknown>;
    return (
        typeof candidate.message === 'string' &&
        (candidate.type === 'success' ||
            candidate.type === 'info' ||
            candidate.type === 'warning' ||
            candidate.type === 'error')
    );
}

let initialized = false;

export function initializeFlashToast(): void {
    if (typeof window === 'undefined' || initialized) {
        return;
    }

    initialized = true;

    router.on('flash', (event) => {
        const raw = (event.detail?.flash as Record<string, unknown> | undefined)?.toast;

        if (isFlashToast(raw)) {
            toast[raw.type](raw.message);
            return;
        }

        if (typeof raw === 'string' && raw.length > 0) {
            toast(raw);
        }
    });
}
