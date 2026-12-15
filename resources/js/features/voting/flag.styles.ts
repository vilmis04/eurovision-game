import type { SxProps, Theme } from '@mui/material';

export const flagStyle = {
    border: '1px solid white',
    objectFit: 'cover',
    borderRadius: '50%',
    width: '40px',
    height: '40px',
} satisfies SxProps<Theme>;

export const getFlagUrl = (code: string) => `/flags/${code}.svg`;
