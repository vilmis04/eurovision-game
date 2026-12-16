export enum Stage {
    SEMI_1 = 'semi1',
    SEMI_2 = 'semi2',
    FINAL = 'final',
}

export enum OrderBy {
    PERFORMANCE = 'performance',
    VOTING = 'voting',
    ALPHABETICAL = 'alphabetical',
}

interface Game {
    year: number;
    stage: Stage;
    isVotingOpen: boolean;
    votingEndsAt: string | null;
}

export interface Country {
    id: number;
    name: string;
    code: string;
    artist: string;
    song: string;
    semiOrder: number | null;
    finalOrder: number | null;
}

export interface Prediction {
    countryId: number;
    pickedForFinal: boolean;
    finalPlace: number | null;
}

interface Limits {
    semiPicks: number;
    finalPlaces: number;
}

export interface VotingPageProps {
    game: Game;
    countries: Country[];
    predictions: Prediction[];
    limits: Limits;
    orderBy: OrderBy;
}
