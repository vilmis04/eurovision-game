import type { SxProps, Theme } from '@mui/material';

export const styles = {
    icon: {
        fontSize: '1rem',
        marginRight: '0.25rem',
    },
    errorContainer: {
        minHeight: '1rem',
        display: 'flex',
        alignItems: 'center',
        color: 'error.main',
        fontSize: '0.75rem',
    },
    container: {
        display: 'flex',
        gap: '0.5rem',
        flexDirection: 'column',
        alignItems: 'start',
    },
    label: {
        color: 'white',
    },
} satisfies Record<string, SxProps<Theme>>;
