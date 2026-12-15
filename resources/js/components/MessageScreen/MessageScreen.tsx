import { Box, Typography } from '@mui/material';
import type { ReactNode } from 'react';
import { styles } from './MessageScreen.styles';

interface MessageScreenProps {
    title: string;
    message: string;
    action: ReactNode;
}

export const MessageScreen = ({ title, message, action }: MessageScreenProps) => (
    <Box sx={styles.container}>
        <Typography variant="h1" sx={styles.title}>
            {title}
        </Typography>
        <Typography variant="body1" sx={styles.infoText}>
            {message}
        </Typography>
        {action}
    </Box>
);
