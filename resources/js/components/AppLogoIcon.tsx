import type { SVGProps } from 'react';

export function AppLogoIcon(props: SVGProps<SVGSVGElement>) {
    return (
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.75" aria-hidden="true" {...props}>
            <rect x="3" y="3" width="18" height="18" rx="3" />
            <rect x="8" y="8" width="8" height="8" rx="1" />
        </svg>
    );
}
