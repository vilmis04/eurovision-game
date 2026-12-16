import type { SxProps, Theme } from '@mui/material';

export const styles = {
    container: {
        display: 'flex',
        flexDirection: 'column',
        justifyContent: 'center',
        alignItems: 'center',
        textAlign: 'center',
        height: '100%',
        padding: '1.5rem',
    },
    title: {
        fontSize: '1.5rem',
        fontWeight: 'medium',
    },
    infoText: {
        padding: '1rem 0 2.25rem',
        fontWeight: 'light',
    },
} satisfies Record<string, SxProps<Theme>>;

export const messageScreenButtonStyle = {
    fontSize: '1rem',
    fontWeight: 'regular',
    padding: '0.5rem 1rem',
} satisfies SxProps<Theme>;
