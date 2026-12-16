import { usePage } from '@inertiajs/react';
import { BottomNavigation, BottomNavigationAction, Box } from '@mui/material';
import { Background } from '@/components/Background/Background';
import {
    GroupsActiveIcon,
    GroupsIcon,
    LeaderboardActiveIcon,
    LeaderboardIcon,
    VotingActiveIcon,
    VotingIcon,
} from '@/components/icons/icons';
import { ToastProvider } from '@/components/Toast/ToastProvider';
import { routes } from '@/routes';
import { styles } from './AppLayout.styles';
import type { LayoutProps } from './layouts.types';

const tabs = [
    { label: 'Groups', icon: <GroupsIcon />, activeIcon: <GroupsActiveIcon />, href: routes.groups },
    { label: 'Voting', icon: <VotingIcon />, activeIcon: <VotingActiveIcon />, href: routes.voting },
    { label: 'Leaders', icon: <LeaderboardIcon />, activeIcon: <LeaderboardActiveIcon />, href: routes.leaderboard },
];

const getRootPath = (url: string) => {
    const [pathname] = url.split('?');
    const [, rootSegment = ''] = pathname.split('/');

    return `/${rootSegment}`;
};

export const AppLayout = ({ gradient, children }: LayoutProps) => {
    const { url } = usePage();
    const rootPath = getRootPath(url);
    const activeTabIndex = tabs.findIndex(({ href }) => href === rootPath);

    return (
        <Background gradient={gradient}>
            <ToastProvider>
                <Box sx={styles.content}>{children}</Box>
                <BottomNavigation showLabels value={activeTabIndex} sx={styles.navbar}>
                    {tabs.map(({ label, icon, activeIcon, href }, index) => {
                        const isActive = index === activeTabIndex;

                        return (
                            <BottomNavigationAction
                                key={label}
                                href={href}
                                label={label}
                                icon={isActive ? activeIcon : icon}
                                sx={isActive ? styles.activeTab : styles.tab}
                                disableRipple
                            />
                        );
                    })}
                </BottomNavigation>
            </ToastProvider>
        </Background>
    );
};
