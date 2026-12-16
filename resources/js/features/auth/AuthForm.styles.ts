import type { SxProps, Theme } from '@mui/material';

export const styles = {
    contentWrapper: {
        width: '100%',
        padding: '4.75rem 1.5rem 1.5rem',
        marginX: 'auto',
        maxWidth: '500px',
    },
    title: {
        fontSize: '1.5rem',
        fontWeight: 'medium',
    },
    linkWrapper: { fontWeight: 'light' },
    link: { color: 'white', fontWeight: 'normal' },
    form: {
        display: 'flex',
        flexDirection: 'column',
        gap: '0.75rem',
        paddingTop: '2.5rem',
    },
} satisfies Record<string, SxProps<Theme>>;
