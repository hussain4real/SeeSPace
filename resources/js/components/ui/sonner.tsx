import { CircleCheck, Info, Loader2, OctagonX, TriangleAlert } from 'lucide-react';
import type { ComponentProps } from 'react';
import { Toaster as Sonner } from 'sonner';
import { useAppearance } from '@/hooks/useAppearance';

export function Toaster(props: ComponentProps<typeof Sonner>) {
    const { resolvedAppearance } = useAppearance();

    return (
        <Sonner
            theme={resolvedAppearance}
            className="toaster group"
            icons={{
                success: <CircleCheck className="size-4" aria-hidden="true" />,
                info: <Info className="size-4" aria-hidden="true" />,
                warning: <TriangleAlert className="size-4" aria-hidden="true" />,
                error: <OctagonX className="size-4" aria-hidden="true" />,
                loading: <Loader2 className="size-4 animate-spin" aria-hidden="true" />,
            }}
            {...props}
        />
    );
}
