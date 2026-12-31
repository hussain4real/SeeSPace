import type { Auth } from './auth';
import type { Team } from './teams';

export type Appearance = 'light' | 'dark' | 'system';
export type ResolvedAppearance = 'light' | 'dark';

export type AppVariant = 'header' | 'sidebar';

export type FlashToast = {
    type: 'success' | 'info' | 'warning' | 'error';
    message: string;
};

export type SharedProps = {
    name?: string;
    auth?: Auth | null;
    sidebarOpen?: boolean;
    currentTeam?: Team | null;
    teams?: Team[];
    status?: string | null;
    [key: string]: unknown;
};
