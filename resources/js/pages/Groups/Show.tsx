import { router } from '@inertiajs/react';
import { Box } from '@mui/material';
import { useRef, useState } from 'react';
import { Gradient } from '@/components/Background/Background.types';
import { ContextMenu } from '@/features/groups/ContextMenu';
import { DeleteDialog } from '@/features/groups/DeleteDialog';
import { styles } from '@/features/groups/GroupPage.styles';
import { InviteButton } from '@/features/groups/InviteButton';
import { MemberList } from '@/features/groups/MemberList';
import { Navbar } from '@/features/groups/Navbar';
import { useCopyInviteLink } from '@/features/groups/useCopyInviteLink';
import { useIntersectionObserver } from '@/features/groups/useIntersectionObserver';
import { routes } from '@/routes';
import type { GroupPageProps } from '@/types/groups.types';

const TITLE_FADE_START = 0.4;
const TITLE_FADE_RANGE = 0.2;

export default function GroupPage({ group, members, isOwner, inviteUrl }: GroupPageProps) {
    const [isContextMenuOpen, setIsContextMenuOpen] = useState(false);
    const [isDeleteDialogOpen, setIsDeleteDialogOpen] = useState(false);
    const [isDeleting, setIsDeleting] = useState(false);
    const [navbarTitleOpacity, setNavbarTitleOpacity] = useState(0);
    const titleRef = useRef<HTMLHeadingElement>(null);
    const copyInviteLink = useCopyInviteLink();

    // The navbar shows the group's name as the large title scrolls away.
    useIntersectionObserver({
        onIntersect: ({ intersectionRatio }) => {
            const opacity = 1 - (intersectionRatio - TITLE_FADE_START) / TITLE_FADE_RANGE;
            setNavbarTitleOpacity(Math.min(opacity, 1));
        },
        getObservedElements: () => (titleRef.current ? [titleRef.current] : []),
        threshold: { min: TITLE_FADE_START, max: TITLE_FADE_START + TITLE_FADE_RANGE },
    });

    const deleteGroup = () => {
        router.delete(routes.group(group.id), {
            onStart: () => setIsDeleting(true),
            onFinish: () => setIsDeleting(false),
        });
    };
    const copyLink = inviteUrl === null ? undefined : () => void copyInviteLink(inviteUrl);

    return (
        <>
            <Box sx={styles.container}>
                <Navbar
                    groupName={group.name}
                    titleOpacity={navbarTitleOpacity}
                    onOpenMenu={() => setIsContextMenuOpen(true)}
                />
                <MemberList groupName={group.name} members={members} titleRef={titleRef} />
                {copyLink && <InviteButton onCopyLink={copyLink} />}
            </Box>
            <ContextMenu
                isOpen={isContextMenuOpen}
                onCopyLink={copyLink}
                onDeleteGroup={isOwner ? () => setIsDeleteDialogOpen(true) : undefined}
                onClose={() => setIsContextMenuOpen(false)}
            />
            <DeleteDialog
                isOpen={isDeleteDialogOpen}
                isDeleting={isDeleting}
                onDelete={deleteGroup}
                onClose={() => setIsDeleteDialogOpen(false)}
            />
        </>
    );
}

GroupPage.layout = { gradient: Gradient.GRADIENT_2 };
