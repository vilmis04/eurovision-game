import type { SxProps, Theme } from '@mui/material';

export const styles = {
    noResults: {
        display: 'flex',
        flexDirection: 'column',
        alignItems: 'center',
        justifyContent: 'center',
        height: '100%',
        padding: '1.5rem',
        textAlign: 'center',
    },
    label: {
        fontWeight: 'medium',
        fontSize: '1.25rem',
        paddingBottom: '0.5rem',
    },
    message: {
        fontWeight: 'light',
    },
} satisfies Record<string, SxProps<Theme>>;
