import type { SxProps, Theme } from '@mui/material';

export const styles = {
    topRow: {
        display: 'flex',
        justifyContent: 'space-between',
        alignItems: 'center',
        height: '4.5rem',
        paddingX: '1.5rem',
    },
    mediumText: {
        fontWeight: 'medium',
    },
    bottomRow: {
        borderTop: '1px solid',
        borderBottom: '1px solid',
        borderColor: 'divider',
        display: 'flex',
        justifyContent: 'space-between',
        alignItems: 'center',
        padding: '0 1.5rem',
    },
    lightText: {
        fontWeight: 'light',
    },
    button: {
        color: 'common.white',
        fontWeight: 'light',
        fontSize: '1rem',
        paddingX: 0,
    },
    timer: {
        display: 'flex',
        justifyContent: 'space-between',
    },
    timeMessage: {
        fontWeight: 'light',
    },
    runningTimer: {
        gap: '0.5rem',
    },
    time: {
        display: 'flex',
    },
    digit: {
        textAlign: 'center',
        width: '0.75rem',
        fontWeight: 'medium',
    },
} satisfies Record<string, SxProps<Theme>>;
