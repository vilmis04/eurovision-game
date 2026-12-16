import { describe, expect, test } from 'vite-plus/test';
import { calculateThreshold, isThresholdArray } from './intersectionThreshold';

const defaultThreshold = Array.from({ length: 101 }, (_, index) => index / 100);

const thresholdFromFortyToSixty = Array.from({ length: 21 }, (_, index) => (40 + index) / 100);

describe('intersection observer threshold', () => {
    test('calculate threshold without inputs', () => {
        expect(calculateThreshold()).toStrictEqual(defaultThreshold);
    });

    test('calculate threshold with inputs', () => {
        expect(calculateThreshold({ min: 0.4, max: 0.6 })).toStrictEqual(thresholdFromFortyToSixty);
    });

    test('threshold is not an array when a threshold config is provided', () => {
        expect(isThresholdArray({ min: 0.4, max: 0.6 })).toBe(false);
    });

    test('threshold is not an array when nothing is provided', () => {
        expect(isThresholdArray()).toBe(false);
    });

    test('threshold is an array when an array is provided', () => {
        expect(isThresholdArray([0.5, 0.7])).toBe(true);
    });
});
