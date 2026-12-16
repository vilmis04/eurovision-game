import { afterEach, beforeEach, describe, expect, it, vi } from 'vite-plus/test';
import { calculateRemainingTime } from './calculateRemainingTime';

describe('calculateRemainingTime', () => {
    beforeEach(() => {
        vi.useFakeTimers();
        vi.setSystemTime(new Date('2025-05-13T20:00:00Z'));
    });

    afterEach(() => {
        vi.useRealTimers();
    });

    it('returns an empty string without an end time', () => {
        expect(calculateRemainingTime(null)).toBe('');
    });

    it('formats the time left as mm:ss', () => {
        expect(calculateRemainingTime('2025-05-13T20:05:09Z')).toBe('05:09');
    });

    it('counts hours as minutes', () => {
        expect(calculateRemainingTime('2025-05-13T22:00:00Z')).toBe('120:00');
    });

    it('shows zero at the deadline', () => {
        expect(calculateRemainingTime('2025-05-13T20:00:00Z')).toBe('00:00');
    });

    it('returns an empty string once the deadline has passed', () => {
        expect(calculateRemainingTime('2025-05-13T19:59:00Z')).toBe('');
    });
});
