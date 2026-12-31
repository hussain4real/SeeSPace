import { usePage } from '@inertiajs/react';
import { useCallback, useMemo, useState } from 'react';
import type { TwoFactorSetup } from '@/types';

export type UseTwoFactorAuthOptions = {
    setup?: TwoFactorSetup | null;
    recoveryCodes?: string[] | null;
};

export type UseTwoFactorAuthReturn = {
    qrCodeSvg: string | null;
    manualSetupKey: string | null;
    recoveryCodesList: string[];
    errors: string[];
    hasSetupData: boolean;
    clearErrors: () => void;
    setErrors: (messages: string[]) => void;
};

export function useTwoFactorAuth(options: UseTwoFactorAuthOptions = {}): UseTwoFactorAuthReturn {
    const page = usePage<{ setup?: TwoFactorSetup | null; recoveryCodes?: string[] | null }>();
    const [errors, setErrors] = useState<string[]>([]);

    const setup = options.setup !== undefined ? options.setup : (page.props.setup ?? null);
    const recoveryCodes =
        options.recoveryCodes !== undefined ? options.recoveryCodes : (page.props.recoveryCodes ?? null);

    const qrCodeSvg = setup?.qrCode ?? null;
    const manualSetupKey = setup?.key ?? null;
    const recoveryCodesList = useMemo(() => recoveryCodes ?? [], [recoveryCodes]);
    const hasSetupData = qrCodeSvg !== null && manualSetupKey !== null;

    const clearErrors = useCallback(() => {
        setErrors([]);
    }, []);

    return {
        qrCodeSvg,
        manualSetupKey,
        recoveryCodesList,
        errors,
        hasSetupData,
        clearErrors,
        setErrors,
    };
}
