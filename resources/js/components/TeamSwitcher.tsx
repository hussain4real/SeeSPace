import { Form, router, usePage } from '@inertiajs/react';
import { Check, ChevronsUpDown, Plus, Users } from 'lucide-react';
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
import {
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuItem,
    DropdownMenuLabel,
    DropdownMenuSeparator,
    DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { useIsMobile } from '@/hooks/useMobile';
import { teamRoutes } from '@/lib/routes';
import { cn } from '@/lib/utils';
import type { Team } from '@/types';

function replaceTeamSlugInPath(pathname: string, previousSlug: string, nextSlug: string): string | null {
    const normalized = pathname.replace(/\/+$/, '') || '/';
    const segments = normalized.split('/');
    const decodedSegment = (index: number): string | null => {
        const raw = segments[index];
        if (raw === undefined) {
            return null;
        }
        try {
            return decodeURIComponent(raw);
        } catch {
            return raw;
        }
    };

    if (
        segments.length === 4 &&
        segments[1] === 'teams' &&
        decodedSegment(2) === previousSlug &&
        segments[3] === 'dashboard'
    ) {
        segments[2] = encodeURIComponent(nextSlug);
        return segments.join('/');
    }

    if (
        segments.length === 4 &&
        segments[1] === 'settings' &&
        segments[2] === 'teams' &&
        decodedSegment(3) === previousSlug
    ) {
        segments[3] = encodeURIComponent(nextSlug);
        return segments.join('/');
    }

    return null;
}

export function TeamSwitcher({ inHeader = false }: { inHeader?: boolean }) {
    const page = usePage();
    const isMobile = useIsMobile();
    const [createOpen, setCreateOpen] = useState(false);

    const currentTeam = page.props.currentTeam ?? null;
    const teams = page.props.teams ?? [];

    const switchTeam = (team: Team) => {
        const previousSlug = currentTeam?.slug;

        router.post(
            teamRoutes.switch(team.slug),
            {},
            {
                onSuccess: () => {
                    if (!previousSlug || typeof window === 'undefined') {
                        router.reload();
                        return;
                    }

                    const nextPath = replaceTeamSlugInPath(window.location.pathname, previousSlug, team.slug);
                    if (nextPath) {
                        router.visit(`${nextPath}${window.location.search}${window.location.hash}`, { replace: true });
                        return;
                    }

                    router.reload();
                },
            },
        );
    };

    return (
        <>
            <DropdownMenu>
                <DropdownMenuTrigger asChild>
                    <Button
                        data-test="team-switcher-trigger"
                        variant="ghost"
                        className={
                            inHeader
                                ? 'h-9 gap-1 px-2'
                                : 'w-full justify-start px-2 has-[>svg]:px-2 data-[state=open]:bg-sidebar-accent data-[state=open]:text-sidebar-accent-foreground'
                        }
                    >
                        <Users
                            aria-hidden="true"
                            className={
                                inHeader ? 'hidden' : 'hidden size-4 shrink-0 group-data-[collapsible=icon]:block'
                            }
                        />
                        <div
                            className={
                                inHeader
                                    ? 'grid flex-1 text-left text-sm leading-tight'
                                    : 'grid flex-1 text-left text-sm leading-tight group-data-[collapsible=icon]:hidden'
                            }
                        >
                            <span
                                className={inHeader ? 'max-w-[120px] truncate font-medium' : 'truncate font-semibold'}
                            >
                                {currentTeam?.name ?? 'Select team'}
                            </span>
                        </div>
                        <ChevronsUpDown
                            aria-hidden="true"
                            className={inHeader ? 'size-4 opacity-50' : 'ml-auto group-data-[collapsible=icon]:hidden'}
                        />
                    </Button>
                </DropdownMenuTrigger>

                <DropdownMenuContent
                    className={inHeader ? 'w-56' : 'w-(--radix-dropdown-menu-trigger-width) min-w-56 rounded-lg'}
                    side={inHeader ? undefined : isMobile ? 'bottom' : 'right'}
                    align={inHeader ? 'end' : 'start'}
                    sideOffset={inHeader ? undefined : 4}
                >
                    <DropdownMenuLabel className="text-xs text-muted-foreground">Teams</DropdownMenuLabel>
                    {teams.map((team) => (
                        <DropdownMenuItem
                            key={team.id}
                            data-test="team-switcher-item"
                            className={cn('cursor-pointer gap-2', !inHeader && 'p-2')}
                            onSelect={() => switchTeam(team)}
                        >
                            <span className="truncate">{team.name}</span>
                            {currentTeam?.id === team.id && <Check className="ml-auto size-4" aria-hidden="true" />}
                        </DropdownMenuItem>
                    ))}
                    <DropdownMenuSeparator />
                    <DropdownMenuItem
                        data-test="team-switcher-new-team"
                        className={cn('cursor-pointer gap-2', !inHeader && 'p-2')}
                        onSelect={() => setCreateOpen(true)}
                    >
                        <Plus className="size-4" aria-hidden="true" />
                        <span className="text-muted-foreground">New team</span>
                    </DropdownMenuItem>
                </DropdownMenuContent>
            </DropdownMenu>

            <Dialog open={createOpen} onOpenChange={setCreateOpen}>
                <DialogContent>
                    <Form
                        action={teamRoutes.store()}
                        method="post"
                        className="space-y-6"
                        resetOnSuccess
                        onSuccess={() => setCreateOpen(false)}
                    >
                        {({ errors, processing }) => (
                            <>
                                <DialogHeader>
                                    <DialogTitle>Create a new team</DialogTitle>
                                    <DialogDescription>Create a new team to collaborate with others.</DialogDescription>
                                </DialogHeader>

                                <div className="grid gap-2">
                                    <Label htmlFor="switcher-create-team-name">Team name</Label>
                                    <Input
                                        id="switcher-create-team-name"
                                        name="name"
                                        data-test="create-team-name"
                                        placeholder="My team"
                                        required
                                    />
                                    <InputError message={errors.name} />
                                </div>

                                <DialogFooter className="gap-2">
                                    <DialogClose asChild>
                                        <Button variant="secondary">Cancel</Button>
                                    </DialogClose>
                                    <Button type="submit" data-test="create-team-submit" disabled={processing}>
                                        Create team
                                    </Button>
                                </DialogFooter>
                            </>
                        )}
                    </Form>
                </DialogContent>
            </Dialog>
        </>
    );
}
