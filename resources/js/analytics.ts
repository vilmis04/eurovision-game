import { router } from '@inertiajs/react';

const DEFAULT_POSTHOG_HOST = 'https://eu.i.posthog.com';

/** PostHog loads only when a key was compiled in, so builds without one ship no tracking code. */
export const initAnalytics = async () => {
    const key: unknown = import.meta.env.VITE_POSTHOG_KEY;
    if (typeof key !== 'string' || key === '') {
        return;
    }

    const host: unknown = import.meta.env.VITE_POSTHOG_HOST;
    const { default: posthog } = await import('posthog-js');
    // Inertia visits don't reload the page, so page views are sent on each navigation instead.
    posthog.init(key, {
        api_host: typeof host === 'string' && host !== '' ? host : DEFAULT_POSTHOG_HOST,
        capture_pageview: false,
    });

    let lastCapturedUrl = window.location.href;
    posthog.capture('$pageview');

    router.on('navigate', () => {
        // Polls and partial reloads can fire navigate without changing the URL.
        if (window.location.href === lastCapturedUrl) {
            return;
        }

        lastCapturedUrl = window.location.href;
        posthog.capture('$pageview');
    });
};
