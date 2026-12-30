import { useCallback, useEffect, useSyncExternalStore } from 'react';
import type { Appearance, ResolvedAppearance } from '@/types';

export type { Appearance, ResolvedAppearance };

export type UseAppearanceReturn = {
    appearance: Appearance;
    resolvedAppearance: ResolvedAppearance;
    updateAppearance: (value: Appearance) => void;
};

let currentAppearance: Appearance = 'system';
let themeInitialized = false;
const listeners = new Set<() => void>();

function notify(): void {
    listeners.forEach((listener) => listener());
}

function subscribe(listener: () => void): () => void {
    listeners.add(listener);
    return () => {
        listeners.delete(listener);
    };
}

function isAppearance(value: string | null | undefined): value is Appearance {
    return value === 'light' || value === 'dark' || value === 'system';
}

function readCookieAppearance(): Appearance | null {
    if (typeof document === 'undefined') {
        return null;
    }

    const match = document.cookie.match(/(?:^|;\s*)appearance=(light|dark|system)(?:;|$)/);
    return match && isAppearance(match[1]) ? match[1] : null;
}

function getStoredAppearance(): Appearance | null {
    if (typeof window === 'undefined') {
        return null;
    }

    try {
        const stored = window.localStorage.getItem('appearance');
        if (isAppearance(stored)) {
            return stored;
        }
    } catch {
        // Ignore storage errors when site data is blocked.
    }

    return readCookieAppearance();
}

function setCookie(name: string, value: string, days = 365): void {
    if (typeof document === 'undefined') {
        return;
    }

    const maxAge = days * 24 * 60 * 60;
    document.cookie = `${name}=${value};path=/;max-age=${maxAge};SameSite=Lax`;
}

function prefersDark(): boolean {
    if (typeof window === 'undefined') {
        return false;
    }

    return window.matchMedia('(prefers-color-scheme: dark)').matches;
}

export function updateTheme(value: Appearance): void {
    if (typeof window === 'undefined' || typeof document === 'undefined') {
        return;
    }

    const isDark = value === 'dark' || (value === 'system' && prefersDark());
    document.documentElement.classList.toggle('dark', isDark);

    const meta = document.querySelector('meta[name="color-scheme"]');
    if (meta) {
        meta.setAttribute('content', value === 'light' || value === 'dark' ? value : 'light dark');
    }
}

function handleSystemThemeChange(): void {
    const saved = getStoredAppearance() ?? 'system';
    updateTheme(saved);
    notify();
}

function handleStorageChange(event: StorageEvent): void {
    if (event.key !== 'appearance') {
        return;
    }

    currentAppearance = isAppearance(event.newValue) ? event.newValue : 'system';
    updateTheme(currentAppearance);
    notify();
}

export function initializeTheme(): void {
    if (typeof window === 'undefined' || themeInitialized) {
        return;
    }

    themeInitialized = true;
    currentAppearance = getStoredAppearance() ?? 'system';
    updateTheme(currentAppearance);

    const mediaQuery = window.matchMedia('(prefers-color-scheme: dark)');
    mediaQuery.addEventListener('change', handleSystemThemeChange);
    window.addEventListener('storage', handleStorageChange);
}

function getAppearanceSnapshot(): Appearance {
    return currentAppearance;
}

export function useAppearance(): UseAppearanceReturn {
    const appearance = useSyncExternalStore(subscribe, getAppearanceSnapshot, () => 'system' as Appearance);

    useEffect(() => {
        const stored = getStoredAppearance();
        if (stored && stored !== currentAppearance) {
            currentAppearance = stored;
            notify();
        }
        updateTheme(currentAppearance);
    }, []);

    const updateAppearance = useCallback((value: Appearance) => {
        currentAppearance = value;

        try {
            if (value === 'system') {
                window.localStorage.removeItem('appearance');
            } else {
                window.localStorage.setItem('appearance', value);
            }
        } catch {
            // Ignore storage errors when site data is blocked.
        }

        setCookie('appearance', value);
        updateTheme(value);
        notify();
    }, []);

    const resolvedAppearance: ResolvedAppearance =
        appearance === 'system' ? (prefersDark() ? 'dark' : 'light') : appearance;

    return {
        appearance,
        resolvedAppearance,
        updateAppearance,
    };
}
