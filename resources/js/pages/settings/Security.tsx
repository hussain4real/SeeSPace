import { Form, Head } from '@inertiajs/react';
import { ShieldCheck } from 'lucide-react';
import { useState } from 'react';
import { Heading } from '@/components/Heading';
import { InputError } from '@/components/InputError';
import { PasswordInput } from '@/components/PasswordInput';
import { TwoFactorRecoveryCodes } from '@/components/TwoFactorRecoveryCodes';
import { TwoFactorSetupModal } from '@/components/TwoFactorSetupModal';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Label } from '@/components/ui/label';
import { Spinner } from '@/components/ui/spinner';
import { useTwoFactorAuth } from '@/hooks/useTwoFactorAuth';
import { settingsRoutes, twoFactorRoutes } from '@/lib/routes';
import type { TwoFactorSetup } from '@/types';

export type SecurityProps = {
    canManageTwoFactor: boolean;
    twoFactorEnabled: boolean;
    requiresConfirmation: boolean;
    setup?: TwoFactorSetup | null;
    recoveryCodes?: string[] | null;
    passwordRules?: string;
};

function formatPasswordHint(passwordRules?: string): string | null {
    if (!passwordRules) {
        return null;
    }

    const minMatch = /minlength:\s*(\d+)/i.exec(passwordRules);
    if (!minMatch) {
        return passwordRules;
    }

    const requirements: string[] = [];
    if (/required:\s*lower/i.test(passwordRules)) requirements.push('lowercase');
    if (/required:\s*upper/i.test(passwordRules)) requirements.push('uppercase');
    if (/required:\s*digit/i.test(passwordRules)) requirements.push('numbers');
    if (/required:\s*special/i.test(passwordRules)) requirements.push('symbols');

    if (requirements.length === 0) {
        return `Use at least ${minMatch[1]} characters.`;
    }

    return `Use at least ${minMatch[1]} characters including ${requirements.join(', ')}.`;
}

