import type { SharedProps } from './ui';

export * from './auth';
export * from './marketplace';
export * from './navigation';
export * from './teams';
export * from './ui';

declare module '@inertiajs/core' {
    export interface InertiaConfig {
        sharedPageProps: SharedProps;
    }
}
