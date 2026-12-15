import { type Country, OrderBy, type Prediction, Stage } from '@/types/game.types';

export const orderCountries = (
    countries: Country[],
    orderBy: OrderBy,
    stage: Stage,
    predictionsByCountryId: Map<number, Prediction>,
) => {
    const isFinal = stage === Stage.FINAL;
    const getRunningOrder = ({ semiOrder, finalOrder }: Country) => (isFinal ? finalOrder : semiOrder) ?? 0;
    const compareRunningOrder = (first: Country, second: Country) => getRunningOrder(first) - getRunningOrder(second);

    switch (orderBy) {
        case OrderBy.PERFORMANCE:
            return countries.toSorted(compareRunningOrder);
        case OrderBy.ALPHABETICAL:
            return countries.toSorted((first, second) => first.name.localeCompare(second.name));
        case OrderBy.VOTING: {
            const getFinalPlace = ({ id }: Country) => predictionsByCountryId.get(id)?.finalPlace ?? null;
            const isVoted = (country: Country) =>
                isFinal
                    ? getFinalPlace(country) !== null
                    : Boolean(predictionsByCountryId.get(country.id)?.pickedForFinal);
            const votedCountries = countries.filter(isVoted);
            const otherCountries = countries.filter((country) => !isVoted(country));
            const sortedVotedCountries = isFinal
                ? votedCountries.toSorted((first, second) => (getFinalPlace(first) ?? 0) - (getFinalPlace(second) ?? 0))
                : votedCountries.toSorted(compareRunningOrder);

            return [...sortedVotedCountries, ...otherCountries.toSorted(compareRunningOrder)];
        }
    }
};
