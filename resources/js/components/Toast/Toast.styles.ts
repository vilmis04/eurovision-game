import type { SxProps, Theme } from '@mui/material';

export const styles = {
    toast: {
        margin: '4.25rem 1rem',
    },
    alert: {
        display: 'flex',
        alignItems: 'center',
        width: '100%',
    },
    message: {
        color: 'black',
        fontSize: '0.75rem',
    },
} satisfies Record<string, SxProps<Theme>>;
