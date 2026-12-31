import { Link } from '@inertiajs/react';
import { home, marketplaceRoutes } from '@/lib/routes';

type ErrorProps = {
    error?: {
        status?: number;
        message?: string;
    };
};

const copyByStatus: Record<number, { title: string; detail: string }> = {
    403: {
        title: 'Access unavailable',
        detail: 'You do not have permission to view this page.',
    },
    404: {
        title: 'Page not found',
        detail: 'The page you are looking for is unavailable or has moved.',
    },
    419: {
        title: 'Session expired',
        detail: 'Your session expired before the request finished. Reload and try again.',
    },
    429: {
        title: 'Too many requests',
        detail: 'Please wait a moment before trying again.',
    },
    500: {
        title: 'Something went wrong',
        detail: 'We could not load this page right now. Please try again shortly.',
    },
    503: {
        title: 'Service unavailable',
        detail: 'SeeSpace is temporarily unavailable. Please check back soon.',
    },
};

export default function ErrorPage({ error }: ErrorProps) {
    const status = error?.status ?? 500;
    const copy = copyByStatus[status] ?? copyByStatus[500];
    const summary = status === 403 && error?.message ? error.message : copy.detail;

    return (
        <div className="flex min-h-screen items-center justify-center bg-[#fbfdf8] px-6 py-16 text-[#123e31] dark:bg-background dark:text-foreground">
            <main className="w-full max-w-lg rounded-xl border border-[#d1dfd1] bg-white p-8 dark:border-border dark:bg-card">
                <p className="text-xs font-semibold tracking-[0.14em] text-[#526c5c] uppercase dark:text-muted-foreground">
                    Error {status}
                </p>
                <h1 className="mt-3 text-3xl font-medium tracking-tight">{copy.title}</h1>
                <p className="mt-3 text-sm leading-relaxed text-[#526c5c] dark:text-muted-foreground">{summary}</p>
                <div className="mt-8 flex flex-wrap gap-3">
                    <Link
                        href={home()}
                        className="inline-flex min-h-11 items-center justify-center rounded-md bg-[#126447] px-5 py-2.5 text-sm font-medium text-white transition-colors hover:bg-[#103c2e] focus-visible:outline-3 focus-visible:outline-offset-2 focus-visible:outline-[#bd6b27]"
                    >
                        Go home
                    </Link>
                    <Link
                        href={marketplaceRoutes.index()}
                        className="inline-flex min-h-11 items-center justify-center rounded-md border border-[#82998b] px-5 py-2.5 text-sm font-medium transition-colors hover:bg-[#edf2ec] focus-visible:outline-3 focus-visible:outline-offset-2 focus-visible:outline-[#bd6b27] dark:border-border dark:hover:bg-accent"
                    >
                        Browse spaces
                    </Link>
                </div>
            </main>
        </div>
    );
}
