import { CheckCircle, RadioButtonUnchecked } from '@mui/icons-material';
import { Box, FormControlLabel, Typography } from '@mui/material';
import { styles } from './SemiVote.styles';

interface SemiVoteProps {
    isPicked: boolean;
    isClickable: boolean;
    onToggle: () => void;
}

export const SemiVote = ({ isPicked, isClickable, onToggle }: SemiVoteProps) => {
    const iconStyle = [styles.icon, !isClickable && styles.notClickable];
    const toggleIfClickable = () => {
        if (isClickable) {
            onToggle();
        }
    };

    return (
        <Box onClick={toggleIfClickable}>
            <FormControlLabel
                sx={styles.iconWrapper}
                control={
                    <Box role="checkbox" aria-checked={isPicked} aria-disabled={!isClickable}>
                        {isPicked ? <CheckCircle sx={iconStyle} /> : <RadioButtonUnchecked sx={iconStyle} />}
                    </Box>
                }
                label={
                    <Typography variant="body2" sx={[styles.label, !isClickable && styles.notClickable]}>
                        Top 10
                    </Typography>
                }
                labelPlacement="bottom"
            />
        </Box>
    );
};
