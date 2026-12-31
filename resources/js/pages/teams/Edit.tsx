import { Form, Head, router, usePage } from '@inertiajs/react';
import { ArrowRightLeft, ChevronDown, LogOut, Mail, UserPlus, X } from 'lucide-react';
import { useState } from 'react';
import { DeleteTeamDialog } from '@/components/DeleteTeamDialog';
import { Heading } from '@/components/Heading';
import { InputError } from '@/components/InputError';
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar';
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
} from '@/components/ui/dialog';
import {
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuItem,
    DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Spinner } from '@/components/ui/spinner';
import { Tooltip, TooltipContent, TooltipProvider, TooltipTrigger } from '@/components/ui/tooltip';
import { getInitials } from '@/hooks/useInitials';
import { teamRoutes } from '@/lib/routes';
import type { RoleOption, Team, TeamInvitation, TeamMember, TeamPermissions, TeamRole } from '@/types';

export type TeamsEditProps = {
    team: {
        id: number;
        name: string;
        slug: string;
        isPersonal: boolean;
    };
    members: TeamMember[];
    invitations: TeamInvitation[];
    permissions: TeamPermissions;
    availableRoles: RoleOption[];
};

function defaultInviteRole(availableRoles: RoleOption[]): TeamRole {
    if (availableRoles.some((role) => role.value === 'member')) {
        return 'member';
    }
    return availableRoles[0]?.value ?? 'member';
}

