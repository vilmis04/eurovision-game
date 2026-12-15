import type { SxProps, Theme } from '@mui/material';

export const styles = {
    container: {
        padding: '2.5rem 1.5rem',
    },
    title: {
        fontSize: '1.5rem',
        fontWeight: 'medium',
        paddingBottom: '0.5rem',
    },
    subtitle: {
        fontSize: '1rem',
        fontWeight: 'light',
        marginBottom: '2.5rem',
    },
    addButton: {
        fontSize: '1rem',
        fontWeight: 'normal',
        background: 'transparent',
        border: '1px dashed',
        borderColor: 'common.white',
        padding: '1rem',
        color: 'common.white',
        height: '3.75rem',
    },
    groupList: {
        border: 'none',
        padding: '0',
        margin: '0',
    },
    visuallyHidden: {
        height: 0,
        overflow: 'hidden',
    },
} satisfies Record<string, SxProps<Theme>>;
