import { Head } from '@inertiajs/react';
import { AppearanceTabs } from '@/components/AppearanceTabs';
import { Heading } from '@/components/Heading';
import { settingsRoutes } from '@/lib/routes';

export default function Appearance() {
    return (
        <div className="space-y-6">
            <Head title="Appearance settings" />

            <h1 className="sr-only">Appearance settings</h1>

            <Heading
                variant="small"
                title="Appearance settings"
                description="Update the appearance settings for your account"
            />
            <AppearanceTabs />
        </div>
    );
}

Appearance.layout = {
    breadcrumbs: [
        {
            title: 'Appearance settings',
            href: settingsRoutes.appearance(),
        },
    ],
};
