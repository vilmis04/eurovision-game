import { Background } from '@/components/Background/Background';
import type { LayoutProps } from './layouts.types';

const contentStyle = {
    height: '100%',
    overflowY: 'auto',
};

export const AuthLayout = ({ gradient, children }: LayoutProps) => (
    <Background gradient={gradient} sx={contentStyle}>
        {children}
    </Background>
);
