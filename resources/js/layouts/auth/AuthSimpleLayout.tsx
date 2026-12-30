import { Link } from '@inertiajs/react';
import type { ReactNode } from 'react';
import { AppLogoIcon } from '@/components/AppLogoIcon';
import { home } from '@/lib/routes';

export default function AuthSimpleLayout({
    title,
    description,
    children,
}: {
    title?: string;
    description?: string;
    children: ReactNode;
}) {
    return (
        <div className="flex min-h-svh flex-col items-center justify-center gap-6 bg-background p-6 md:p-10">
            <div className="w-full max-w-sm">
                <div className="flex flex-col gap-8">
                    <div className="flex flex-col items-center gap-4">
                        <Link
                            href={home()}
                            className="flex flex-col items-center gap-2 font-medium"
                            aria-label="SeeSpace home"
                        >
                            <div className="mb-1 flex size-10 items-center justify-center rounded-md text-[#126447] dark:text-emerald-400">
                                <AppLogoIcon className="size-9" />
                            </div>
                        </Link>
                        {(title || description) && (
                            <div className="space-y-2 text-center">
                                {title && <h1 className="text-xl font-medium tracking-tight">{title}</h1>}
                                {description && (
                                    <p className="text-center text-sm text-muted-foreground">{description}</p>
                                )}
                            </div>
                        )}
                    </div>
                    {children}
                </div>
            </div>
        </div>
    );
}
