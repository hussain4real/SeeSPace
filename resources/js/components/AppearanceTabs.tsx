import { Monitor, Moon, Sun } from 'lucide-react';
import { useAppearance } from '@/hooks/useAppearance';
import { cn } from '@/lib/utils';

const tabs = [
    { value: 'light', Icon: Sun, label: 'Light' },
    { value: 'dark', Icon: Moon, label: 'Dark' },
    { value: 'system', Icon: Monitor, label: 'System' },
] as const;

export function AppearanceTabs() {
    const { appearance, updateAppearance } = useAppearance();

    return (
        <div
            role="group"
            aria-label="Theme preference"
            className="inline-flex gap-1 rounded-lg bg-neutral-100 p-1 dark:bg-neutral-800"
        >
            {tabs.map(({ value, Icon, label }) => {
                const selected = appearance === value;
                return (
                    <button
                        key={value}
                        type="button"
                        aria-pressed={selected}
                        onClick={() => updateAppearance(value)}
                        className={cn(
                            'flex min-h-10 items-center gap-1.5 rounded-md px-3.5 py-1.5 text-sm transition-colors focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none',
                            selected
                                ? 'bg-white text-neutral-950 shadow-xs dark:bg-neutral-700 dark:text-neutral-100'
                                : 'text-neutral-600 hover:bg-neutral-200/60 hover:text-neutral-950 dark:text-neutral-400 dark:hover:bg-neutral-700/60 dark:hover:text-neutral-100',
                        )}
                    >
                        <Icon className="size-4" aria-hidden="true" />
                        <span>{label}</span>
                    </button>
                );
            })}
        </div>
    );
}
