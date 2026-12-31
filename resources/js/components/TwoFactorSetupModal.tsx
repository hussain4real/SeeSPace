import { Form } from '@inertiajs/react';
import { Check, Copy, ScanLine } from 'lucide-react';
import { useState } from 'react';
import { AlertError } from '@/components/AlertError';
import { InputError } from '@/components/InputError';
import { Button } from '@/components/ui/button';
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from '@/components/ui/dialog';
import { InputOTP } from '@/components/ui/input-otp';
import { Label } from '@/components/ui/label';
import { Spinner } from '@/components/ui/spinner';
import { useTwoFactorAuth } from '@/hooks/useTwoFactorAuth';
import { twoFactorRoutes } from '@/lib/routes';
import type { TwoFactorConfigContent, TwoFactorSetup } from '@/types';

export type TwoFactorSetupModalProps = {
    open: boolean;
    onOpenChange: (open: boolean) => void;
    requiresConfirmation: boolean;
    twoFactorEnabled: boolean;
    setup?: TwoFactorSetup | null;
};

export function TwoFactorSetupModal({
    open,
    onOpenChange,
    requiresConfirmation,
    twoFactorEnabled,
    setup,
}: TwoFactorSetupModalProps) {
    const { qrCodeSvg, manualSetupKey, errors } = useTwoFactorAuth({ setup });
    const [showVerificationStep, setShowVerificationStep] = useState(false);
    const [code, setCode] = useState('');
    const [copied, setCopied] = useState(false);

    const modalConfig: TwoFactorConfigContent = twoFactorEnabled
        ? {
              title: 'Two-factor authentication enabled',
              description:
                  'Two-factor authentication is now enabled. Scan the QR code or enter the setup key in your authenticator app.',
              buttonText: 'Close',
          }
        : showVerificationStep
          ? {
                title: 'Verify authentication code',
                description: 'Enter the 6-digit code from your authenticator app.',
                buttonText: 'Confirm',
            }
          : {
                title: 'Enable two-factor authentication',
                description:
                    'Scan the QR code or enter the setup key in your authenticator app, then verify the 6-digit code.',
                buttonText: 'Continue',
            };

    const handleOpenChange = (nextOpen: boolean) => {
        onOpenChange(nextOpen);
        if (!nextOpen) {
            setShowVerificationStep(false);
            setCode('');
            setCopied(false);
        }
    };

    const handleCopyKey = async () => {
        if (!manualSetupKey) {
            return;
        }
        try {
            await navigator.clipboard.writeText(manualSetupKey);
            setCopied(true);
            setTimeout(() => setCopied(false), 2000);
        } catch {
            // Clipboard permission may be unavailable in non-HTTPS contexts.
        }
    };

    const qrDataUrl = qrCodeSvg ? `data:image/svg+xml;utf8,${encodeURIComponent(qrCodeSvg)}` : null;

    return (
        <Dialog open={open} onOpenChange={handleOpenChange}>
            <DialogContent className="sm:max-w-md">
                <DialogHeader className="items-center text-center sm:text-center">
                    <div className="mb-2 flex size-12 items-center justify-center rounded-full border bg-muted">
                        <ScanLine className="size-5" aria-hidden="true" />
                    </div>
                    <DialogTitle>{modalConfig.title}</DialogTitle>
                    <DialogDescription>{modalConfig.description}</DialogDescription>
                </DialogHeader>

                <div className="flex flex-col items-center gap-5 pt-2">
                    {!showVerificationStep ? (
                        <>
                            {errors.length > 0 ? (
                                <AlertError errors={errors} />
                            ) : (
                                <>
                                    <div className="flex size-52 items-center justify-center overflow-hidden rounded-lg border bg-white p-3">
                                        {qrDataUrl ? (
                                            <img
                                                src={qrDataUrl}
                                                alt="QR code for authenticator app setup"
                                                className="size-full object-contain"
                                            />
                                        ) : (
                                            <Spinner className="size-6 text-neutral-500" />
                                        )}
                                    </div>

                                    {manualSetupKey && (
                                        <div className="w-full space-y-1.5">
                                            <p className="text-center text-xs text-muted-foreground">
                                                Or enter this setup key manually
                                            </p>
                                            <div className="flex overflow-hidden rounded-md border">
                                                <input
                                                    type="text"
                                                    readOnly
                                                    aria-label="Manual setup key"
                                                    value={manualSetupKey}
                                                    className="min-w-0 flex-1 bg-transparent px-3 py-2 font-mono text-xs outline-none"
                                                />
                                                <button
                                                    type="button"
                                                    onClick={handleCopyKey}
                                                    aria-label={copied ? 'Setup key copied' : 'Copy setup key'}
                                                    className="flex min-w-10 items-center justify-center border-l px-3 hover:bg-muted focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
                                                >
                                                    {copied ? (
                                                        <Check className="size-4 text-emerald-600" aria-hidden="true" />
                                                    ) : (
                                                        <Copy className="size-4" aria-hidden="true" />
                                                    )}
                                                </button>
                                            </div>
                                        </div>
                                    )}

                                    <Button
                                        className="w-full"
                                        onClick={() => {
                                            if (requiresConfirmation && !twoFactorEnabled) {
                                                setShowVerificationStep(true);
                                            } else {
                                                handleOpenChange(false);
                                            }
                                        }}
                                    >
                                        {modalConfig.buttonText}
                                    </Button>
                                </>
                            )}
                        </>
                    ) : (
                        <Form
                            action={twoFactorRoutes.confirm()}
                            method="post"
                            resetOnError
                            onSuccess={() => handleOpenChange(false)}
                            onError={() => setCode('')}
                            className="w-full space-y-5"
                        >
                            {({ errors: formErrors, processing }) => (
                                <>
                                    <div className="flex flex-col items-center gap-2">
                                        <Label htmlFor="two-factor-otp-code">Authentication code</Label>
                                        <p id="two-factor-otp-hint" className="text-xs text-muted-foreground">
                                            Enter the 6-digit code shown in your app.
                                        </p>
                                        <InputOTP
                                            id="two-factor-otp-code"
                                            name="code"
                                            value={code}
                                            onChange={(event) =>
                                                setCode(event.target.value.replace(/\D/g, '').slice(0, 6))
                                            }
                                            maxLength={6}
                                            disabled={processing}
                                            aria-describedby="two-factor-otp-hint"
                                            autoFocus
                                        />
                                        <InputError message={formErrors.code} />
                                    </div>

                                    <div className="flex gap-3">
                                        <Button
                                            variant="outline"
                                            className="flex-1"
                                            disabled={processing}
                                            onClick={() => setShowVerificationStep(false)}
                                        >
                                            Back
                                        </Button>
                                        <Button
                                            type="submit"
                                            className="flex-1"
                                            disabled={processing || code.length < 6}
                                        >
                                            Confirm
                                        </Button>
                                    </div>
                                </>
                            )}
                        </Form>
                    )}
                </div>
            </DialogContent>
        </Dialog>
    );
}
