import type { SxProps, Theme } from '@mui/material';

export const styles = {
    navbar: ({ zIndex }: Theme) => ({
        position: 'fixed',
        bottom: 0,
        left: 0,
        right: 0,
        zIndex: zIndex.drawer + 1,
        background: 'transparent',
        borderTop: '1px solid',
        borderTopColor: 'divider',
    }),
    content: ({ breakpoints }: Theme) => ({
        position: 'fixed',
        bottom: 56,
        top: 0,
        left: 0,
        right: 0,
        overflow: 'scroll',
        scrollbarWidth: 'thin',
        overflowX: 'hidden',
        scrollbarColor: 'rgba(150,150,150,0.25) transparent',
        [breakpoints.up('sm')]: {
            marginX: 'auto',
            width: '100%',
            maxWidth: '500px',
        },
    }),
    tab: {
        color: 'primary.light',
        fontWeight: 'light',
    },
    activeTab: {
        fontWeight: 'bold',
        '&&': {
            color: 'primary.light',
        },
        '&&& .MuiBottomNavigationAction-label.Mui-selected': {
            fontSize: '0.75rem',
        },
    },
} satisfies Record<string, SxProps<Theme>>;
