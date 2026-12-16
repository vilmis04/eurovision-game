import type { SxProps, Theme } from '@mui/material';

export const styles = {
    icon: {
        color: 'common.white',
        height: '34px',
        width: '34px',
    },
    notClickable: {
        color: 'secondary.dark',
    },
    label: {
        fontSize: '0.75rem',
        fontWeight: 'light',
        textWrap: 'nowrap',
    },
    iconWrapper: {
        marginX: 0,
    },
} satisfies Record<string, SxProps<Theme>>;
