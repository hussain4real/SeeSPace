import { Form, Head, Link, usePage } from '@inertiajs/react';
import { ArrowRight } from 'lucide-react';
import { DeleteUser } from '@/components/DeleteUser';
import { Heading } from '@/components/Heading';
import { InputError } from '@/components/InputError';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Spinner } from '@/components/ui/spinner';
import { publisherRoutes, settingsRoutes, verificationRoutes } from '@/lib/routes';

export type ProfileProps = {
    mustVerifyEmail: boolean;
    status?: string;
    canManagePublisherName: boolean;
};

export default function Profile({ mustVerifyEmail, status, canManagePublisherName }: ProfileProps) {
    const user = usePage().props.auth?.user ?? null;

    return (
        <div className="space-y-10">
            <Head title="Profile settings" />

            <h1 className="sr-only">Profile settings</h1>

            <div className="flex flex-col space-y-6">
                <Heading variant="small" title="Profile" description="Update your name and email address" />

                <Form
                    key={`${user?.id ?? 'guest'}-${user?.name ?? ''}-${user?.email ?? ''}`}
                    action={settingsRoutes.updateProfile()}
                    method="patch"
                    className="space-y-6"
                >
                    {({ errors, processing }) => (
                        <>
                            <div className="grid gap-2">
                                <Label htmlFor="name">Name</Label>
                                <Input
                                    id="name"
                                    name="name"
                                    type="text"
                                    defaultValue={user?.name ?? ''}
                                    required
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
                                    defaultValue={user?.email ?? ''}
                                    required
                                    autoComplete="username"
                                    spellCheck={false}
                                    autoCorrect="off"
                                    autoCapitalize="none"
                                    enterKeyHint="done"
                                    placeholder="Email address"
                                    className="min-h-11 text-base md:text-sm"
                                    aria-invalid={Boolean(errors.email)}
                                    aria-describedby={errors.email ? 'email-error' : undefined}
                                />
                                <InputError id="email-error" message={errors.email} />
                            </div>

                            {mustVerifyEmail && user && !user.email_verified_at && (
                                <div className="space-y-2 rounded-lg border border-amber-200 bg-amber-50 p-4 text-sm text-amber-950 dark:border-amber-900/50 dark:bg-amber-950/30 dark:text-amber-100">
                                    <p>
                                        Your email address is unverified.{' '}
                                        <Link
                                            href={verificationRoutes.send()}
                                            method="post"
                                            as="button"
                                            className="inline rounded-sm font-medium underline underline-offset-4 transition-colors hover:opacity-80 focus-visible:ring-[3px] focus-visible:ring-ring focus-visible:outline-none"
                                        >
                                            Click here to re-send the verification email.
                                        </Link>
                                    </p>

                                    {status === 'verification-link-sent' && (
                                        <div
                                            role="status"
                                            aria-live="polite"
                                            className="font-medium text-emerald-700 dark:text-emerald-400"
                                        >
                                            A new verification link has been sent to your email address.
                                        </div>
                                    )}
                                </div>
                            )}

                            <div className="flex items-center gap-4">
                                <Button
                                    type="submit"
                                    className="min-h-11"
                                    disabled={processing}
                                    data-test="update-profile-button"
                                >
                                    {processing && <Spinner />}
                                    Save
                                </Button>
                            </div>
                        </>
                    )}
                </Form>
            </div>

            {canManagePublisherName && (
                <div className="space-y-3 border-t pt-8">
                    <Heading
                        variant="small"
                        title="Publisher display name"
                        description="Manage the public name approved for your marketplace publisher profile"
                    />
                    <Button variant="outline" className="min-h-11" asChild>
                        <Link href={publisherRoutes.displayName()}>
                            Manage publisher display name
                            <ArrowRight aria-hidden="true" />
                        </Link>
                    </Button>
                </div>
            )}

            <DeleteUser />
        </div>
    );
}

Profile.layout = {
    breadcrumbs: [
        {
            title: 'Profile settings',
            href: settingsRoutes.profile(),
        },
    ],
};
