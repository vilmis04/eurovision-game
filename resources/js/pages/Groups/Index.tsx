import { Add as AddIcon } from '@mui/icons-material';
import { usePoll } from '@inertiajs/react';
import { Box, Button, Typography } from '@mui/material';
import { useState } from 'react';
import { CreateGroupDialog } from '@/features/groups/CreateGroupDialog';
import { GroupRow } from '@/features/groups/GroupRow';
import { styles } from '@/features/groups/GroupsPage.styles';
import type { GroupsPageProps } from '@/types/groups.types';

const GROUPS_POLL_INTERVAL_MS = 60_000;

export default function GroupsPage({ groups }: GroupsPageProps) {
    const [isDialogOpen, setIsDialogOpen] = useState(false);
    usePoll(GROUPS_POLL_INTERVAL_MS);

    return (
        <>
            <Box sx={styles.container}>
                <Typography variant="h1" sx={styles.title}>
                    Your Groups
                </Typography>
                <Typography variant="h2" sx={styles.subtitle}>
                    {groups.length > 0
                        ? 'Create and manage groups'
                        : 'Create your first group to get the party started!'}
                </Typography>
                <Box component="fieldset" sx={styles.groupList}>
                    <Box component="legend" sx={styles.visuallyHidden}>
                        Group list
                    </Box>
                    {groups.map(({ id, name, memberCount }) => (
                        <GroupRow key={id} groupId={id} name={name} memberCount={memberCount} />
                    ))}
                </Box>
                <Button fullWidth startIcon={<AddIcon />} sx={styles.addButton} onClick={() => setIsDialogOpen(true)}>
                    Create a Group
                </Button>
            </Box>
            <CreateGroupDialog isOpen={isDialogOpen} onClose={() => setIsDialogOpen(false)} />
        </>
    );
}
