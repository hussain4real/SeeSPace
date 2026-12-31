import { Link } from '@inertiajs/react';
import type { ReactNode } from 'react';
import { Heading } from '@/components/Heading';
import { Button } from '@/components/ui/button';
import { Separator } from '@/components/ui/separator';
import { useCurrentUrl } from '@/hooks/useCurrentUrl';
import { settingsRoutes, teamRoutes } from '@/lib/routes';
import { cn, toUrl } from '@/lib/utils';
import type { NavItem } from '@/types';

const sidebarNavItems: NavItem[] = [
    {
        title: 'Profile',
        href: settingsRoutes.profile(),
    },
    {
        title: 'Security',
        href: settingsRoutes.security(),
    },
    {
        title: 'Teams',
        href: teamRoutes.index(),
    },
    {
        title: 'Appearance',
        href: settingsRoutes.appearance(),
    },
];

export default function SettingsLayout({ children }: { children: ReactNode }) {
    const { isCurrentOrParentUrl } = useCurrentUrl();

    return (
        <div className="px-4 py-6">
            <Heading title="Settings" description="Manage your profile and account settings" />

            <div className="flex flex-col lg:flex-row lg:space-x-12">
                <aside className="w-full max-w-xl lg:w-48">
                    <nav className="flex flex-col space-y-1" aria-label="Settings">
                        {sidebarNavItems.map((item) => {
                            const href = toUrl(item.href);
                            return (
                                <Button
                                    key={href}
                                    variant="ghost"
                                    className={cn(
                                        'min-h-10 w-full justify-start',
                                        isCurrentOrParentUrl(item.href) && 'bg-muted font-medium',
                                    )}
                                    asChild
                                >
                                    <Link href={href}>{item.title}</Link>
                                </Button>
                            );
                        })}
                    </nav>
                </aside>

                <Separator className="my-6 lg:hidden" />

                <div className="flex-1 md:max-w-2xl">
                    <section className="max-w-xl space-y-12">{children}</section>
                </div>
            </div>
        </div>
    );
}
