import { describe, expect, it } from 'vite-plus/test';
import { describeError } from './describeError';

describe('describeError', () => {
    it.each(['Invalid signature.', 'This link has expired.'])('explains a broken invite link (%s)', (message) => {
        expect(describeError({ status: 403, message }).message).toBe(
            'This invite link is invalid or has expired. Ask the group owner for a new one.',
        );
    });

    it("shows the server's reason for other 403s", () => {
        expect(describeError({ status: 403, message: 'Voting is closed.' })).toEqual({
            title: "You can't do that",
            message: 'Voting is closed.',
            canRetry: false,
        });
    });

    it('explains a missing page', () => {
        expect(describeError({ status: 404, message: 'Not Found' }).title).toBe('Page not found');
    });

    it('offers a retry on server errors', () => {
        expect(describeError({ status: 503, message: 'Service Unavailable' }).canRetry).toBe(true);
    });

    it('falls back to the reason phrase for other errors', () => {
        expect(describeError({ status: 429, message: 'Too Many Requests' })).toEqual({
            title: 'Something went wrong',
            message: 'Too Many Requests',
            canRetry: false,
        });
    });
});
