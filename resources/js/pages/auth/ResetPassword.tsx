import { Form, Head } from '@inertiajs/react';
import { InputError } from '@/components/InputError';
import { PasswordInput } from '@/components/PasswordInput';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Spinner } from '@/components/ui/spinner';
import { passwordRoutes } from '@/lib/routes';

export type ResetPasswordProps = {
    token: string;
    email: string;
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

export default function ResetPassword({ token, email, passwordRules }: ResetPasswordProps) {
    const passwordHint = formatPasswordHint(passwordRules);

    return (
        <>
            <Head title="Reset password" />

            <Form
                action={passwordRoutes.update()}
                method="post"
                transform={(data) => ({ ...data, token, email })}
                resetOnSuccess={['password', 'password_confirmation']}
                className="grid gap-5"
            >
                {({ errors, processing }) => {
                    const passwordDescribedBy =
                        [passwordHint ? 'password-rules-hint' : '', errors.password ? 'password-error' : '']
                            .filter(Boolean)
                            .join(' ') || undefined;

                    return (
                        <>
                            <div className="grid gap-2">
                                <Label htmlFor="email">Email</Label>
                                <Input
                                    id="email"
                                    type="email"
                                    name="email"
                                    value={email}
                                    readOnly
                                    autoComplete="username"
                                    spellCheck={false}
                                    autoCorrect="off"
                                    autoCapitalize="none"
                                    className="min-h-11 bg-muted/50 text-base md:text-sm"
                                    aria-invalid={Boolean(errors.email)}
                                    aria-describedby={errors.email ? 'email-error' : undefined}
                                />
                                <InputError id="email-error" message={errors.email} />
                            </div>

                            <div className="grid gap-2">
                                <Label htmlFor="password">Password</Label>
                                <PasswordInput
                                    id="password"
                                    name="password"
                                    required
                                    autoFocus
                                    autoComplete="new-password"
                                    enterKeyHint="next"
                                    placeholder="Password"
                                    passwordrules={passwordRules}
                                    className="min-h-11 text-base md:text-sm"
                                    aria-invalid={Boolean(errors.password)}
                                    aria-describedby={passwordDescribedBy}
                                />
                                {passwordHint && (
                                    <p id="password-rules-hint" className="text-xs text-muted-foreground">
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
                                <InputError id="password-confirmation-error" message={errors.password_confirmation} />
                            </div>

                            <Button
                                type="submit"
                                className="mt-2 min-h-11 w-full"
                                disabled={processing}
                                data-test="reset-password-button"
                            >
                                {processing && <Spinner />}
                                Reset password
                            </Button>
                        </>
                    );
                }}
            </Form>
        </>
    );
}

ResetPassword.layout = {
    title: 'Reset password',
    description: 'Please enter your new password below',
};
