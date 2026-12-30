import { Head, Link, router, usePage } from '@inertiajs/react';
import { ArrowRight, Compass, Mail, Settings, ShieldCheck, Users } from 'lucide-react';
import { useState } from 'react';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Spinner } from '@/components/ui/spinner';
import {
    dashboardUrl,
    home,
    invitationRoutes,
    marketplaceRoutes,
    publisherRoutes,
    settingsRoutes,
    teamRoutes,
} from '@/lib/routes';
import type { DashboardInvitation, Team } from '@/types';

export type DashboardProps = {
    pendingInvitations: DashboardInvitation[];
};

export default function Dashboard({ pendingInvitations }: DashboardProps) {
    const page = usePage();
    const currentTeam = page.props.currentTeam ?? null;
    const [processingCode, setProcessingCode] = useState<string | null>(null);

    const acceptInvitation = (invitation: DashboardInvitation) => {
        router.post(
            invitationRoutes.accept(invitation.code),
            {},
            {
                preserveScroll: true,
                onStart: () => setProcessingCode(invitation.code),
                onFinish: () => setProcessingCode(null),
            },
        );
    };

    const declineInvitation = (invitation: DashboardInvitation) => {
        router.delete(invitationRoutes.decline(invitation.code), {
            preserveScroll: true,
            onStart: () => setProcessingCode(invitation.code),
            onFinish: () => setProcessingCode(null),
        });
    };

    return (
        <>
            <Head title="Dashboard" />

            <div className="flex flex-1 flex-col gap-6 p-4 md:p-6">
                <section aria-labelledby="dashboard-heading" className="space-y-3">
                    <div className="flex flex-wrap items-center gap-3">
                        <h1 id="dashboard-heading" className="text-2xl font-semibold tracking-tight">
                            {currentTeam ? currentTeam.name : 'Dashboard'}
                        </h1>
                        {currentTeam && (
                            <div className="flex flex-wrap items-center gap-2">
                                <Badge variant="secondary">{currentTeam.isPersonal ? 'Personal team' : 'Team'}</Badge>
                                {currentTeam.roleLabel && <Badge variant="outline">{currentTeam.roleLabel}</Badge>}
                            </div>
                        )}
                    </div>
                    <p className="max-w-2xl text-sm text-muted-foreground">
                        Team membership manages workspace collaboration only. Marketplace listing ownership and
                        publisher display-name approvals are authorized separately from team roles.
                    </p>
                </section>

                {pendingInvitations.length > 0 && (
                    <section
                        aria-labelledby="pending-invitations-heading"
                        data-test="pending-invitations"
                        className="space-y-4 rounded-xl border border-courtyard-line bg-card p-5"
                    >
                        <div className="flex items-start gap-3">
                            <div className="flex size-10 shrink-0 items-center justify-center rounded-lg bg-muted text-courtyard-jade dark:text-emerald-400">
                                <Mail className="size-5" aria-hidden="true" />
                            </div>
                            <div className="space-y-1">
                                <h2 id="pending-invitations-heading" className="text-base font-semibold">
                                    Pending team invitations
                                </h2>
                                <p className="text-sm text-muted-foreground">
                                    Accept or decline the teams you have been invited to join.
                                </p>
                            </div>
                        </div>

                        <div className="grid gap-3 md:grid-cols-2">
                            {pendingInvitations.map((invitation) => {
                                const busy = processingCode === invitation.code;
                                return (
                                    <div
                                        key={invitation.code}
                                        data-test="pending-invitation-row"
                                        className="flex flex-col justify-between gap-4 rounded-lg border p-4"
                                    >
                                        <div className="min-w-0 space-y-1">
                                            <p className="truncate font-medium">{invitation.team.name}</p>
                                            <p className="text-sm text-muted-foreground">
                                                {invitation.inviterName} invited you to join this team.
                                            </p>
                                        </div>

                                        <div className="flex flex-wrap justify-end gap-2">
                                            <Button
                                                variant="secondary"
                                                className="min-h-11"
                                                data-test="pending-invitation-decline"
                                                disabled={busy}
                                                onClick={() => declineInvitation(invitation)}
                                            >
                                                Decline
                                            </Button>
                                            <Button
                                                className="min-h-11"
                                                data-test="pending-invitation-accept"
                                                disabled={busy}
                                                onClick={() => acceptInvitation(invitation)}
                                            >
                                                {busy && <Spinner />}
                                                Accept
                                            </Button>
                                        </div>
                                    </div>
                                );
                            })}
                        </div>
                    </section>
                )}

                <section aria-label="Workspace shortcuts" className="grid gap-4 md:grid-cols-3">
                    <Card className="flex flex-col">
                        <CardHeader>
                            <CardTitle className="flex items-center gap-2 text-base">
                                <Users
                                    className="size-4 text-courtyard-jade dark:text-emerald-400"
                                    aria-hidden="true"
                                />
                                Teams
                            </CardTitle>
                            <CardDescription>
                                Switch workspaces, create a shared team, or manage members and invitations.
                            </CardDescription>
                        </CardHeader>
                        <CardContent className="mt-auto flex flex-col gap-2">
                            {currentTeam && (
                                <Button variant="outline" className="min-h-11 justify-between" asChild>
                                    <Link href={teamRoutes.edit(currentTeam.slug)}>
                                        <span className="truncate">Manage {currentTeam.name}</span>
                                        <ArrowRight aria-hidden="true" />
                                    </Link>
                                </Button>
                            )}
                            <Button variant="ghost" className="min-h-11 justify-between" asChild>
                                <Link href={teamRoutes.index()}>
                                    <span>View all teams</span>
                                    <ArrowRight aria-hidden="true" />
                                </Link>
                            </Button>
                        </CardContent>
                    </Card>

                    <Card className="flex flex-col">
                        <CardHeader>
                            <CardTitle className="flex items-center gap-2 text-base">
                                <Settings
                                    className="size-4 text-courtyard-jade dark:text-emerald-400"
                                    aria-hidden="true"
                                />
                                Account settings
                            </CardTitle>
                            <CardDescription>
                                Update your profile details, password, two-factor authentication, and theme.
                            </CardDescription>
                        </CardHeader>
                        <CardContent className="mt-auto flex flex-col gap-2">
                            <Button variant="outline" className="min-h-11 justify-between" asChild>
                                <Link href={settingsRoutes.profile()}>
                                    <span>Profile settings</span>
                                    <ArrowRight aria-hidden="true" />
                                </Link>
                            </Button>
                            <Button variant="ghost" className="min-h-11 justify-between" asChild>
                                <Link href={settingsRoutes.security()}>
                                    <span className="inline-flex items-center gap-2">
                                        <ShieldCheck className="size-4" aria-hidden="true" />
                                        Security &amp; 2FA
                                    </span>
                                    <ArrowRight aria-hidden="true" />
                                </Link>
                            </Button>
                        </CardContent>
                    </Card>

                    <Card className="flex flex-col">
                        <CardHeader>
                            <CardTitle className="flex items-center gap-2 text-base">
                                <Compass
                                    className="size-4 text-courtyard-jade dark:text-emerald-400"
                                    aria-hidden="true"
                                />
                                Marketplace
                            </CardTitle>
                            <CardDescription>
                                Explore public house and land listings or check your publisher display name.
                            </CardDescription>
                        </CardHeader>
                        <CardContent className="mt-auto flex flex-col gap-2">
                            <Button variant="outline" className="min-h-11 justify-between" asChild>
                                <Link href={marketplaceRoutes.index()}>
                                    <span>Browse spaces</span>
                                    <ArrowRight aria-hidden="true" />
                                </Link>
                            </Button>
                            <Button variant="ghost" className="min-h-11 justify-between" asChild>
                                <Link href={publisherRoutes.displayName()}>
                                    <span>Publisher display name</span>
                                    <ArrowRight aria-hidden="true" />
                                </Link>
                            </Button>
                        </CardContent>
                    </Card>
                </section>
            </div>
        </>
    );
}

Dashboard.layout = (props: { currentTeam?: Team | null }) => ({
    breadcrumbs: [
        {
            title: 'Dashboard',
            href: props.currentTeam ? dashboardUrl(props.currentTeam.slug) : home(),
        },
    ],
});
