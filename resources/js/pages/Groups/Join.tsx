import { router, usePage } from '@inertiajs/react';
import { Button } from '@mui/material';
import { useState } from 'react';
import { MessageScreen } from '@/components/MessageScreen/MessageScreen';
import { messageScreenButtonStyle } from '@/components/MessageScreen/MessageScreen.styles';
import { Spinner } from '@/components/Spinner/Spinner';
import { routes } from '@/routes';
import type { JoinGroupPageProps } from '@/types/groups.types';

export default function JoinGroupPage({ group, isMember }: JoinGroupPageProps) {
    const { url } = usePage();
    const [isJoining, setIsJoining] = useState(false);

    // The signature covers the query string, so the join posts back to this exact URL.
    const joinGroup = () => {
        router.post(url, {}, { onStart: () => setIsJoining(true), onFinish: () => setIsJoining(false) });
    };

    if (isMember) {
        return (
            <MessageScreen
                title={`You're already in "${group.name}"`}
                message="You're competing with this group's members already."
                action={
                    <Button variant="contained" href={routes.group(group.id)} sx={messageScreenButtonStyle}>
                        Go to group
                    </Button>
                }
            />
        );
    }

    return (
        <MessageScreen
            title={`Join "${group.name}"?`}
            message="To compete with this group's members, join the group."
            action={
                <Button variant="contained" onClick={joinGroup} disabled={isJoining} sx={messageScreenButtonStyle}>
                    <Spinner isLoading={isJoining} size={24} color="secondary">
                        Join Group
                    </Spinner>
                </Button>
            }
        />
    );
}
