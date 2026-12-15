import { router } from '@inertiajs/react';
import { useEffect, useRef } from 'react';
import type { Stage } from '@/types/game.types';

/** The poll only fetches `game`; a new stage brings other countries, places and predictions with it. */
export const useReloadOnStageChange = (stage: Stage) => {
    const previousStage = useRef(stage);

    useEffect(() => {
        if (previousStage.current === stage) {
            return;
        }

        previousStage.current = stage;
        router.reload({ only: ['countries', 'predictions', 'limits'] });
    }, [stage]);
};
