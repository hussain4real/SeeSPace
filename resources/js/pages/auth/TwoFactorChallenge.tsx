import { Form, Head, setLayoutProps } from '@inertiajs/react';
import { useState } from 'react';
import { InputError } from '@/components/InputError';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { InputOTP } from '@/components/ui/input-otp';
import { Label } from '@/components/ui/label';
import { Spinner } from '@/components/ui/spinner';
import { twoFactorRoutes } from '@/lib/routes';
import type { TwoFactorConfigContent } from '@/types';

const totpContent: TwoFactorConfigContent = {
    title: 'Authentication code',
    description: 'Enter the authentication code provided by your authenticator application.',
    buttonText: 'login using a recovery code',
};

const recoveryContent: TwoFactorConfigContent = {
    title: 'Recovery code',
    description: 'Please confirm access to your account by entering one of your emergency recovery codes.',
    buttonText: 'login using an authentication code',
};

export default function TwoFactorChallenge() {
    const [showRecoveryInput, setShowRecoveryInput] = useState(false);
    const [code, setCode] = useState('');

    const content = showRecoveryInput ? recoveryContent : totpContent;

    const toggleRecoveryMode = (clearErrors: () => void) => {
        const nextShowRecovery = !showRecoveryInput;
        setShowRecoveryInput(nextShowRecovery);
        setCode('');
        clearErrors();

        const nextContent = nextShowRecovery ? recoveryContent : totpContent;
        setLayoutProps({
            title: nextContent.title,
            description: nextContent.description,
        });
    };

    return (
        <>
            <Head title="Two-factor authentication" />

            <div className="space-y-6">
                {!showRecoveryInput ? (
                    <Form
                        action={twoFactorRoutes.challengeStore()}
                        method="post"
                        resetOnError
                        onError={() => setCode('')}
                        className="space-y-4"
                    >
                        {({ errors, processing, clearErrors }) => {
                            const describedBy = errors.code ? 'otp-hint otp-error' : 'otp-hint';
                            return (
                                <>
                                    <div className="flex flex-col items-center gap-3 text-center">
                                        <Label htmlFor="otp" className="sr-only">
                                            Authentication code
                                        </Label>
                                        <p id="otp-hint" className="text-sm text-muted-foreground">
                                            Enter the 6-digit code shown in your app.
                                        </p>
                                        <InputOTP
                                            id="otp"
                                            name="code"
                                            value={code}
                                            onChange={(event) =>
                                                setCode(event.target.value.replace(/\D/g, '').slice(0, 6))
                                            }
                                            maxLength={6}
                                            disabled={processing}
                                            required
                                            autoFocus
                                            enterKeyHint="done"
                                            aria-invalid={Boolean(errors.code)}
                                            aria-describedby={describedBy}
                                        />
                                        <InputError id="otp-error" message={errors.code} />
                                    </div>

                                    <Button type="submit" className="min-h-11 w-full" disabled={processing}>
                                        {processing && <Spinner />}
                                        Continue
                                    </Button>

                                    <div className="text-center text-sm text-muted-foreground">
                                        <span>or you can </span>
                                        <button
                                            type="button"
                                            onClick={() => toggleRecoveryMode(clearErrors)}
                                            className="inline-flex min-h-11 items-center rounded-sm text-foreground underline decoration-neutral-300 underline-offset-4 transition-colors hover:decoration-current focus-visible:ring-[3px] focus-visible:ring-ring focus-visible:outline-none dark:decoration-neutral-500"
                                        >
                                            {content.buttonText}
                                        </button>
                                    </div>
                                </>
                            );
                        }}
                    </Form>
                ) : (
                    <Form action={twoFactorRoutes.challengeStore()} method="post" resetOnError className="space-y-4">
                        {({ errors, processing, clearErrors }) => (
                            <>
                                <div className="grid gap-2">
                                    <Label htmlFor="recovery_code">Recovery code</Label>
                                    <Input
                                        id="recovery_code"
                                        name="recovery_code"
                                        type="text"
                                        autoComplete="one-time-code"
                                        spellCheck={false}
                                        autoCorrect="off"
                                        autoCapitalize="none"
                                        enterKeyHint="done"
                                        placeholder="Enter recovery code"
                                        className="min-h-11 text-base md:text-sm"
                                        required
                                        autoFocus
                                        aria-invalid={Boolean(errors.recovery_code)}
                                        aria-describedby={errors.recovery_code ? 'recovery-code-error' : undefined}
                                    />
                                    <InputError id="recovery-code-error" message={errors.recovery_code} />
                                </div>

                                <Button type="submit" className="min-h-11 w-full" disabled={processing}>
                                    {processing && <Spinner />}
                                    Continue
                                </Button>

                                <div className="text-center text-sm text-muted-foreground">
                                    <span>or you can </span>
                                    <button
                                        type="button"
                                        onClick={() => toggleRecoveryMode(clearErrors)}
                                        className="inline-flex min-h-11 items-center rounded-sm text-foreground underline decoration-neutral-300 underline-offset-4 transition-colors hover:decoration-current focus-visible:ring-[3px] focus-visible:ring-ring focus-visible:outline-none dark:decoration-neutral-500"
                                    >
                                        {content.buttonText}
                                    </button>
                                </div>
                            </>
                        )}
                    </Form>
                )}
            </div>
        </>
    );
}

TwoFactorChallenge.layout = {
    title: totpContent.title,
    description: totpContent.description,
};
