import { Link, usePage } from '@inertiajs/react';
import { Compass, LayoutGrid } from 'lucide-react';
import type { ReactNode } from 'react';
import { AppLogo } from '@/components/AppLogo';
import { NavFooter } from '@/components/NavFooter';
import { NavMain } from '@/components/NavMain';
import { NavUser } from '@/components/NavUser';
import { TeamSwitcher } from '@/components/TeamSwitcher';
import {
    Sidebar,
    SidebarContent,
    SidebarFooter,
    SidebarHeader,
    SidebarMenu,
    SidebarMenuButton,
    SidebarMenuItem,
} from '@/components/ui/sidebar';
import { dashboardUrl, home, marketplaceRoutes } from '@/lib/routes';
import type { NavItem } from '@/types';

const footerNavItems: NavItem[] = [
    {
        title: 'Browse spaces',
        href: marketplaceRoutes.index(),
        icon: Compass,
    },
];

export function AppSidebar({ children }: { children?: ReactNode }) {
    const currentTeam = usePage().props.currentTeam ?? null;
    const resolvedDashboard = currentTeam ? dashboardUrl(currentTeam.slug) : home();

    const mainNavItems: NavItem[] = [
        {
            title: 'Dashboard',
            href: resolvedDashboard,
            icon: LayoutGrid,
        },
    ];

    return (
        <>
            <Sidebar collapsible="icon" variant="inset">
                <SidebarHeader>
                    <SidebarMenu>
                        <SidebarMenuItem>
                            <SidebarMenuButton size="lg" asChild>
                                <Link href={resolvedDashboard}>
                                    <AppLogo />
                                </Link>
                            </SidebarMenuButton>
                        </SidebarMenuItem>
                    </SidebarMenu>
                    <SidebarMenu>
                        <SidebarMenuItem>
                            <TeamSwitcher />
                        </SidebarMenuItem>
                    </SidebarMenu>
                </SidebarHeader>

                <SidebarContent>
                    <NavMain items={mainNavItems} />
                </SidebarContent>

                <SidebarFooter>
                    <NavFooter items={footerNavItems} />
                    <NavUser />
                </SidebarFooter>
            </Sidebar>
            {children}
        </>
    );
}
