import type { SxProps, Theme } from '@mui/material';

export const styles = {
    container: {
        display: 'flex',
        flexDirection: 'column',
        height: '100%',
    },
    topBar: {
        paddingX: '1.5rem',
        minHeight: '4.5rem',
        height: '4.5rem',
        display: 'flex',
        alignItems: 'center',
        borderBottom: '1px solid',
        borderBottomColor: 'divider',
    },
    groupSelectionButton: {
        '& .MuiTypography-root': {
            color: 'common.white',
        },
        color: 'common.white',
    },
    buttonText: {
        paddingRight: '0.5rem',
        fontWeight: 'light',
    },
    playerList: {
        padding: '0.75rem 1.5rem',
        height: '100%',
        overflow: 'scroll',
    },
} satisfies Record<string, SxProps<Theme>>;
