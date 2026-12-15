import { ExpandMore } from '@mui/icons-material';
import { router, usePoll } from '@inertiajs/react';
import { Box, Button, Typography } from '@mui/material';
import { useMemo, useState } from 'react';
import { Gradient } from '@/components/Background/Background.types';
import { FilterSelectDrawer } from '@/features/leaderboard/FilterSelectDrawer';
import { ALL_GROUPS_LABEL } from '@/features/leaderboard/leaderboard.constants';
import { styles } from '@/features/leaderboard/LeaderboardPage.styles';
import { NoResults } from '@/features/leaderboard/NoResults';
import { PlayerRow } from '@/features/leaderboard/PlayerRow';
import { routes } from '@/routes';
import type { LeaderboardPageProps } from '@/types/leaderboard.types';

const LEADERBOARD_POLL_INTERVAL_MS = 15_000;

export default function LeaderboardPage({ groups, selectedGroupId, players, hasResults }: LeaderboardPageProps) {
    const [isGroupMenuOpen, setIsGroupMenuOpen] = useState(false);
    usePoll(LEADERBOARD_POLL_INTERVAL_MS, { only: ['players', 'hasResults'] });

    const selectedGroupName = useMemo(
        () => groups.find(({ id }) => id === selectedGroupId)?.name ?? ALL_GROUPS_LABEL,
        [groups, selectedGroupId],
    );

    const selectGroup = (groupId: number | null) => {
        setIsGroupMenuOpen(false);
        router.get(routes.leaderboard, groupId === null ? {} : { group: groupId }, {
            preserveState: true,
            preserveScroll: true,
            only: ['selectedGroupId', 'players', 'hasResults'],
        });
    };

    return (
        <>
            <Box sx={styles.container}>
                <Box sx={styles.topBar}>
                    <Button variant="text" sx={styles.groupSelectionButton} onClick={() => setIsGroupMenuOpen(true)}>
                        <Typography variant="body1" sx={styles.buttonText}>
                            {selectedGroupName}
                        </Typography>
                        <ExpandMore />
                    </Button>
                </Box>
                {hasResults ? (
                    <Box sx={styles.playerList}>
                        {players.map((player) => (
                            <PlayerRow key={player.username} {...player} />
                        ))}
                    </Box>
                ) : (
                    <NoResults />
                )}
            </Box>
            <FilterSelectDrawer
                isOpen={isGroupMenuOpen}
                groups={groups}
                selectedGroupId={selectedGroupId}
                onSelect={selectGroup}
                onClose={() => setIsGroupMenuOpen(false)}
            />
        </>
    );
}

LeaderboardPage.layout = { gradient: Gradient.GRADIENT_2 };
