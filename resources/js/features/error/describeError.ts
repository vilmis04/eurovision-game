import type { ErrorPageProps } from '@/types/error.types';

interface ErrorDescription {
    title: string;
    message: string;
    canRetry: boolean;
}

// The signed-URL middleware's two messages, which mean the invite link can't be used.
const INVITE_LINK_MESSAGES = new Set(['Invalid signature.', 'This link has expired.']);

const HTTP_FORBIDDEN = 403;
const HTTP_NOT_FOUND = 404;
const HTTP_SERVER_ERROR = 500;

export const describeError = ({ status, message }: ErrorPageProps['error']): ErrorDescription => {
    if (status === HTTP_FORBIDDEN && INVITE_LINK_MESSAGES.has(message)) {
        return {
            title: 'Invite link not valid',
            message: 'This invite link is invalid or has expired. Ask the group owner for a new one.',
            canRetry: false,
        };
    }

    if (status === HTTP_FORBIDDEN) {
        return { title: "You can't do that", message, canRetry: false };
    }

    if (status === HTTP_NOT_FOUND) {
        return {
            title: 'Page not found',
            message: "This page doesn't exist, or it isn't yours to see.",
            canRetry: false,
        };
    }

    if (status >= HTTP_SERVER_ERROR) {
        return { title: 'Something went wrong', message: 'Please try again in a moment.', canRetry: true };
    }

    return { title: 'Something went wrong', message, canRetry: false };
};
