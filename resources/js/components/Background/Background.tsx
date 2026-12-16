import { Box, type SxProps, type Theme } from '@mui/material';
import type { PropsWithChildren } from 'react';
import { gradientStyles, styles } from './Background.styles';
import { Gradient } from './Background.types';

interface BackgroundProps extends PropsWithChildren {
    gradient?: Gradient;
    sx?: SxProps<Theme>;
}

export const Background = ({ gradient = Gradient.GRADIENT_1, sx = {}, children }: BackgroundProps) => (
    <Box sx={[styles.container, gradientStyles[gradient]]}>
        <Box sx={sx}>{children}</Box>
    </Box>
);
