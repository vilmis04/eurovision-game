import type { SxProps, Theme } from '@mui/material';

export const styles = {
    container: {
        padding: '0 1.5rem 0.75rem 1.5rem',
    },
    instructions: {
        fontSize: '0.75rem',
        color: 'secondary.light',
        fontWeight: 'light',
    },
    button: {
        display: 'flex',
        gap: '0.5rem',
        justifyContent: 'center',
        marginBottom: '0.75rem',
        fontWeight: 'regular',
        minHeight: '2.75rem',
    },
    copyIcon: {
        fontSize: '1rem',
    },
} satisfies Record<string, SxProps<Theme>>;
