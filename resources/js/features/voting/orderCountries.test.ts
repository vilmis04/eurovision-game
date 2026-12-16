import { describe, expect, it } from 'vite-plus/test';
import { type Country, OrderBy, type Prediction, Stage } from '@/types/game.types';
import { orderCountries } from './orderCountries';

const makeCountry = (id: number, name: string, semiOrder: number, finalOrder: number): Country => ({
    id,
    name,
    code: name.slice(0, 2).toLowerCase(),
    artist: '',
    song: '',
    semiOrder,
    finalOrder,
});

const SWEDEN = makeCountry(1, 'Sweden', 3, 2);
const ALBANIA = makeCountry(2, 'Albania', 1, 3);
const MALTA = makeCountry(3, 'Malta', 2, 1);
const countries = [SWEDEN, ALBANIA, MALTA];

const getNames = (orderedCountries: Country[]) => orderedCountries.map(({ name }) => name);

const mapPredictions = (predictions: Prediction[]) =>
    new Map(predictions.map((prediction) => [prediction.countryId, prediction]));

const noPredictions = mapPredictions([]);

describe('orderCountries', () => {
    it('returns an empty list when there are no countries', () => {
        expect(orderCountries([], OrderBy.VOTING, Stage.SEMI_1, noPredictions)).toEqual([]);
    });

    it('orders by semi-final running order', () => {
        const ordered = orderCountries(countries, OrderBy.PERFORMANCE, Stage.SEMI_1, noPredictions);

        expect(getNames(ordered)).toEqual(['Albania', 'Malta', 'Sweden']);
    });

    it('orders by final running order in the final', () => {
        const ordered = orderCountries(countries, OrderBy.PERFORMANCE, Stage.FINAL, noPredictions);

        expect(getNames(ordered)).toEqual(['Malta', 'Sweden', 'Albania']);
    });

    it('orders alphabetically', () => {
        const ordered = orderCountries(countries, OrderBy.ALPHABETICAL, Stage.SEMI_1, noPredictions);

        expect(getNames(ordered)).toEqual(['Albania', 'Malta', 'Sweden']);
    });

    it('puts countries picked for the final first in a semi-final', () => {
        const predictions = mapPredictions([{ countryId: SWEDEN.id, pickedForFinal: true, finalPlace: null }]);
        const ordered = orderCountries(countries, OrderBy.VOTING, Stage.SEMI_2, predictions);

        expect(getNames(ordered)).toEqual(['Sweden', 'Albania', 'Malta']);
    });

    it('ignores unpicked predictions in a semi-final', () => {
        const predictions = mapPredictions([{ countryId: SWEDEN.id, pickedForFinal: false, finalPlace: null }]);
        const ordered = orderCountries(countries, OrderBy.VOTING, Stage.SEMI_1, predictions);

        expect(getNames(ordered)).toEqual(['Albania', 'Malta', 'Sweden']);
    });

    it('puts placed countries first in the final, ordered by place', () => {
        const predictions = mapPredictions([
            { countryId: ALBANIA.id, pickedForFinal: false, finalPlace: 1 },
            { countryId: SWEDEN.id, pickedForFinal: true, finalPlace: 2 },
        ]);
        const ordered = orderCountries(countries, OrderBy.VOTING, Stage.FINAL, predictions);

        expect(getNames(ordered)).toEqual(['Albania', 'Sweden', 'Malta']);
    });

    it('falls back to running order when nothing is voted', () => {
        const ordered = orderCountries(countries, OrderBy.VOTING, Stage.SEMI_1, noPredictions);

        expect(getNames(ordered)).toEqual(['Albania', 'Malta', 'Sweden']);
    });

    it('leaves the given list unchanged', () => {
        orderCountries(countries, OrderBy.ALPHABETICAL, Stage.SEMI_1, noPredictions);

        expect(getNames(countries)).toEqual(['Sweden', 'Albania', 'Malta']);
    });
});
