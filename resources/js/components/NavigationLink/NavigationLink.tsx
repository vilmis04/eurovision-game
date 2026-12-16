import { Link } from '@inertiajs/react';
import { type ComponentPropsWithoutRef, forwardRef } from 'react';

/** MUI 5's `component` prop doesn't type-check with Inertia's `Link` under React 19, so the theme uses this as `LinkComponent`. */
export const NavigationLink = forwardRef<HTMLAnchorElement, ComponentPropsWithoutRef<typeof Link>>(
    function NavigationLink(linkProps, ref) {
        return <Link ref={ref} {...linkProps} />;
    },
);
