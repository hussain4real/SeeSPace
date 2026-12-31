import { Form, Head } from '@inertiajs/react';
import { InputError } from '@/components/InputError';
import { PasswordInput } from '@/components/PasswordInput';
import { TeamInvitationAlert } from '@/components/TeamInvitationAlert';
import { TextLink } from '@/components/TextLink';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Spinner } from '@/components/ui/spinner';
import { authRoutes } from '@/lib/routes';
import type { TeamInvitationContext } from '@/types';

export type RegisterProps = {
    teamInvitation?: TeamInvitationContext | null;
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

export default function Register({ teamInvitation, passwordRules }: RegisterProps) {
    const passwordHint = formatPasswordHint(passwordRules);

    return (
        <>
            <Head title="Register" />

            {teamInvitation && <TeamInvitationAlert invitation={teamInvitation} action="Register" />}

            <Form
                action={authRoutes.registerStore()}
                method="post"
                resetOnSuccess={['password', 'password_confirmation']}
                className="flex flex-col gap-6"
            >
                {({ errors, processing }) => {
                    const passwordDescribedBy =
                        [passwordHint ? 'password-rules-hint' : '', errors.password ? 'password-error' : '']
                            .filter(Boolean)
                            .join(' ') || undefined;

                    return (
                        <>
                            <div className="grid gap-5">
                                <div className="grid gap-2">
                                    <Label htmlFor="name">Name</Label>
                                    <Input
                                        id="name"
                                        type="text"
                                        name="name"
                                        required
                                        autoFocus
                                        autoComplete="name"
                                        enterKeyHint="next"
                                        placeholder="Full name"
                                        className="min-h-11 text-base md:text-sm"
                                        aria-invalid={Boolean(errors.name)}
                                        aria-describedby={errors.name ? 'name-error' : undefined}
                                    />
                                    <InputError id="name-error" message={errors.name} />
                                </div>

                                <div className="grid gap-2">
                                    <Label htmlFor="email">Email address</Label>
                                    <Input
                                        id="email"
                                        type="email"
                                        name="email"
                                        required
                                        autoComplete="username"
                                        spellCheck={false}
                                        autoCorrect="off"
                                        autoCapitalize="none"
                                        enterKeyHint="next"
                                        placeholder="email@example.com"
                                        className="min-h-11 text-base md:text-sm"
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
                                    <InputError
                                        id="password-confirmation-error"
                                        message={errors.password_confirmation}
                                    />
                                </div>

                                <Button
                                    type="submit"
                                    className="mt-2 min-h-11 w-full"
                                    disabled={processing}
                                    data-test="register-user-button"
                                >
                                    {processing && <Spinner />}
                                    Create account
                                </Button>
                            </div>

                            <div className="text-center text-sm text-muted-foreground">
                                Already have an account?{' '}
                                <TextLink
                                    href={authRoutes.login(
                                        teamInvitation ? { invitation: teamInvitation.code } : undefined,
                                    )}
                                    data-test="team-invitation-login-link"
                                >
                                    Log in
                                </TextLink>
                            </div>
                        </>
                    );
                }}
            </Form>
        </>
    );
}

Register.layout = {
    title: 'Create an account',
    description: 'Enter your details below to create your account',
};
