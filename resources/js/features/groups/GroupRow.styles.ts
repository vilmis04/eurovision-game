import type { SxProps, Theme } from '@mui/material';

export const styles = {
    title: {
        fontSize: '1rem',
        color: 'primary.contrastText',
        maxWidth: '100%',
        textOverflow: 'ellipsis',
        overflow: 'hidden',
        whiteSpace: 'nowrap',
    },
    subtitle: {
        fontSize: '0.75rem',
        fontWeight: 'light',
        color: 'primary.contrastText',
    },
    container: {
        backgroundColor: 'common.white',
        padding: '0.5rem 1rem',
        marginBottom: '1rem',
        borderRadius: '0.25rem',
        display: 'flex',
        flexDirection: 'column',
        alignItems: 'start',
        width: '100%',
        height: '3.75rem',
    },
} satisfies Record<string, SxProps<Theme>>;
