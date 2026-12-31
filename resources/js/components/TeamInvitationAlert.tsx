import { Info } from 'lucide-react';
import { Alert, AlertDescription } from '@/components/ui/alert';
import type { TeamInvitationContext } from '@/types';

export function TeamInvitationAlert({
    invitation,
    action,
}: {
    invitation: TeamInvitationContext;
    action: 'Log in' | 'Register';
}) {
    return (
        <div data-test="team-invitation-alert">
            <Alert className="border-blue-200 bg-blue-50 text-blue-900 dark:border-blue-900/50 dark:bg-blue-950/50 dark:text-blue-100 [&>svg]:text-blue-600 dark:[&>svg]:text-blue-400">
                <Info aria-hidden="true" />
                <AlertDescription className="text-blue-900 dark:text-blue-100">
                    {action} to join the &ldquo;{invitation.teamName}&rdquo; team.
                </AlertDescription>
            </Alert>
        </div>
    );
}