export default function TeamsEdit({ team, members, invitations, permissions, availableRoles }: TeamsEditProps) {
    const page = usePage();
    const currentTeam = page.props.currentTeam ?? null;
    const currentUser = page.props.auth?.user ?? null;

    const [inviteDialogOpen, setInviteDialogOpen] = useState(false);
    const [inviteFormKey, setInviteFormKey] = useState(0);
    const [inviteRole, setInviteRole] = useState<TeamRole>(() => defaultInviteRole(availableRoles));

    const [deleteDialogOpen, setDeleteDialogOpen] = useState(false);
    const [leaveDialogOpen, setLeaveDialogOpen] = useState(false);
    const [memberToRemove, setMemberToRemove] = useState<TeamMember | null>(null);
    const [invitationToCancel, setInvitationToCancel] = useState<TeamInvitation | null>(null);

    const [switching, setSwitching] = useState(false);
    const [leaving, setLeaving] = useState(false);
    const [removingMember, setRemovingMember] = useState(false);
    const [cancellingInvitation, setCancellingInvitation] = useState(false);
    const [updatingMemberId, setUpdatingMemberId] = useState<number | null>(null);

    const isCurrentTeam = currentTeam?.id === team.id;
    const currentMembership = currentUser ? members.find((member) => member.id === currentUser.id) : undefined;
    const canLeaveTeam = !team.isPersonal && currentMembership !== undefined && currentMembership.role !== 'owner';
    const pageTitle = permissions.canUpdateTeam ? `Edit ${team.name}` : `View ${team.name}`;

    const handleInviteOpenChange = (nextOpen: boolean) => {
        setInviteDialogOpen(nextOpen);
        if (!nextOpen) {
            setInviteRole(defaultInviteRole(availableRoles));
            setInviteFormKey((prev) => prev + 1);
        }
    };

    const handleSwitchTeam = () => {
        router.post(
            teamRoutes.switch(team.slug),
            {},
            {
                preserveScroll: true,
                onStart: () => setSwitching(true),
                onFinish: () => setSwitching(false),
            },
        );
    };

    const handleLeaveTeam = () => {
        router.delete(teamRoutes.leave(team.slug), {
            onStart: () => setLeaving(true),
            onFinish: () => setLeaving(false),
            onSuccess: () => setLeaveDialogOpen(false),
        });
    };

    const handleUpdateMemberRole = (member: TeamMember, newRole: TeamRole) => {
        router.patch(
            teamRoutes.updateMember(team.slug, member.id),
            { role: newRole },
            {
                preserveScroll: true,
                onStart: () => setUpdatingMemberId(member.id),
                onFinish: () => setUpdatingMemberId(null),
            },
        );
    };

    const handleRemoveMember = () => {
        if (!memberToRemove) {
            return;
        }

        router.delete(teamRoutes.removeMember(team.slug, memberToRemove.id), {
            preserveScroll: true,
            onStart: () => setRemovingMember(true),
            onFinish: () => setRemovingMember(false),
            onSuccess: () => setMemberToRemove(null),
        });
    };

    const handleCancelInvitation = () => {
        if (!invitationToCancel) {
            return;
        }

        router.delete(teamRoutes.destroyInvitation(team.slug, invitationToCancel.code), {
            preserveScroll: true,
            onStart: () => setCancellingInvitation(true),
            onFinish: () => setCancellingInvitation(false),
            onSuccess: () => setInvitationToCancel(null),
        });
    };

    return (
        <div className="flex flex-col space-y-10">
            <Head title={pageTitle} />

            <h1 className="sr-only">{pageTitle}</h1>

            <div className="space-y-6">
                <div className="flex flex-wrap items-start justify-between gap-4">
                    <div className="space-y-2">
                        <Heading
                            variant="small"
                            title={permissions.canUpdateTeam ? 'Team settings' : team.name}
                            description={permissions.canUpdateTeam ? 'Update your team name and settings' : undefined}
                        />
                        <div className="flex flex-wrap items-center gap-2">
                            {team.isPersonal && <Badge variant="secondary">Personal</Badge>}
                            {isCurrentTeam && <Badge variant="outline">Current team</Badge>}
                        </div>
                    </div>

                    <div className="flex flex-wrap items-center gap-2">
                        {!isCurrentTeam && (
                            <Button
                                variant="outline"
                                className="min-h-11"
                                data-test="team-switch-button"
                                disabled={switching}
                                onClick={handleSwitchTeam}
                            >
                                {switching ? <Spinner /> : <ArrowRightLeft aria-hidden="true" />}
                                Switch team
                            </Button>
                        )}
                        {canLeaveTeam && (
                            <Button
                                variant="secondary"
                                className="min-h-11"
                                data-test="team-leave-button"
                                onClick={() => setLeaveDialogOpen(true)}
                            >
                                <LogOut aria-hidden="true" />
                                Leave team
                            </Button>
                        )}
                    </div>
                </div>

                {permissions.canUpdateTeam && (
                    <Form
                        key={`${team.slug}-${team.name}`}
                        action={teamRoutes.update(team.slug)}
                        method="patch"
                        className="space-y-6"
                    >
                        {({ errors, processing }) => (
                            <>
                                <div className="grid gap-2">
                                    <Label htmlFor="name">Team name</Label>
                                    <Input
                                        id="name"
                                        name="name"
                                        data-test="team-name-input"
                                        defaultValue={team.name}
                                        required
                                        enterKeyHint="done"
                                        className="min-h-11 text-base md:text-sm"
                                        aria-invalid={Boolean(errors.name)}
                                        aria-describedby={errors.name ? 'team-name-error' : undefined}
                                    />
                                    <InputError id="team-name-error" message={errors.name} />
                                </div>

                                <div className="flex items-center gap-4">
                                    <Button
                                        type="submit"
                                        className="min-h-11"
                                        data-test="team-save-button"
                                        disabled={processing}
                                    >
                                        {processing && <Spinner />}
                                        Save
                                    </Button>
                                </div>
                            </>
                        )}
                    </Form>
                )}
            </div>

            <div className="space-y-6">
                <div className="flex flex-wrap items-center justify-between gap-4">
                    <Heading
                        variant="small"
                        title="Team members"
                        description={permissions.canCreateInvitation ? 'Manage who belongs to this team' : undefined}
                    />

                    {permissions.canCreateInvitation && (
                        <Button
                            className="min-h-11"
                            data-test="invite-member-button"
                            onClick={() => setInviteDialogOpen(true)}
                        >
                            <UserPlus aria-hidden="true" />
                            Invite member
                        </Button>
                    )}
                </div>

                <div className="space-y-3">
                    {members.map((member) => {
                        const isUpdating = updatingMemberId === member.id;
                        return (
                            <div
                                key={member.id}
                                data-test="member-row"
                                className="flex flex-wrap items-center justify-between gap-4 rounded-lg border p-4"
                            >
                                <div className="flex min-w-0 items-center gap-4">
                                    <Avatar className="size-10 shrink-0">
                                        {member.avatar && <AvatarImage src={member.avatar} alt={member.name} />}
                                        <AvatarFallback>{getInitials(member.name)}</AvatarFallback>
                                    </Avatar>
                                    <div className="min-w-0">
                                        <div className="truncate font-medium">{member.name}</div>
                                        <div className="truncate text-sm text-muted-foreground">{member.email}</div>
                                    </div>
                                </div>

                                <div className="flex items-center gap-2">
                                    {member.role !== 'owner' && permissions.canUpdateMember ? (
                                        <DropdownMenu>
                                            <DropdownMenuTrigger asChild>
                                                <Button
                                                    data-test="member-role-trigger"
                                                    variant="outline"
                                                    size="sm"
                                                    className="min-h-11"
                                                    disabled={isUpdating}
                                                >
                                                    {isUpdating && <Spinner />}
                                                    {member.role_label}
                                                    <ChevronDown className="size-4 opacity-50" aria-hidden="true" />
                                                </Button>
                                            </DropdownMenuTrigger>
                                            <DropdownMenuContent align="end">
                                                {availableRoles.map((role) => (
                                                    <DropdownMenuItem
                                                        key={role.value}
                                                        data-test="member-role-option"
                                                        className="min-h-10 cursor-pointer"
                                                        onSelect={() => handleUpdateMemberRole(member, role.value)}
                                                    >
                                                        {role.label}
                                                    </DropdownMenuItem>
                                                ))}
                                            </DropdownMenuContent>
                                        </DropdownMenu>
                                    ) : (
                                        <Badge variant="secondary">{member.role_label}</Badge>
                                    )}

                                    {member.role !== 'owner' && permissions.canRemoveMember && (
                                        <TooltipProvider>
                                            <Tooltip>
                                                <TooltipTrigger asChild>
                                                    <Button
                                                        data-test="member-remove-button"
                                                        variant="ghost"
                                                        size="icon"
                                                        className="min-h-11 min-w-11"
                                                        aria-label={`Remove ${member.name}`}
                                                        onClick={() => setMemberToRemove(member)}
                                                    >
                                                        <X aria-hidden="true" />
                                                    </Button>
                                                </TooltipTrigger>
                                                <TooltipContent>
                                                    <p>Remove member</p>
                                                </TooltipContent>
                                            </Tooltip>
                                        </TooltipProvider>
                                    )}
                                </div>
                            </div>
                        );
                    })}
                </div>
            </div>

            {invitations.length > 0 && (
                <div className="space-y-6">
                    <Heading
                        variant="small"
                        title="Pending invitations"
                        description="Invitations that haven't been accepted yet"
                    />

                    <div className="space-y-3">
                        {invitations.map((invitation) => (
                            <div
                                key={invitation.code}
                                data-test="invitation-row"
                                className="flex flex-wrap items-center justify-between gap-4 rounded-lg border p-4"
                            >
                                <div className="flex min-w-0 items-center gap-4">
                                    <div className="flex size-10 shrink-0 items-center justify-center rounded-full bg-muted">
                                        <Mail className="size-5 text-muted-foreground" aria-hidden="true" />
                                    </div>
                                    <div className="min-w-0">
                                        <div className="truncate font-medium">{invitation.email}</div>
                                        <div className="text-sm text-muted-foreground">{invitation.role_label}</div>
                                    </div>
                                </div>

                                {permissions.canCancelInvitation && (
                                    <TooltipProvider>
                                        <Tooltip>
                                            <TooltipTrigger asChild>
                                                <Button
                                                    data-test="invitation-cancel-button"
                                                    variant="ghost"
                                                    size="icon"
                                                    className="min-h-11 min-w-11"
                                                    aria-label={`Cancel invitation for ${invitation.email}`}
                                                    onClick={() => setInvitationToCancel(invitation)}
                                                >
                                                    <X aria-hidden="true" />
                                                </Button>
                                            </TooltipTrigger>
                                            <TooltipContent>
                                                <p>Cancel invitation</p>
                                            </TooltipContent>
                                        </Tooltip>
                                    </TooltipProvider>
                                )}
                            </div>
                        ))}
                    </div>
                </div>
            )}

            {permissions.canDeleteTeam && !team.isPersonal && (
                <div className="space-y-6">
                    <Heading variant="small" title="Delete team" description="Permanently delete your team" />
                    <div className="space-y-4 rounded-lg border border-red-100 bg-red-50 p-4 dark:border-red-200/10 dark:bg-red-700/10">
                        <div className="space-y-0.5 text-red-700 dark:text-red-100">
                            <p className="font-medium">Warning</p>
                            <p className="text-sm">Please proceed with caution, this cannot be undone.</p>
                        </div>
                        <Button
                            data-test="delete-team-button"
                            variant="destructive"
                            className="min-h-11"
                            onClick={() => setDeleteDialogOpen(true)}
                        >
                            Delete team
                        </Button>
                    </div>
                </div>
            )}

            {permissions.canCreateInvitation && (
                <Dialog open={inviteDialogOpen} onOpenChange={handleInviteOpenChange}>
                    <DialogContent>
                        <Form
                            key={inviteFormKey}
                            action={teamRoutes.storeInvitation(team.slug)}
                            method="post"
                            className="space-y-6"
                            onSuccess={() => handleInviteOpenChange(false)}
                        >
                            {({ errors, processing }) => (
                                <>
                                    <DialogHeader>
                                        <DialogTitle>Invite a team member</DialogTitle>
                                        <DialogDescription>Send an invitation to join this team.</DialogDescription>
                                    </DialogHeader>

                                    <div className="grid gap-4">
                                        <div className="grid gap-2">
                                            <Label htmlFor="invite-email">Email address</Label>
                                            <Input
                                                id="invite-email"
                                                name="email"
                                                data-test="invite-email"
                                                type="email"
                                                required
                                                autoFocus
                                                autoComplete="off"
                                                spellCheck={false}
                                                autoCorrect="off"
                                                autoCapitalize="none"
                                                enterKeyHint="next"
                                                placeholder="colleague@example.com"
                                                className="min-h-11 text-base md:text-sm"
                                                aria-invalid={Boolean(errors.email)}
                                                aria-describedby={errors.email ? 'invite-email-error' : undefined}
                                            />
                                            <InputError id="invite-email-error" message={errors.email} />
                                        </div>

                                        <div className="grid gap-2">
                                            <Label htmlFor="invite-role">Role</Label>
                                            <input type="hidden" name="role" value={inviteRole} />
                                            <Select
                                                value={inviteRole}
                                                onValueChange={(value) => setInviteRole(value as TeamRole)}
                                            >
                                                <SelectTrigger
                                                    id="invite-role"
                                                    data-test="invite-role"
                                                    className="min-h-11 w-full"
                                                    aria-invalid={Boolean(errors.role)}
                                                    aria-describedby={errors.role ? 'invite-role-error' : undefined}
                                                >
                                                    <SelectValue placeholder="Select a role" />
                                                </SelectTrigger>
                                                <SelectContent>
                                                    {availableRoles.map((role) => (
                                                        <SelectItem key={role.value} value={role.value}>
                                                            {role.label}
                                                        </SelectItem>
                                                    ))}
                                                </SelectContent>
                                            </Select>
                                            <InputError id="invite-role-error" message={errors.role} />
                                        </div>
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
                                            data-test="invite-submit"
                                            disabled={processing}
                                        >
                                            {processing && <Spinner />}
                                            Send invitation
                                        </Button>
                                    </DialogFooter>
                                </>
                            )}
                        </Form>
                    </DialogContent>
                </Dialog>
            )}

            <Dialog open={leaveDialogOpen} onOpenChange={setLeaveDialogOpen}>
                <DialogContent>
                    <DialogHeader>
                        <DialogTitle>Leave team</DialogTitle>
                        <DialogDescription>
                            Are you sure you want to leave <strong>{team.name}</strong>?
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

            <Dialog open={memberToRemove !== null} onOpenChange={(open) => !open && setMemberToRemove(null)}>
                <DialogContent>
                    <DialogHeader>
                        <DialogTitle>Remove team member</DialogTitle>
                        <DialogDescription>
                            Are you sure you want to remove <strong>{memberToRemove?.name}</strong> from this team?
                        </DialogDescription>
                    </DialogHeader>

                    <DialogFooter className="gap-2">
                        <DialogClose asChild>
                            <Button variant="secondary" className="min-h-11">
                                Cancel
                            </Button>
                        </DialogClose>
                        <Button
                            data-test="remove-member-confirm"
                            variant="destructive"
                            className="min-h-11"
                            disabled={removingMember}
                            onClick={handleRemoveMember}
                        >
                            {removingMember && <Spinner />}
                            Remove member
                        </Button>
                    </DialogFooter>
                </DialogContent>
            </Dialog>

            <Dialog open={invitationToCancel !== null} onOpenChange={(open) => !open && setInvitationToCancel(null)}>
                <DialogContent>
                    <DialogHeader>
                        <DialogTitle>Cancel invitation</DialogTitle>
                        <DialogDescription>
                            Are you sure you want to cancel the invitation for{' '}
                            <strong>{invitationToCancel?.email}</strong>?
                        </DialogDescription>
                    </DialogHeader>

                    <DialogFooter className="gap-2">
                        <DialogClose asChild>
                            <Button variant="secondary" className="min-h-11">
                                Keep invitation
                            </Button>
                        </DialogClose>
                        <Button
                            data-test="cancel-invitation-confirm"
                            variant="destructive"
                            className="min-h-11"
                            disabled={cancellingInvitation}
                            onClick={handleCancelInvitation}
                        >
                            {cancellingInvitation && <Spinner />}
                            Cancel invitation
                        </Button>
                    </DialogFooter>
                </DialogContent>
            </Dialog>

            {permissions.canDeleteTeam && !team.isPersonal && (
                <DeleteTeamDialog team={team} open={deleteDialogOpen} onOpenChange={setDeleteDialogOpen} />
            )}
        </div>
    );
}

TeamsEdit.layout = (props: { team: Team }) => ({
    breadcrumbs: [
        {
            title: 'Teams',
            href: teamRoutes.index(),
        },
        {
            title: props.team.name,
            href: teamRoutes.edit(props.team.slug),
        },
    ],
});
