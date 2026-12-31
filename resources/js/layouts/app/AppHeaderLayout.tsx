import type { ReactNode } from 'react';
import { AppContent } from '@/components/AppContent';
import { AppHeader } from '@/components/AppHeader';
import { AppShell } from '@/components/AppShell';
import { Toaster } from '@/components/ui/sonner';
import type { BreadcrumbItem } from '@/types';

export default function AppHeaderLayout({
    breadcrumbs = [],
    children,
}: {
    breadcrumbs?: BreadcrumbItem[];
    children: ReactNode;
}) {
    return (
        <AppShell variant="header">
            <AppHeader breadcrumbs={breadcrumbs} />
            <AppContent variant="header">{children}</AppContent>
            <Toaster />
        </AppShell>
    );
}
