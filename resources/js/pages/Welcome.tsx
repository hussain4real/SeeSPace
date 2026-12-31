import { Head, Link } from '@inertiajs/react';
import { ArrowUpRight } from 'lucide-react';
import { authRoutes, home, marketplaceRoutes } from '@/lib/routes';

export interface WelcomeProps {
    laravelVersion?: string;
}

export default function Welcome({ laravelVersion }: WelcomeProps) {
    return (
        <div className="flex min-h-screen flex-col items-center justify-center bg-[#fbfdf8] px-6 py-16 text-[#123e31] dark:bg-background dark:text-foreground">
            <Head title="SeeSpace — Room for your next chapter" />
            <main className="w-full max-w-2xl rounded-2xl border border-[#d1dfd1] bg-white p-8 shadow-sm sm:p-12 dark:border-border dark:bg-card">
                <div className="flex items-center gap-2 text-lg font-medium tracking-tight">
                    <span className="text-2xl leading-none text-[#126447]" aria-hidden="true">
                        ⌑
                    </span>
                    <span>
                        SeeSpace<span className="text-[#126447]">.</span>
                    </span>
                </div>

                <h1 className="mt-8 font-serif text-4xl leading-tight font-normal tracking-tight sm:text-5xl">
                    Find a space. Make it yours.
                </h1>
                <p className="mt-4 max-w-prose text-base leading-relaxed text-[#526c5c] dark:text-muted-foreground">
                    Browse published houses and land for rent or sale across Nigeria with clear asking prices and
                    city/area privacy—no account required to explore.
                </p>

                <div className="mt-8 flex flex-wrap gap-3">
                    <Link
                        href={home()}
                        className="inline-flex min-h-11 items-center gap-2 rounded-md bg-[#126447] px-5 py-2.5 text-sm font-medium text-white transition-colors hover:bg-[#103c2e] focus-visible:outline-3 focus-visible:outline-offset-2 focus-visible:outline-[#bd6b27]"
                    >
                        <span>Explore SeeSpace</span>
                        <ArrowUpRight className="size-4" aria-hidden="true" />
                    </Link>
                    <Link
                        href={marketplaceRoutes.index()}
                        className="inline-flex min-h-11 items-center justify-center rounded-md border border-[#82998b] px-5 py-2.5 text-sm font-medium transition-colors hover:bg-[#edf2ec] focus-visible:outline-3 focus-visible:outline-offset-2 focus-visible:outline-[#bd6b27] dark:border-border dark:hover:bg-accent"
                    >
                        Browse listings
                    </Link>
                    <Link
                        href={authRoutes.login()}
                        className="inline-flex min-h-11 items-center justify-center rounded-md px-4 py-2.5 text-sm font-medium text-[#126447] underline underline-offset-4 transition-colors hover:text-[#103c2e] focus-visible:outline-3 focus-visible:outline-offset-2 focus-visible:outline-[#bd6b27] dark:text-primary"
                    >
                        Sign in
                    </Link>
                </div>

                {laravelVersion && (
                    <p className="mt-8 border-t border-[#d1dfd1] pt-4 text-xs text-[#526c5c] dark:border-border dark:text-muted-foreground">
                        Powered by Laravel Go v{laravelVersion}
                    </p>
                )}
            </main>
        </div>
    );
}
