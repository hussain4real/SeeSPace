import { Link, usePage } from '@inertiajs/react';
import { Compass, LayoutGrid, Menu } from 'lucide-react';
import { AppLogo } from '@/components/AppLogo';
import { AppLogoIcon } from '@/components/AppLogoIcon';
import { Breadcrumbs } from '@/components/Breadcrumbs';
import { TeamSwitcher } from '@/components/TeamSwitcher';
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar';
import { Button } from '@/components/ui/button';
import { DropdownMenu, DropdownMenuContent, DropdownMenuTrigger } from '@/components/ui/dropdown-menu';
import { Sheet, SheetContent, SheetHeader, SheetTitle, SheetTrigger } from '@/components/ui/sheet';
import { Tooltip, TooltipContent, TooltipProvider, TooltipTrigger } from '@/components/ui/tooltip';
import { UserMenuContent } from '@/components/UserMenuContent';
import { useCurrentUrl } from '@/hooks/useCurrentUrl';
import { getInitials } from '@/hooks/useInitials';
import { dashboardUrl, home, marketplaceRoutes } from '@/lib/routes';
import { cn, toUrl } from '@/lib/utils';
import type { BreadcrumbItem, NavItem } from '@/types';

const rightNavItems: NavItem[] = [
    {
        title: 'Browse spaces',
        href: marketplaceRoutes.index(),
        icon: Compass,
    },
];

export function AppHeader({ breadcrumbs = [] }: { breadcrumbs?: BreadcrumbItem[] }) {
    const page = usePage();
    const user = page.props.auth?.user ?? null;
    const currentTeam = page.props.currentTeam ?? null;
    const { isCurrentUrl, whenCurrentUrl } = useCurrentUrl();

    const resolvedDashboard = currentTeam ? dashboardUrl(currentTeam.slug) : home();

    const mainNavItems: NavItem[] = [
        {
            title: 'Dashboard',
            href: resolvedDashboard,
            icon: LayoutGrid,
        },
    ];

    const activeStyles = 'bg-accent text-accent-foreground';

    return (
        <div>
            <div className="border-b border-sidebar-border/80">
                <div className="mx-auto flex h-16 items-center px-4 md:max-w-7xl">
                    <div className="lg:hidden">
                        <Sheet>
                            <SheetTrigger asChild>
                                <Button variant="ghost" size="icon" className="mr-2 size-10" aria-label="Open menu">
                                    <Menu className="size-5" aria-hidden="true" />
                                </Button>
                            </SheetTrigger>
                            <SheetContent side="left" className="w-[300px] p-6">
                                <SheetTitle className="sr-only">Navigation menu</SheetTitle>
                                <SheetHeader className="flex justify-start p-0 text-left">
                                    <AppLogoIcon className="size-6" />
                                </SheetHeader>
                                <div className="flex h-full flex-1 flex-col justify-between gap-4 py-6">
                                    <nav className="-mx-3 space-y-1" aria-label="Workspace">
                                        {mainNavItems.map((item) => {
                                            const Icon = item.icon;
                                            return (
                                                <Link
                                                    key={item.title}
                                                    href={item.href}
                                                    className={cn(
                                                        'flex min-h-11 items-center gap-x-3 rounded-lg px-3 py-2 text-sm font-medium hover:bg-accent',
                                                        whenCurrentUrl(item.href, activeStyles),
                                                    )}
                                                >
                                                    {Icon && <Icon className="size-5" aria-hidden="true" />}
                                                    {item.title}
                                                </Link>
                                            );
                                        })}
                                    </nav>
                                    <div className="flex flex-col gap-2">
                                        {rightNavItems.map((item) => {
                                            const Icon = item.icon;
                                            return (
                                                <Link
                                                    key={item.title}
                                                    href={toUrl(item.href)}
                                                    className="flex min-h-11 items-center gap-x-2 text-sm font-medium hover:underline"
                                                >
                                                    {Icon && <Icon className="size-5" aria-hidden="true" />}
                                                    <span>{item.title}</span>
                                                </Link>
                                            );
                                        })}
                                    </div>
                                </div>
                            </SheetContent>
                        </Sheet>
                    </div>

                    <Link href={resolvedDashboard} className="flex items-center gap-x-2">
                        <AppLogo />
                    </Link>

                    <nav aria-label="Primary" className="ml-8 hidden h-full items-center gap-1 lg:flex">
                        {mainNavItems.map((item) => {
                            const Icon = item.icon;
                            return (
                                <div key={item.title} className="relative flex h-full items-center">
                                    <Link
                                        href={item.href}
                                        className={cn(
                                            'inline-flex h-9 items-center gap-2 rounded-md px-3 text-sm font-medium hover:bg-accent hover:text-accent-foreground',
                                            whenCurrentUrl(item.href, activeStyles),
                                        )}
                                    >
                                        {Icon && <Icon className="size-4" aria-hidden="true" />}
                                        {item.title}
                                    </Link>
                                    {isCurrentUrl(item.href) && (
                                        <span className="absolute right-0 bottom-0 left-0 h-0.5 bg-foreground" />
                                    )}
                                </div>
                            );
                        })}
                    </nav>

                    <div className="ml-auto flex items-center gap-2">
                        <div className="hidden items-center gap-1 lg:flex">
                            <TooltipProvider delayDuration={0}>
                                {rightNavItems.map((item) => {
                                    const Icon = item.icon;
                                    return (
                                        <Tooltip key={item.title}>
                                            <TooltipTrigger asChild>
                                                <Button variant="ghost" size="icon" asChild className="size-9">
                                                    <Link href={toUrl(item.href)} aria-label={item.title}>
                                                        {Icon && <Icon className="size-5" aria-hidden="true" />}
                                                    </Link>
                                                </Button>
                                            </TooltipTrigger>
                                            <TooltipContent>
                                                <p>{item.title}</p>
                                            </TooltipContent>
                                        </Tooltip>
                                    );
                                })}
                            </TooltipProvider>
                        </div>

                        {user && (
                            <>
                                <DropdownMenu>
                                    <DropdownMenuTrigger asChild>
                                        <Button
                                            variant="ghost"
                                            size="icon"
                                            aria-label="Account menu"
                                            className="relative size-10 w-auto rounded-full p-1"
                                        >
                                            <Avatar className="size-8 overflow-hidden rounded-full">
                                                {user.avatar && <AvatarImage src={user.avatar} alt={user.name} />}
                                                <AvatarFallback className="rounded-full font-semibold">
                                                    {getInitials(user.name)}
                                                </AvatarFallback>
                                            </Avatar>
                                        </Button>
                                    </DropdownMenuTrigger>
                                    <DropdownMenuContent align="end" className="w-56">
                                        <UserMenuContent user={user} />
                                    </DropdownMenuContent>
                                </DropdownMenu>
                                <TeamSwitcher inHeader />
                            </>
                        )}
                    </div>
                </div>
            </div>

            {breadcrumbs.length > 1 && (
                <div className="flex w-full border-b border-sidebar-border/70">
                    <div className="mx-auto flex h-12 w-full items-center justify-start px-4 md:max-w-7xl">
                        <Breadcrumbs breadcrumbs={breadcrumbs} />
                    </div>
                </div>
            )}
        </div>
    );
}
