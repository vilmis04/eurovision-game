import { ErrorOutline } from '@mui/icons-material';
import { Box, Button, Typography } from '@mui/material';
import type { ReactNode } from 'react';
import { Spinner } from '../Spinner/Spinner';
import { styles } from './SubmitButton.styles';

interface SubmitButtonProps {
    isLoading: boolean;
    isDisabled?: boolean;
    errorMessage?: string;
    children: ReactNode;
}

export const SubmitButton = ({ isLoading, isDisabled = false, errorMessage, children }: SubmitButtonProps) => (
    <Box sx={styles.container}>
        <Box component="span" sx={styles.errorContainer}>
            {errorMessage && (
                <>
                    <ErrorOutline sx={styles.icon} />
                    {errorMessage}
                </>
            )}
        </Box>
        <Button type="submit" variant="contained" disabled={isDisabled || isLoading} fullWidth>
            <Spinner color="secondary" isLoading={isLoading} size={24}>
                <Typography variant="body1" sx={styles.label}>
                    {children}
                </Typography>
            </Spinner>
        </Button>
    </Box>
);
