import type { SxProps, Theme } from '@mui/material';

export const styles = {
    container: {
        display: 'flex',
        flexDirection: 'column',
        justifyContent: 'space-between',
        height: '100%',
    },
} satisfies Record<string, SxProps<Theme>>;
