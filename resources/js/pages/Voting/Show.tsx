import { router, usePoll } from '@inertiajs/react';
import { Box, Typography } from '@mui/material';
import { useCallback, useMemo, useState } from 'react';
import { Gradient } from '@/components/Background/Background.types';
import { CountryRow } from '@/features/voting/CountryRow';
import { FinalVoteDrawer } from '@/features/voting/FinalVoteDrawer';
import { OrderDrawer } from '@/features/voting/OrderDrawer';
import { orderCountries } from '@/features/voting/orderCountries';
import { Topbar } from '@/features/voting/Topbar';
import { useReloadOnStageChange } from '@/features/voting/useReloadOnStageChange';
import { useTimeLeft } from '@/features/voting/useTimeLeft';
import { useUpdatePrediction } from '@/features/voting/useUpdatePrediction';
import { styles } from '@/features/voting/VotingPage.styles';
import { routes } from '@/routes';
import { type OrderBy, Stage, type VotingPageProps } from '@/types/game.types';

const GAME_POLL_INTERVAL_MS = 15_000;

export default function VotingPage({ game, countries, predictions, limits, orderBy }: VotingPageProps) {
    const [isOrderDrawerOpen, setIsOrderDrawerOpen] = useState(false);
    const [placingCountryId, setPlacingCountryId] = useState<number | null>(null);
    const [isPlaceDrawerOpen, setIsPlaceDrawerOpen] = useState(false);

    usePoll(GAME_POLL_INTERVAL_MS, { only: ['game'] });
    useReloadOnStageChange(game.stage);
    const updatePrediction = useUpdatePrediction(predictions);
    const timeLeft = useTimeLeft(game.votingEndsAt);

    const isFinal = game.stage === Stage.FINAL;
    const hasDeadlinePassed = game.votingEndsAt !== null && timeLeft === '';
    const isVotingActive = game.isVotingOpen && !hasDeadlinePassed;

    const predictionsByCountryId = useMemo(
        () => new Map(predictions.map((prediction) => [prediction.countryId, prediction])),
        [predictions],
    );
    const pickCount = useMemo(() => predictions.filter(({ pickedForFinal }) => pickedForFinal).length, [predictions]);
    const placeCount = useMemo(() => predictions.filter(({ finalPlace }) => finalPlace !== null).length, [predictions]);
    const orderedCountries = useMemo(
        () => orderCountries(countries, orderBy, game.stage, predictionsByCountryId),
        [countries, orderBy, game.stage, predictionsByCountryId],
    );
    const placingCountry = useMemo(
        () => countries.find(({ id }) => id === placingCountryId) ?? null,
        [countries, placingCountryId],
    );
    const placesTakenByOthers = useMemo(
        () =>
            new Set(
                predictions.flatMap(({ countryId, finalPlace }) =>
                    countryId !== placingCountryId && finalPlace !== null ? [finalPlace] : [],
                ),
            ),
        [predictions, placingCountryId],
    );

    const togglePick = useCallback(
        (countryId: number, isPicked: boolean) => updatePrediction(countryId, { pickedForFinal: isPicked }),
        [updatePrediction],
    );
    const savePlace = useCallback(
        (countryId: number, finalPlace: number | null) => updatePrediction(countryId, { finalPlace }),
        [updatePrediction],
    );
    const openPlaceDrawer = useCallback((countryId: number) => {
        setPlacingCountryId(countryId);
        setIsPlaceDrawerOpen(true);
    }, []);

    const changeOrder = (newOrderBy: OrderBy) => {
        setIsOrderDrawerOpen(false);
        router.get(
            routes.voting,
            { orderBy: newOrderBy },
            { preserveState: true, preserveScroll: true, replace: true, only: ['orderBy'] },
        );
    };

    return (
        <>
            <Box sx={styles.container}>
                <Topbar
                    stage={game.stage}
                    selectedCount={isFinal ? placeCount : pickCount}
                    selectionLimit={isFinal ? limits.finalPlaces : limits.semiPicks}
                    isVotingActive={isVotingActive}
                    timeLeft={timeLeft}
                    onOpenOrderDrawer={() => setIsOrderDrawerOpen(true)}
                />
                <Box sx={styles.countries}>
                    {orderedCountries.map((country) => {
                        const prediction = predictionsByCountryId.get(country.id);

                        return (
                            <CountryRow
                                key={country.id}
                                country={country}
                                isFinal={isFinal}
                                isPicked={prediction?.pickedForFinal ?? false}
                                finalPlace={prediction?.finalPlace ?? null}
                                isVotingActive={isVotingActive}
                                canPickMore={pickCount < limits.semiPicks}
                                onTogglePick={togglePick}
                                onOpenPlaceDrawer={openPlaceDrawer}
                            />
                        );
                    })}
                    <Typography variant="body1" sx={styles.notice}>
                        Your votes are saved automatically.
                    </Typography>
                </Box>
            </Box>
            <FinalVoteDrawer
                isOpen={isPlaceDrawerOpen}
                country={placingCountry}
                currentPlace={predictionsByCountryId.get(placingCountryId ?? 0)?.finalPlace ?? null}
                takenPlaces={placesTakenByOthers}
                placeCount={limits.finalPlaces}
                onSave={savePlace}
                onClose={() => setIsPlaceDrawerOpen(false)}
            />
            <OrderDrawer
                isOpen={isOrderDrawerOpen}
                orderBy={orderBy}
                onChange={changeOrder}
                onClose={() => setIsOrderDrawerOpen(false)}
            />
        </>
    );
}

VotingPage.layout = { gradient: Gradient.GRADIENT_2 };
