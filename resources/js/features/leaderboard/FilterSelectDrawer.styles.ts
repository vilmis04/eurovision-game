import type { SxProps, Theme } from '@mui/material';

export const styles = {
    groupMenu: {
        backgroundColor: 'primary.dark',
        padding: '0.25rem 0 0.5rem',
    },
    groupMenuInstruction: {
        borderBottom: '1px solid',
        borderColor: 'divider',
        padding: '1rem 1.5rem',
    },
    groupMenuItem: {
        padding: '1rem 1.5rem',
        fontWeight: 'light',
    },
    activeGroupMenuItem: {
        fontWeight: 'bold',
    },
} satisfies Record<string, SxProps<Theme>>;
