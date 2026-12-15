import { Drawer, MenuItem, Typography } from '@mui/material';
import { OrderBy } from '@/types/game.types';
import { styles } from './OrderDrawer.styles';

interface OrderDrawerProps {
    isOpen: boolean;
    orderBy: OrderBy;
    onChange: (orderBy: OrderBy) => void;
    onClose: () => void;
}

const orderOptions = [
    { value: OrderBy.VOTING, label: 'By voting' },
    { value: OrderBy.PERFORMANCE, label: 'By performance number' },
    { value: OrderBy.ALPHABETICAL, label: 'Alphabetical' },
];

export const OrderDrawer = ({ isOpen, orderBy, onChange, onClose }: OrderDrawerProps) => (
    <Drawer open={isOpen} onClose={onClose} PaperProps={{ sx: styles.container }} anchor="bottom">
        <Typography variant="body1" sx={styles.message}>
            Select order
        </Typography>
        {orderOptions.map(({ value, label }) => (
            <MenuItem
                key={value}
                sx={[styles.listItem, value === orderBy && styles.activeListItem]}
                onClick={() => onChange(value)}
            >
                {label}
            </MenuItem>
        ))}
    </Drawer>
);
