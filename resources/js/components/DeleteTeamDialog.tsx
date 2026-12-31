import { Form } from '@inertiajs/react';
import { useState } from 'react';
import { InputError } from '@/components/InputError';
import { Button } from '@/components/ui/button';
import {
    Dialog,
    DialogClose,
    DialogContent,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogTitle,
} from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { teamRoutes } from '@/lib/routes';
import type { Team } from '@/types';

export type DeleteTeamDialogProps = {
    team: Team;
    open: boolean;
    onOpenChange: (open: boolean) => void;
};

export function DeleteTeamDialog({ team, open, onOpenChange }: DeleteTeamDialogProps) {
    const [confirmationName, setConfirmationName] = useState('');
    const [formKey, setFormKey] = useState(0);

    const canDelete = confirmationName === team.name;

    const handleOpenChange = (nextOpen: boolean) => {
        onOpenChange(nextOpen);
        if (!nextOpen) {
            setConfirmationName('');
            setFormKey((prev) => prev + 1);
        }
    };

    return (
        <Dialog open={open} onOpenChange={handleOpenChange}>
            <DialogContent>
                <Form
                    key={formKey}
                    action={teamRoutes.destroy(team.slug)}
                    method="delete"
                    className="space-y-6"
                    onSuccess={() => handleOpenChange(false)}
                >
                    {({ errors, processing }) => (
                        <>
                            <DialogHeader>
                                <DialogTitle>Are you sure?</DialogTitle>
                                <DialogDescription>
                                    This action cannot be undone. This will permanently delete the team{' '}
                                    <strong>&ldquo;{team.name}&rdquo;</strong>.
                                </DialogDescription>
                            </DialogHeader>

                            <div className="grid gap-2 py-2">
                                <Label htmlFor="delete-team-confirmation-name">
                                    Type <strong>&ldquo;{team.name}&rdquo;</strong> to confirm
                                </Label>
                                <Input
                                    id="delete-team-confirmation-name"
                                    name="name"
                                    data-test="delete-team-name"
                                    value={confirmationName}
                                    onChange={(event) => setConfirmationName(event.target.value)}
                                    placeholder="Enter team name"
                                    autoComplete="off"
                                />
                                <InputError message={errors.name} />
                            </div>

                            <DialogFooter className="gap-2">
                                <DialogClose asChild>
                                    <Button variant="secondary">Cancel</Button>
                                </DialogClose>
                                <Button
                                    type="submit"
                                    data-test="delete-team-confirm"
                                    variant="destructive"
                                    disabled={!canDelete || processing}
                                >
                                    Delete team
                                </Button>
                            </DialogFooter>
                        </>
                    )}
                </Form>
            </DialogContent>
        </Dialog>
    );
}
