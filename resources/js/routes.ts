export const routes = {
    login: '/login',
    signUp: '/sign-up',
    logout: '/logout',
    voting: '/voting',
    groups: '/groups',
    group: (groupId: number) => `/groups/${groupId}`,
    countryPrediction: (countryId: number) => `/countries/${countryId}/prediction`,
    leaderboard: '/leaderboard',
};
