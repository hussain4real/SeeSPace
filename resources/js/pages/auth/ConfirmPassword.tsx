import { Form, Head } from '@inertiajs/react';
import { InputError } from '@/components/InputError';
import { PasswordInput } from '@/components/PasswordInput';
import { Button } from '@/components/ui/button';
import { Label } from '@/components/ui/label';
import { Spinner } from '@/components/ui/spinner';
import { passwordRoutes } from '@/lib/routes';

export default function ConfirmPassword() {
    return (
        <>
            <Head title="Confirm password" />

            <Form action={passwordRoutes.confirmStore()} method="post" resetOnSuccess className="space-y-6">
                {({ errors, processing }) => (
                    <>
                        <div className="grid gap-2">
                            <Label htmlFor="password">Password</Label>
                            <PasswordInput
                                id="password"
                                name="password"
                                required
                                autoFocus
                                autoComplete="current-password"
                                enterKeyHint="done"
                                placeholder="Password"
                                className="min-h-11 text-base md:text-sm"
                                aria-invalid={Boolean(errors.password)}
                                aria-describedby={errors.password ? 'password-error' : undefined}
                            />
                            <InputError id="password-error" message={errors.password} />
                        </div>

                        <Button
                            type="submit"
                            className="min-h-11 w-full"
                            disabled={processing}
                            data-test="confirm-password-button"
                        >
                            {processing && <Spinner />}
                            Confirm password
                        </Button>
                    </>
                )}
            </Form>
        </>
    );
}

ConfirmPassword.layout = {
    title: 'Confirm password',
    description: 'This is a secure area of the application. Please confirm your password before continuing.',
};
