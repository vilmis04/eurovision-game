import type { PropsWithChildren } from 'react';
import type { Gradient } from '@/components/Background/Background.types';

export interface LayoutProps extends PropsWithChildren {
    gradient?: Gradient;
}
