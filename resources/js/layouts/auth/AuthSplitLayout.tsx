import { Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';
import { AppLogoIcon } from '@/components/AppLogoIcon';
import { home } from '@/lib/routes';

export default function AuthSplitLayout({
    title,
    description,
    children,
}: {
    title?: string;
    description?: string;
    children: ReactNode;
}) {
    const appName = usePage().props.name ?? 'SeeSpace';

    return (
        <div className="relative grid h-dvh flex-col items-center justify-center px-6 sm:px-0 lg:max-w-none lg:grid-cols-2 lg:px-0">
            <div className="relative hidden h-full flex-col bg-[#123e31] p-10 text-white lg:flex dark:border-r">
                <Link href={home()} className="relative z-20 flex items-center gap-2 text-lg font-medium">
                    <AppLogoIcon className="size-8" />
                    <span>{appName}</span>
                </Link>
                <div className="mt-auto max-w-md space-y-2">
                    <p className="text-2xl font-medium tracking-tight">Room for your next chapter.</p>
                    <p className="text-sm text-emerald-100/80">
                        Houses to call home. Land to build on. Manage your authorized listings and workspace calmly.
                    </p>
                </div>
            </div>
            <div className="lg:p-8">
                <div className="mx-auto flex w-full flex-col justify-center gap-6 sm:w-[360px]">
                    {(title || description) && (
                        <div className="flex flex-col gap-2 text-center">
                            {title && <h1 className="text-xl font-medium tracking-tight">{title}</h1>}
                            {description && <p className="text-sm text-muted-foreground">{description}</p>}
                        </div>
                    )}
                    {children}
                </div>
            </div>
        </div>
    );
}
