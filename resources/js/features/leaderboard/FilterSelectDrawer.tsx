import { Drawer, MenuItem, Typography } from '@mui/material';
import type { LeaderboardGroup } from '@/types/leaderboard.types';
import { styles } from './FilterSelectDrawer.styles';
import { ALL_GROUPS_LABEL } from './leaderboard.constants';

interface FilterSelectDrawerProps {
    isOpen: boolean;
    groups: LeaderboardGroup[];
    selectedGroupId: number | null;
    onSelect: (groupId: number | null) => void;
    onClose: () => void;
}

export const FilterSelectDrawer = ({ isOpen, groups, selectedGroupId, onSelect, onClose }: FilterSelectDrawerProps) => {
    const options = [{ id: null, name: ALL_GROUPS_LABEL }, ...groups];

    return (
        <Drawer anchor="bottom" open={isOpen} onClose={onClose} PaperProps={{ sx: styles.groupMenu }}>
            <Typography variant="body1" sx={styles.groupMenuInstruction}>
                Choose group
            </Typography>
            {options.map(({ id, name }) => (
                <MenuItem
                    key={id ?? 'all'}
                    sx={[styles.groupMenuItem, id === selectedGroupId && styles.activeGroupMenuItem]}
                    onClick={() => onSelect(id)}
                >
                    {name}
                </MenuItem>
            ))}
        </Drawer>
    );
};
