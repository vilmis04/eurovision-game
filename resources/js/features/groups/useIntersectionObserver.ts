import { useEffect, useRef } from 'react';
import { calculateThreshold, isThresholdArray } from './intersectionThreshold';
import type { UseIntersectionObserverParams } from './useIntersectionObserver.types';

/** Observes the elements once on mount; the callbacks may change between renders without re-observing. */
export const useIntersectionObserver = ({
    onIntersect,
    getObservedElements,
    getRoot,
    threshold,
}: UseIntersectionObserverParams) => {
    const onIntersectRef = useRef(onIntersect);
    const setupRef = useRef({ getObservedElements, getRoot, threshold });

    useEffect(() => {
        onIntersectRef.current = onIntersect;
    }, [onIntersect]);

    useEffect(() => {
        const {
            getObservedElements: getElements,
            getRoot: getObserverRoot,
            threshold: thresholdOption,
        } = setupRef.current;
        const observer = new IntersectionObserver(
            (entries) => entries.forEach((entry) => onIntersectRef.current(entry)),
            {
                root: getObserverRoot?.() ?? null,
                threshold: isThresholdArray(thresholdOption) ? thresholdOption : calculateThreshold(thresholdOption),
            },
        );
        getElements().forEach((element) => observer.observe(element));

        return () => observer.disconnect();
    }, []);
};
