export interface LeaderboardGroup {
    id: number;
    name: string;
}

export interface Player {
    username: string;
    points: number;
    position: number;
}

export interface LeaderboardPageProps {
    groups: LeaderboardGroup[];
    selectedGroupId: number | null;
    players: Player[];
    hasResults: boolean;
}
