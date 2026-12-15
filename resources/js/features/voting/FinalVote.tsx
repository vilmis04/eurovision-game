import { ExpandMore } from '@mui/icons-material';
import { Box, Button, Typography } from '@mui/material';
import { styles } from './FinalVote.styles';

interface FinalVoteProps {
    finalPlace: number | null;
    isVotingActive: boolean;
    onOpen: () => void;
}

export const FinalVote = ({ finalPlace, isVotingActive, onOpen }: FinalVoteProps) => (
    <Box>
        <Typography variant="body1" sx={styles.message}>
            Select place
        </Typography>
        <Button
            variant="contained"
            sx={[styles.button, !isVotingActive && styles.disabledButton]}
            onClick={onOpen}
            disabled={!isVotingActive}
        >
            <Typography variant="body1">{finalPlace ?? ''}</Typography>
            {isVotingActive && <ExpandMore />}
        </Button>
    </Box>
);
