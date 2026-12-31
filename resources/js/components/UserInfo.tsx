import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar';
import { getInitials } from '@/hooks/useInitials';
import type { Team, User } from '@/types';

export type UserInfoProps = {
    user: User;
    showEmail?: boolean;
    team?: Team | null;
};

export function UserInfo({ user, showEmail = false, team = null }: UserInfoProps) {
    const showAvatar = Boolean(user.avatar && user.avatar !== '');

    return (
        <>
            <Avatar className="size-8 overflow-hidden rounded-lg">
                {showAvatar && <AvatarImage src={user.avatar ?? undefined} alt={user.name} />}
                <AvatarFallback className="rounded-lg text-foreground">{getInitials(user.name)}</AvatarFallback>
            </Avatar>

            <div className="grid flex-1 text-left text-sm leading-tight">
                <span className="truncate font-medium">{user.name}</span>
                {team ? (
                    <span className="truncate text-xs text-muted-foreground">{team.name}</span>
                ) : (
                    showEmail && <span className="truncate text-xs text-muted-foreground">{user.email}</span>
                )}
            </div>
        </>
    );
}
