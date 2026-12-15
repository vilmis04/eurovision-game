import { ExpandMore } from '@mui/icons-material';
import { Box, Button, Typography } from '@mui/material';
import { Stage } from '@/types/game.types';
import { styles } from './Topbar.styles';

interface TopbarProps {
    stage: Stage;
    selectedCount: number;
    selectionLimit: number;
    isVotingActive: boolean;
    timeLeft: string;
    onOpenOrderDrawer: () => void;
}

const stageTitles: Record<Stage, string> = {
    [Stage.SEMI_1]: '1st semi-final',
    [Stage.SEMI_2]: '2nd semi-final',
    [Stage.FINAL]: 'Final',
};

const getDeadlineMessage = (isVotingActive: boolean, timeLeft: string) => {
    if (!isVotingActive) {
        return 'Voting closed';
    }

    return timeLeft ? 'Time left ' : '';
};

export const Topbar = ({
    stage,
    selectedCount,
    selectionLimit,
    isVotingActive,
    timeLeft,
    onOpenOrderDrawer,
}: TopbarProps) => {
    const visibleTimeLeft = isVotingActive ? timeLeft : '';

    return (
        <Box>
            <Box sx={styles.topRow}>
                <Typography variant="body1" sx={styles.mediumText}>
                    {stageTitles[stage]}
                </Typography>
                <Box sx={[styles.timer, Boolean(visibleTimeLeft) && styles.runningTimer]}>
                    <Typography variant="body1" sx={styles.timeMessage}>
                        {getDeadlineMessage(isVotingActive, timeLeft)}
                    </Typography>
                    <Typography component="span" variant="body1" sx={[styles.mediumText, styles.time]}>
                        {visibleTimeLeft.split('').map((character, index) => (
                            <Box key={index} sx={[character !== ':' && styles.digit]}>
                                {character}
                            </Box>
                        ))}
                    </Typography>
                </Box>
            </Box>
            <Box sx={styles.bottomRow}>
                <Button variant="text" sx={styles.button} onClick={onOpenOrderDrawer}>
                    Order
                    <ExpandMore />
                </Button>
                <Typography variant="body1" sx={styles.lightText}>
                    {`${selectedCount} / ${selectionLimit} selected`}
                </Typography>
            </Box>
        </Box>
    );
};
