import { router } from '@inertiajs/react';
import { useCallback } from 'react';
import { ToastSeverity } from '@/components/Toast/Toast.types';
import { useToast } from '@/components/Toast/ToastContext';
import { routes } from '@/routes';
import type { Prediction } from '@/types/game.types';

type PredictionUpdate = { pickedForFinal: boolean } | { finalPlace: number | null };

const FALLBACK_ERROR_MESSAGE = "Your vote wasn't saved.";

/**
 * Saves one country's vote and shows it at once. The response reloads `predictions`, so a vote the server
 * rejects (deadline passed, limit reached, place taken) is rolled back to what the server holds.
 */
export const useUpdatePrediction = (predictions: Prediction[]) => {
    const showToast = useToast();

    return useCallback(
        (countryId: number, update: PredictionUpdate) => {
            const otherPredictions = predictions.filter((prediction) => prediction.countryId !== countryId);
            const currentPrediction = predictions.find((prediction) => prediction.countryId === countryId) ?? {
                countryId,
                pickedForFinal: false,
                finalPlace: null,
            };

            router.put(routes.countryPrediction(countryId), update, {
                preserveScroll: true,
                preserveState: true,
                only: ['predictions'],
                optimistic: () => ({ predictions: [...otherPredictions, { ...currentPrediction, ...update }] }),
                onError: (errors) => {
                    const [firstError = FALLBACK_ERROR_MESSAGE] = Object.values(errors);
                    showToast(firstError, ToastSeverity.ERROR);
                },
            });
        },
        [predictions, showToast],
    );
};
