import { Form, Head } from '@inertiajs/react';
import { InputError } from '@/components/InputError';
import { TextLink } from '@/components/TextLink';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Spinner } from '@/components/ui/spinner';
import { authRoutes, passwordRoutes } from '@/lib/routes';

export type ForgotPasswordProps = {
    status?: string;
};

export default function ForgotPassword({ status }: ForgotPasswordProps) {
    return (
        <>
            <Head title="Forgot password" />

            {status && (
                <div
                    role="status"
                    aria-live="polite"
                    className="text-center text-sm font-medium text-emerald-700 dark:text-emerald-400"
                >
                    {status}
                </div>
            )}

            <div className="space-y-6">
                <Form action={passwordRoutes.email()} method="post" className="space-y-6">
                    {({ errors, processing }) => (
                        <>
                            <div className="grid gap-2">
                                <Label htmlFor="email">Email address</Label>
                                <Input
                                    id="email"
                                    type="email"
                                    name="email"
                                    required
                                    autoFocus
                                    autoComplete="username"
                                    spellCheck={false}
                                    autoCorrect="off"
                                    autoCapitalize="none"
                                    enterKeyHint="done"
                                    placeholder="email@example.com"
                                    className="min-h-11 text-base md:text-sm"
                                    aria-invalid={Boolean(errors.email)}
                                    aria-describedby={errors.email ? 'email-error' : undefined}
                                />
                                <InputError id="email-error" message={errors.email} />
                            </div>

                            <Button
                                type="submit"
                                className="min-h-11 w-full"
                                disabled={processing}
                                data-test="email-password-reset-link-button"
                            >
                                {processing && <Spinner />}
                                Email password reset link
                            </Button>
                        </>
                    )}
                </Form>

                <div className="text-center text-sm text-muted-foreground">
                    <span>Or, return to </span>
                    <TextLink href={authRoutes.login()}>log in</TextLink>
                </div>
            </div>
        </>
    );
}

ForgotPassword.layout = {
    title: 'Forgot password',
    description: 'Enter your email to receive a password reset link',
};
