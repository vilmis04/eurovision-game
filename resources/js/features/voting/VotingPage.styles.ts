import type { SxProps, Theme } from '@mui/material';

export const styles = {
    notice: {
        padding: '1rem 1.5rem',
        textAlign: 'center',
        color: 'secondary.light',
        fontWeight: 'light',
        fontSize: '0.75rem',
    },
    container: {
        display: 'flex',
        flexDirection: 'column',
        justifyContent: 'space-between',
        height: '100%',
    },
    countries: {
        height: '100%',
        overflow: 'scroll',
    },
} satisfies Record<string, SxProps<Theme>>;
