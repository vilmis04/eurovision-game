import type { SxProps, Theme } from '@mui/material';

export const styles = {
    container: {
        backgroundColor: 'primary.dark',
    },
    message: {
        borderBottom: '1px solid',
        borderColor: 'divider',
        padding: '1rem 1.5rem',
    },
    listItem: {
        padding: '1rem 1.5rem',
        fontWeight: 'light',
    },
    activeListItem: {
        fontWeight: 'bold',
    },
} satisfies Record<string, SxProps<Theme>>;