export default function Security({
    canManageTwoFactor,
    twoFactorEnabled,
    requiresConfirmation,
    setup,
    recoveryCodes,
    passwordRules,
}: SecurityProps) {
    const [showSetupModal, setShowSetupModal] = useState(false);
    const { hasSetupData } = useTwoFactorAuth({ setup, recoveryCodes });
    const passwordHint = formatPasswordHint(passwordRules);

    return (
        <div className="space-y-12">
            <Head title="Security settings" />

            <h1 className="sr-only">Security settings</h1>

            <div className="space-y-6">
                <Heading
                    variant="small"
                    title="Update password"
                    description="Ensure your account is using a long, random password to stay secure"
                />

                <Form
                    action={settingsRoutes.updatePassword()}
                    method="put"
                    options={{ preserveScroll: true }}
                    resetOnSuccess
                    resetOnError={['password', 'password_confirmation', 'current_password']}
                    className="space-y-6"
                >
                    {({ errors, processing }) => {
                        const passwordDescribedBy =
                            [passwordHint ? 'new-password-rules-hint' : '', errors.password ? 'password-error' : '']
                                .filter(Boolean)
                                .join(' ') || undefined;

                        return (
                            <>
                                <div className="grid gap-2">
                                    <Label htmlFor="current_password">Current password</Label>
                                    <PasswordInput
                                        id="current_password"
                                        name="current_password"
                                        required
                                        autoComplete="current-password"
                                        enterKeyHint="next"
                                        placeholder="Current password"
                                        className="min-h-11 text-base md:text-sm"
                                        aria-invalid={Boolean(errors.current_password)}
                                        aria-describedby={
                                            errors.current_password ? 'current-password-error' : undefined
                                        }
                                    />
                                    <InputError id="current-password-error" message={errors.current_password} />
                                </div>

                                <div className="grid gap-2">
                                    <Label htmlFor="password">New password</Label>
                                    <PasswordInput
                                        id="password"
                                        name="password"
                                        required
                                        autoComplete="new-password"
                                        enterKeyHint="next"
                                        placeholder="New password"
                                        passwordrules={passwordRules}
                                        className="min-h-11 text-base md:text-sm"
                                        aria-invalid={Boolean(errors.password)}
                                        aria-describedby={passwordDescribedBy}
                                    />
                                    {passwordHint && (
                                        <p id="new-password-rules-hint" className="text-xs text-muted-foreground">
                                            {passwordHint}
                                        </p>
                                    )}
                                    <InputError id="password-error" message={errors.password} />
                                </div>

                                <div className="grid gap-2">
                                    <Label htmlFor="password_confirmation">Confirm password</Label>
                                    <PasswordInput
                                        id="password_confirmation"
                                        name="password_confirmation"
                                        required
                                        autoComplete="new-password"
                                        enterKeyHint="done"
                                        placeholder="Confirm password"
                                        passwordrules={passwordRules}
                                        className="min-h-11 text-base md:text-sm"
                                        aria-invalid={Boolean(errors.password_confirmation)}
                                        aria-describedby={
                                            errors.password_confirmation ? 'password-confirmation-error' : undefined
                                        }
                                    />
                                    <InputError
                                        id="password-confirmation-error"
                                        message={errors.password_confirmation}
                                    />
                                </div>

                                <div className="flex items-center gap-4">
                                    <Button
                                        type="submit"
                                        className="min-h-11"
                                        disabled={processing}
                                        data-test="update-password-button"
                                    >
                                        {processing && <Spinner />}
                                        Save
                                    </Button>
                                </div>
                            </>
                        );
                    }}
                </Form>
            </div>

            {canManageTwoFactor && (
                <div className="space-y-6 border-t pt-8">
                    <div className="flex flex-wrap items-center gap-3">
                        <Heading
                            variant="small"
                            title="Two-factor authentication"
                            description="Manage your two-factor authentication settings"
                        />
                        <Badge variant={twoFactorEnabled ? 'default' : 'secondary'}>
                            {twoFactorEnabled ? 'Enabled' : 'Disabled'}
                        </Badge>
                    </div>

                    {!twoFactorEnabled ? (
                        <div className="flex flex-col items-start gap-4">
                            <p className="text-sm text-muted-foreground">
                                When you enable two-factor authentication, you will be prompted for a secure pin during
                                login. This pin can be retrieved from a TOTP-supported application on your phone.
                            </p>

                            {hasSetupData ? (
                                <Button className="min-h-11" onClick={() => setShowSetupModal(true)}>
                                    <ShieldCheck aria-hidden="true" />
                                    Continue setup
                                </Button>
                            ) : (
                                <Form
                                    action={twoFactorRoutes.enable()}
                                    method="post"
                                    options={{ preserveScroll: true }}
                                    onSuccess={() => setShowSetupModal(true)}
                                >
                                    {({ processing }) => (
                                        <Button type="submit" className="min-h-11" disabled={processing}>
                                            {processing && <Spinner />}
                                            Enable 2FA
                                        </Button>
                                    )}
                                </Form>
                            )}
                        </div>
                    ) : (
                        <div className="flex flex-col items-start gap-4">
                            <p className="text-sm text-muted-foreground">
                                You will be prompted for a secure, random pin during login, which you can retrieve from
                                the TOTP-supported application on your phone.
                            </p>

                            <Form action={twoFactorRoutes.disable()} method="delete" options={{ preserveScroll: true }}>
                                {({ processing }) => (
                                    <Button
                                        variant="destructive"
                                        type="submit"
                                        className="min-h-11"
                                        disabled={processing}
                                    >
                                        {processing && <Spinner />}
                                        Disable 2FA
                                    </Button>
                                )}
                            </Form>

                            <TwoFactorRecoveryCodes recoveryCodes={recoveryCodes} />
                        </div>
                    )}

                    <TwoFactorSetupModal
                        open={showSetupModal}
                        onOpenChange={setShowSetupModal}
                        requiresConfirmation={requiresConfirmation}
                        twoFactorEnabled={twoFactorEnabled}
                        setup={setup}
                    />
                </div>
            )}
        </div>
    );
}

Security.layout = {
    breadcrumbs: [
        {
            title: 'Security settings',
            href: settingsRoutes.security(),
        },
    ],
};
