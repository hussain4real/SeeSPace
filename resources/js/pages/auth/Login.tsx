import { Form, Head } from '@inertiajs/react';
import { InputError } from '@/components/InputError';
import { PasswordInput } from '@/components/PasswordInput';
import { TeamInvitationAlert } from '@/components/TeamInvitationAlert';
import { TextLink } from '@/components/TextLink';
import { Button } from '@/components/ui/button';
import { Checkbox } from '@/components/ui/checkbox';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Spinner } from '@/components/ui/spinner';
import { authRoutes, passwordRoutes } from '@/lib/routes';
import type { TeamInvitationContext } from '@/types';

export type LoginProps = {
    canResetPassword: boolean;
    status?: string;
    teamInvitation?: TeamInvitationContext | null;
};

export default function Login({ canResetPassword, status, teamInvitation }: LoginProps) {
    return (
        <>
            <Head title="Log in" />

            {status && (
                <div
                    role="status"
                    aria-live="polite"
                    className="text-center text-sm font-medium text-emerald-700 dark:text-emerald-400"
                >
                    {status}
                </div>
            )}

            {teamInvitation && <TeamInvitationAlert invitation={teamInvitation} action="Log in" />}

            <Form
                action={authRoutes.loginStore()}
                method="post"
                resetOnSuccess={['password']}
                className="flex flex-col gap-6"
            >
                {({ errors, processing }) => (
                    <>
                        <div className="grid gap-5">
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
                                    enterKeyHint="next"
                                    placeholder="email@example.com"
                                    className="min-h-11 text-base md:text-sm"
                                    aria-invalid={Boolean(errors.email)}
                                    aria-describedby={errors.email ? 'email-error' : undefined}
                                />
                                <InputError id="email-error" message={errors.email} />
                            </div>

                            <div className="grid gap-2">
                                <div className="flex flex-wrap items-center justify-between gap-2">
                                    <Label htmlFor="password">Password</Label>
                                    {canResetPassword && (
                                        <TextLink href={passwordRoutes.request()} className="text-sm">
                                            Forgot password?
                                        </TextLink>
                                    )}
                                </div>
                                <PasswordInput
                                    id="password"
                                    name="password"
                                    required
                                    autoComplete="current-password"
                                    enterKeyHint="done"
                                    placeholder="Password"
                                    className="min-h-11 text-base md:text-sm"
                                    aria-invalid={Boolean(errors.password)}
                                    aria-describedby={errors.password ? 'password-error' : undefined}
                                />
                                <InputError id="password-error" message={errors.password} />
                            </div>

                            <div className="flex items-center gap-3">
                                <Checkbox id="remember" name="remember" className="size-5" />
                                <Label
                                    htmlFor="remember"
                                    className="flex min-h-11 cursor-pointer items-center text-sm font-normal"
                                >
                                    Remember me
                                </Label>
                            </div>

                            <Button
                                type="submit"
                                className="min-h-11 w-full"
                                disabled={processing}
                                data-test="login-button"
                            >
                                {processing && <Spinner />}
                                Log in
                            </Button>
                        </div>

                        <div className="text-center text-sm text-muted-foreground">
                            Don&apos;t have an account?{' '}
                            <TextLink
                                href={authRoutes.register(
                                    teamInvitation ? { invitation: teamInvitation.code } : undefined,
                                )}
                                data-test="register-link"
                            >
                                Sign up
                            </TextLink>
                        </div>
                    </>
                )}
            </Form>
        </>
    );
}

Login.layout = {
    title: 'Log in to your account',
    description: 'Enter your email and password below to log in',
};
