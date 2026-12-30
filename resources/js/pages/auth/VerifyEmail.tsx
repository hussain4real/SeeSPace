import { Form, Head, Link } from '@inertiajs/react';
import { Button } from '@/components/ui/button';
import { Spinner } from '@/components/ui/spinner';
import { authRoutes, verificationRoutes } from '@/lib/routes';

export type VerifyEmailProps = {
    status?: string;
    email?: string;
};

export default function VerifyEmail({ status, email }: VerifyEmailProps) {
    return (
        <>
            <Head title="Email verification" />

            <div className="space-y-6 text-center">
                {email && (
                    <p className="text-sm text-muted-foreground">
                        Verification link sent to <span className="font-medium text-foreground">{email}</span>.
                    </p>
                )}

                {status === 'verification-link-sent' && (
                    <div
                        role="status"
                        aria-live="polite"
                        className="text-sm font-medium text-emerald-700 dark:text-emerald-400"
                    >
                        A new verification link has been sent to the email address you provided during registration.
                    </div>
                )}

                <Form action={verificationRoutes.send()} method="post">
                    {({ processing }) => (
                        <Button
                            type="submit"
                            disabled={processing}
                            variant="secondary"
                            className="min-h-11 w-full sm:w-auto"
                        >
                            {processing && <Spinner />}
                            Resend verification email
                        </Button>
                    )}
                </Form>

                <div>
                    <Link
                        href={authRoutes.logout()}
                        method="post"
                        as="button"
                        className="inline-flex min-h-11 items-center justify-center rounded-md px-3 text-sm text-foreground underline decoration-neutral-300 underline-offset-4 transition-colors hover:decoration-current focus-visible:ring-[3px] focus-visible:ring-ring focus-visible:outline-none dark:decoration-neutral-500"
                    >
                        Log out
                    </Link>
                </div>
            </div>
        </>
    );
}

VerifyEmail.layout = {
    title: 'Email verification',
    description: 'Please verify your email address by clicking on the link we just emailed to you.',
};
