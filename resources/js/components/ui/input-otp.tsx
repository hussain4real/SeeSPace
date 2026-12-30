import type { ComponentProps } from 'react';
import { cn } from '@/lib/utils';

type InputOTPProps = Omit<ComponentProps<'input'>, 'type' | 'inputMode'> & {
    maxLength?: number;
};

/** Single-input one-time passcode field for reliable autofill, paste, and screen-reader access. */
export function InputOTP({ className, maxLength = 6, autoComplete = 'one-time-code', ...props }: InputOTPProps) {
    return (
        <input
            type="text"
            inputMode="numeric"
            autoComplete={autoComplete}
            pattern={`\\d{${maxLength}}`}
            maxLength={maxLength}
            className={cn(
                'flex min-h-12 w-full max-w-[14rem] rounded-md border border-input bg-transparent px-4 py-2 text-center font-mono text-xl font-medium tracking-[0.4em] shadow-xs outline-none placeholder:tracking-normal placeholder:text-muted-foreground focus-visible:border-ring focus-visible:ring-[3px] focus-visible:ring-ring/50 disabled:cursor-not-allowed disabled:opacity-50 aria-invalid:border-destructive dark:bg-input/30',
                className,
            )}
            {...props}
        />
    );
}
