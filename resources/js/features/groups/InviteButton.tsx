import { ContentCopy } from '@mui/icons-material';
import { Box, Button, Typography } from '@mui/material';
import { styles } from './InviteButton.styles';

interface InviteButtonProps {
    onCopyLink: () => void;
}

export const InviteButton = ({ onCopyLink }: InviteButtonProps) => (
    <Box sx={styles.container}>
        <Button fullWidth sx={styles.button} onClick={onCopyLink} variant="contained">
            <ContentCopy sx={styles.copyIcon} />
            Copy invite link
        </Button>
        <Typography variant="body1" sx={styles.instructions}>
            Copy invite link and share it with your friends so they can join this group.
        </Typography>
    </Box>
);
