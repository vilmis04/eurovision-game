import type { SxProps, Theme } from '@mui/material';

export const styles = {
    message: {
        fontSize: '0.75rem',
        textWrap: 'nowrap',
    },
    button: {
        display: 'flex',
        justifyContent: 'space-between',
        width: '100%',
        padding: '0.25rem 0.5rem',
        backgroundColor: 'common.white',
        minHeight: '2rem',
        '&:hover': {
            backgroundColor: 'common.white',
        },
    },
    disabledButton: {
        justifyContent: 'center',
    },
} satisfies Record<string, SxProps<Theme>>;
