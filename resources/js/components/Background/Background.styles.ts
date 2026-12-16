import type { SxProps, Theme } from '@mui/material';
import { Gradient } from './Background.types';

export const styles = {
    container: {
        position: 'fixed',
        bottom: 0,
        top: 0,
        left: 0,
        right: 0,
        minHeight: '100vh',
    },
} satisfies Record<string, SxProps<Theme>>;

export const gradientStyles = {
    [Gradient.GRADIENT_1]: {
        background: 'radial-gradient(712.09% 126.21% at 96.15% -21%, #6A0030 0%, #350066 100%)',
    },
    [Gradient.SOLID_1]: {
        background: '#3A0069',
    },
    [Gradient.GRADIENT_2]: {
        background: 'radial-gradient(343.3% 107.35% at 94.1% -7.35%, #2A1D18 0%, #2F223C 17.5%, #3A0069 100%)',
    },
} satisfies Record<Gradient, SxProps<Theme>>;
