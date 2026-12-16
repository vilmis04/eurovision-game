import { Box, CircularProgress, type CircularProgressProps } from '@mui/material';
import type { ReactNode } from 'react';

interface SpinnerProps extends CircularProgressProps {
    isLoading: boolean;
    children: ReactNode;
}

const spinnerStyle = {
    display: 'flex',
    justifyContent: 'center',
    alignItems: 'center',
    height: '100%',
};

export const Spinner = ({ isLoading, children, ...circularProgressProps }: SpinnerProps) => {
    if (!isLoading) {
        return children;
    }

    return (
        <Box sx={spinnerStyle}>
            <CircularProgress {...circularProgressProps} />
        </Box>
    );
};
