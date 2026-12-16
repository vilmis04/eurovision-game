import type { SxProps, Theme } from '@mui/material';

export const styles = {
    menu: {
        backgroundColor: 'primary.dark',
    },
    row: {
        display: 'flex',
        gap: '1rem',
        padding: '1rem 1.25rem',
        fontWeight: 'light',
    },
} satisfies Record<string, SxProps<Theme>>;
