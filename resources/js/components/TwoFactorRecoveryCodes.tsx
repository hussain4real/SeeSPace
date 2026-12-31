import { Form } from '@inertiajs/react';
import { Eye, EyeOff, LockKeyhole, RefreshCw } from 'lucide-react';
import { useState } from 'react';
import { AlertError } from '@/components/AlertError';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { useTwoFactorAuth } from '@/hooks/useTwoFactorAuth';
import { twoFactorRoutes } from '@/lib/routes';

export function TwoFactorRecoveryCodes({ recoveryCodes }: { recoveryCodes?: string[] | null }) {
    const { recoveryCodesList, errors } = useTwoFactorAuth({ recoveryCodes });
    const [visible, setVisible] = useState(false);

    return (
        <Card className="w-full">
            <CardHeader>
                <CardTitle className="flex items-center gap-2">
                    <LockKeyhole className="size-4" aria-hidden="true" />
                    2FA recovery codes
                </CardTitle>
                <CardDescription>
                    Recovery codes let you regain access if you lose your 2FA device. Store them in a secure password
                    manager.
                </CardDescription>
            </CardHeader>
            <CardContent className="space-y-4">
                <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
                    <Button onClick={() => setVisible((prev) => !prev)} className="w-fit" aria-expanded={visible}>
                        {visible ? <EyeOff aria-hidden="true" /> : <Eye aria-hidden="true" />}
                        {visible ? 'Hide' : 'View'} recovery codes
                    </Button>

                    {visible && (
                        <Form action={twoFactorRoutes.recoveryCodes()} method="post" options={{ preserveScroll: true }}>
                            {({ processing }) => (
                                <Button variant="secondary" type="submit" disabled={processing}>
                                    <RefreshCw aria-hidden="true" />
                                    Regenerate codes
                                </Button>
                            )}
                        </Form>
                    )}
                </div>

                {visible && (
                    <div className="space-y-3">
                        {errors.length > 0 ? (
                            <AlertError errors={errors} />
                        ) : recoveryCodesList.length > 0 ? (
                            <div className="grid gap-1 rounded-lg bg-muted p-4 font-mono text-sm">
                                {recoveryCodesList.map((code) => (
                                    <div key={code}>{code}</div>
                                ))}
                            </div>
                        ) : (
                            <p className="text-sm text-muted-foreground">
                                No recovery codes are available right now. Click Regenerate codes to generate a fresh
                                set.
                            </p>
                        )}
                        <p className="text-xs text-muted-foreground">
                            Each recovery code can be used once and is removed after use.
                        </p>
                    </div>
                )}
            </CardContent>
        </Card>
    );
}
