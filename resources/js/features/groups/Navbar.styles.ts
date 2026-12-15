import type { SxProps, Theme } from '@mui/material';

export const styles = {
    nav: {
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'space-between',
        paddingX: '1.5rem',
        height: '4.5rem',
        minHeight: '4.5rem',
    },
    navDivider: {
        borderBottom: '1px solid',
        borderBottomColor: 'divider',
    },
    iconButton: {
        color: 'common.white',
        padding: 0,
    },
    groupName: {
        width: '100%',
        textOverflow: 'ellipsis',
        overflow: 'hidden',
        whiteSpace: 'nowrap',
        padding: '0 1em',
    },
} satisfies Record<string, SxProps<Theme>>;

export const getGroupNameMotion = (titleOpacity: number) => ({
    opacity: titleOpacity,
    transform: `translateY(${15 * (1 - titleOpacity)}%)`,
});
