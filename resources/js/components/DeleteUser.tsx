import { Form } from '@inertiajs/react';
import { useRef } from 'react';
import { Heading } from '@/components/Heading';
import { InputError } from '@/components/InputError';
import { PasswordInput } from '@/components/PasswordInput';
import { Button } from '@/components/ui/button';
import {
    Dialog,
    DialogClose,
    DialogContent,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogTitle,
    DialogTrigger,
} from '@/components/ui/dialog';
import { Label } from '@/components/ui/label';
import { settingsRoutes } from '@/lib/routes';

export function DeleteUser() {
    const passwordInputRef = useRef<HTMLInputElement>(null);

    return (
        <div className="space-y-6">
            <Heading variant="small" title="Delete account" description="Permanently delete your account" />
            <div className="space-y-4 rounded-lg border border-red-100 bg-red-50 p-4 dark:border-red-200/10 dark:bg-red-700/10">
                <div className="space-y-0.5 text-red-700 dark:text-red-100">
                    <p className="font-medium">Warning</p>
                    <p className="text-sm">Please proceed with caution, this cannot be undone.</p>
                </div>

                <Dialog>
                    <DialogTrigger asChild>
                        <Button variant="destructive" data-test="delete-user-button">
                            Delete account
                        </Button>
                    </DialogTrigger>
                    <DialogContent>
                        <Form
                            action={settingsRoutes.destroyProfile()}
                            method="delete"
                            options={{ preserveScroll: true }}
                            resetOnSuccess
                            onError={() => passwordInputRef.current?.focus()}
                            className="space-y-6"
                        >
                            {({ errors, processing, reset, clearErrors }) => (
                                <>
                                    <DialogHeader className="space-y-3">
                                        <DialogTitle>Are you sure you want to delete your account?</DialogTitle>
                                        <DialogDescription>
                                            This permanently deletes your account. If you are the only owner of a shared
                                            team, resolve its ownership or close it separately first. Enter your
                                            password to confirm account deletion.
                                        </DialogDescription>
                                    </DialogHeader>

                                    <div className="grid gap-2">
                                        <Label htmlFor="delete-account-password" className="sr-only">
                                            Password
                                        </Label>
                                        <PasswordInput
                                            id="delete-account-password"
                                            name="password"
                                            ref={passwordInputRef}
                                            placeholder="Password"
                                            autoComplete="current-password"
                                        />
                                        <InputError message={errors.password} />
                                        <InputError message={errors.account} />
                                    </div>

                                    <DialogFooter className="gap-2">
                                        <DialogClose asChild>
                                            <Button
                                                variant="secondary"
                                                onClick={() => {
                                                    clearErrors();
                                                    reset();
                                                }}
                                            >
                                                Cancel
                                            </Button>
                                        </DialogClose>
                                        <Button
                                            type="submit"
                                            variant="destructive"
                                            disabled={processing}
                                            data-test="confirm-delete-user-button"
                                        >
                                            Delete account
                                        </Button>
                                    </DialogFooter>
                                </>
                            )}
                        </Form>
                    </DialogContent>
                </Dialog>
            </div>
        </div>
    );
}
