import { Form, Head, Link, router } from '@inertiajs/react';
import { ArrowRightLeft, Eye, LogOut, Pencil, Plus } from 'lucide-react';
import { useState } from 'react';
import { Heading } from '@/components/Heading';
import { InputError } from '@/components/InputError';
import { Badge } from '@/components/ui/badge';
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
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Spinner } from '@/components/ui/spinner';
import { Tooltip, TooltipContent, TooltipProvider, TooltipTrigger } from '@/components/ui/tooltip';
import { teamRoutes } from '@/lib/routes';
import type { Team } from '@/types';

export type TeamsIndexProps = {
    teams: Team[];
};

export default function TeamsIndex({ teams }: TeamsIndexProps) {
    const [createOpen, setCreateOpen] = useState(false);
    const [createFormKey, setCreateFormKey] = useState(0);
    const [teamLeaving, setTeamLeaving] = useState<Team | null>(null);
    const [switchingSlug, setSwitchingSlug] = useState<string | null>(null);
    const [leaving, setLeaving] = useState(false);

    const canLeaveTeam = (team: Team) => !team.isPersonal && team.role !== 'owner';

    const handleCreateOpenChange = (nextOpen: boolean) => {
        setCreateOpen(nextOpen);
        if (!nextOpen) {
            setCreateFormKey((prev) => prev + 1);
        }
    };

    const handleSwitchTeam = (team: Team) => {
        router.post(
            teamRoutes.switch(team.slug),
            {},
            {
                preserveScroll: true,
                onStart: () => setSwitchingSlug(team.slug),
                onFinish: () => setSwitchingSlug(null),
            },
        );
    };

    const handleLeaveTeam = () => {
        if (!teamLeaving) {
            return;
        }

        router.delete(teamRoutes.leave(teamLeaving.slug), {
            onStart: () => setLeaving(true),
            onFinish: () => setLeaving(false),
            onSuccess: () => setTeamLeaving(null),
        });
    };

    return (
        <div className="flex flex-col space-y-6">
            <Head title="Teams" />

            <h1 className="sr-only">Teams</h1>

            <div className="flex flex-wrap items-center justify-between gap-4">
                <Heading variant="small" title="Teams" description="Manage your teams and team memberships" />

                <Dialog open={createOpen} onOpenChange={handleCreateOpenChange}>
                    <DialogTrigger asChild>
                        <Button className="min-h-11" data-test="teams-new-team-button">
                            <Plus aria-hidden="true" />
                            New team
                        </Button>
                    </DialogTrigger>
                    <DialogContent>
                        <Form
                            key={createFormKey}
                            action={teamRoutes.store()}
                            method="post"
                            className="space-y-6"
                            onSuccess={() => handleCreateOpenChange(false)}
                        >
                            {({ errors, processing }) => (
                                <>
                                    <DialogHeader>
                                        <DialogTitle>Create a new team</DialogTitle>
                                        <DialogDescription>
                                            Create a new team to collaborate with others.
                                        </DialogDescription>
                                    </DialogHeader>

                                    <div className="grid gap-2">
                                        <Label htmlFor="create-team-name">Team name</Label>
                                        <Input
                                            id="create-team-name"
                                            name="name"
                                            data-test="create-team-name"
                                            placeholder="My team"
                                            required
                                            autoFocus
                                            enterKeyHint="done"
                                            className="min-h-11 text-base md:text-sm"
                                            aria-invalid={Boolean(errors.name)}
                                            aria-describedby={errors.name ? 'create-team-name-error' : undefined}
                                        />
                                        <InputError id="create-team-name-error" message={errors.name} />
                                    </div>

                                    <DialogFooter className="gap-2">
                                        <DialogClose asChild>
                                            <Button variant="secondary" className="min-h-11">
                                                Cancel
                                            </Button>
                                        </DialogClose>
                                        <Button
                                            type="submit"
                                            className="min-h-11"
                                            data-test="create-team-submit"
                                            disabled={processing}
                                        >
                                            {processing && <Spinner />}
                                            Create team
                                        </Button>
                                    </DialogFooter>
                                </>
                            )}
                        </Form>
                    </DialogContent>
                </Dialog>
            </div>

            <div className="space-y-3">
                {teams.map((team) => {
                    const isSwitching = switchingSlug === team.slug;
                    return (
                        <div
                            key={team.id}
                            data-test="team-row"
                            className="flex flex-wrap items-center justify-between gap-4 rounded-lg border p-4"
                        >
                            <div className="min-w-0 space-y-1">
                                <div className="flex flex-wrap items-center gap-2">
                                    <span className="truncate font-medium">{team.name}</span>
                                    {team.isPersonal && <Badge variant="secondary">Personal</Badge>}
                                    {team.isCurrent && <Badge variant="outline">Current</Badge>}
                                </div>
                                {team.roleLabel && <p className="text-sm text-muted-foreground">{team.roleLabel}</p>}
                            </div>

                            <TooltipProvider>
                                <div className="flex flex-wrap items-center gap-1">
                                    {!team.isCurrent && (
                                        <Button
                                            variant="outline"
                                            size="sm"
                                            className="min-h-11"
                                            data-test="team-switch-button"
                                            disabled={isSwitching}
                                            onClick={() => handleSwitchTeam(team)}
                                        >
                                            {isSwitching ? <Spinner /> : <ArrowRightLeft aria-hidden="true" />}
                                            Switch
                                        </Button>
                                    )}

                                    {canLeaveTeam(team) && (
                                        <Tooltip>
                                            <TooltipTrigger asChild>
                                                <Button
                                                    data-test="team-leave-button"
                                                    variant="ghost"
                                                    size="icon"
                                                    className="min-h-11 min-w-11"
                                                    aria-label={`Leave ${team.name}`}
                                                    onClick={() => setTeamLeaving(team)}
                                                >
                                                    <LogOut aria-hidden="true" />
                                                </Button>
                                            </TooltipTrigger>
                                            <TooltipContent>
                                                <p>Leave team</p>
                                            </TooltipContent>
                                        </Tooltip>
                                    )}

                                    {team.role === 'member' ? (
                                        <Tooltip>
                                            <TooltipTrigger asChild>
                                                <Button
                                                    data-test="team-view-button"
                                                    variant="ghost"
                                                    size="icon"
                                                    className="min-h-11 min-w-11"
                                                    asChild
                                                >
                                                    <Link
                                                        href={teamRoutes.edit(team.slug)}
                                                        aria-label={`View ${team.name}`}
                                                    >
                                                        <Eye aria-hidden="true" />
                                                    </Link>
                                                </Button>
                                            </TooltipTrigger>
                                            <TooltipContent>
                                                <p>View team</p>
                                            </TooltipContent>
                                        </Tooltip>
                                    ) : (
                                        <Tooltip>
                                            <TooltipTrigger asChild>
                                                <Button
                                                    data-test="team-edit-button"
                                                    variant="ghost"
                                                    size="icon"
                                                    className="min-h-11 min-w-11"
                                                    asChild
                                                >
                                                    <Link
                                                        href={teamRoutes.edit(team.slug)}
                                                        aria-label={`Edit ${team.name}`}
                                                    >
                                                        <Pencil aria-hidden="true" />
                                                    </Link>
                                                </Button>
                                            </TooltipTrigger>
                                            <TooltipContent>
                                                <p>Edit team</p>
                                            </TooltipContent>
                                        </Tooltip>
                                    )}
                                </div>
                            </TooltipProvider>
                        </div>
                    );
                })}

                {teams.length === 0 && (
                    <p className="py-8 text-center text-sm text-muted-foreground">
                        You don&apos;t belong to any teams yet.
                    </p>
                )}
            </div>

            <Dialog open={teamLeaving !== null} onOpenChange={(open) => !open && setTeamLeaving(null)}>
                <DialogContent>
                    <DialogHeader>
                        <DialogTitle>Leave team</DialogTitle>
                        <DialogDescription>
                            Are you sure you want to leave <strong>{teamLeaving?.name}</strong>?
                        </DialogDescription>
                    </DialogHeader>

                    <DialogFooter className="gap-2">
                        <DialogClose asChild>
                            <Button variant="secondary" className="min-h-11">
                                Cancel
                            </Button>
                        </DialogClose>
                        <Button
                            data-test="leave-team-confirm"
                            variant="destructive"
                            className="min-h-11"
                            disabled={leaving}
                            onClick={handleLeaveTeam}
                        >
                            {leaving && <Spinner />}
                            Leave team
                        </Button>
                    </DialogFooter>
                </DialogContent>
            </Dialog>
        </div>
    );
}

TeamsIndex.layout = {
    breadcrumbs: [
        {
            title: 'Teams',
            href: teamRoutes.index(),
        },
    ],
};
