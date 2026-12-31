import '../css/app.css';
import { createInertiaApp } from '@inertiajs/react';
import { initializeTheme } from '@/hooks/useAppearance';
import AppLayout from '@/layouts/AppLayout';
import AuthLayout from '@/layouts/AuthLayout';
import MarketplaceLayout from '@/layouts/MarketplaceLayout';
import SettingsLayout from '@/layouts/settings/Layout';
import { initializeFlashToast } from '@/lib/flashToast';
import { initializeListingHistory } from '@/lib/listingHistory';

initializeListingHistory();
initializeTheme();
initializeFlashToast();

void createInertiaApp({
    serverHead: true,
    layout: (name) => {
        if (name === 'Welcome' || name === 'Error' || name.startsWith('prototype/')) {
            return null;
        }
        if (name.startsWith('marketplace/')) {
            return MarketplaceLayout;
        }
        if (name.startsWith('auth/')) {
            return AuthLayout;
        }
        if (name.startsWith('settings/') || name.startsWith('teams/')) {
            return [AppLayout, SettingsLayout];
        }
        return AppLayout;
    },
    progress: {
        color: '#126447',
    },
});
