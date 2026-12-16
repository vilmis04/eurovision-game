import type { SxProps, Theme } from '@mui/material';

export const styles = {
    container: {
        display: 'flex',
        justifyContent: 'space-between',
        alignItems: 'center',
        borderBottom: '1px solid',
        borderColor: 'divider',
    },
    position: {
        fontWeight: 'medium',
        minWidth: '1.5rem',
    },
    textContainer: {
        display: 'flex',
        flexDirection: 'column',
        width: '100%',
        padding: '1rem',
    },
    username: {
        fontWeight: 'medium',
    },
    points: {
        fontWeight: 'light',
    },
    medal: {
        '& svg': {
            width: '2.5rem',
            height: '2.5rem',
        },
    },
} satisfies Record<string, SxProps<Theme>>;
