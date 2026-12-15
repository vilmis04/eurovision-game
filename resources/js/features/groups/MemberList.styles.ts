import type { SxProps, Theme } from '@mui/material';

export const styles = {
    groupMembers: {
        overflow: 'scroll',
        height: '100%',
        padding: '0rem 1.5rem',
    },
    title: {
        fontSize: '1.5rem',
        fontWeight: 'medium',
        padding: '2.5rem 0',
        maxWidth: '100%',
        textOverflow: 'ellipsis',
        overflow: 'hidden',
        whiteSpace: 'nowrap',
    },
    memberRow: {
        borderTop: '1px solid',
        borderTopColor: 'divider',
        '&:last-child': {
            borderBottom: '1px solid',
            borderBottomColor: 'divider',
        },
    },
    memberName: {
        fontSize: '1rem',
        padding: '1rem 0',
    },
} satisfies Record<string, SxProps<Theme>>;
