export interface ThresholdConfig {
    /** Default: 0, min: 0 */
    min?: number;
    /** Default: 1, max: 1 */
    max?: number;
    /** Default: 0.01, cannot be more than max or less than min */
    step?: number;
}

export interface UseIntersectionObserverParams {
    onIntersect: (entry: IntersectionObserverEntry) => void;
    getObservedElements: () => Element[];
    getRoot?: () => Element | null;
    threshold?: ThresholdConfig | number[];
}
