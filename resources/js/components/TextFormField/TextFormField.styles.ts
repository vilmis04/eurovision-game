import type { SxProps, Theme } from '@mui/material';

export const styles = {
    label: {
        color: 'common.white',
        fontWeight: 'light',
        '&.Mui-focused': {
            color: 'common.white',
            fontWeight: 'regular',
        },
    },
    input: {
        color: 'common.white',
        borderBottom: '1px solid',
        borderColor: 'common.white',
        borderRadius: '0',
        '&::before': {
            borderBottom: 'unset',
        },
    },
    icon: {
        fontSize: '1rem',
        marginRight: '0.25rem',
    },
    errorContainer: {
        minHeight: '2rem',
        display: 'flex',
        alignItems: 'start',
        color: 'error.main',
    },
} satisfies Record<string, SxProps<Theme>>;
