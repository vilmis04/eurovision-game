import type { ThresholdConfig } from './useIntersectionObserver.types';

const DEFAULT_STEP = 0.01;

const clampMax = (value: number | undefined) => (!value || value > 1 ? 1 : value);

const clampMin = (value: number | undefined) => (!value || value < 0 ? 0 : value);

const normalizeStep = (step: number | undefined) => (!step || step >= 1 || step <= 0 ? DEFAULT_STEP : step);

export const calculateThreshold = (config: ThresholdConfig = {}) => {
    const max = clampMax(config.max);
    const min = clampMin(config.min);
    const step = normalizeStep(config.step);

    const threshold: number[] = [];
    // Whole percentages avoid floating-point drift (0.1 + 0.2) in the generated steps.
    for (let percentage = min * 100; percentage <= max * 100; percentage += step * 100) {
        threshold.push(Math.round(percentage) / 100);
    }

    return threshold;
};

export const isThresholdArray = (threshold?: ThresholdConfig | number[]): threshold is number[] =>
    Array.isArray(threshold);
