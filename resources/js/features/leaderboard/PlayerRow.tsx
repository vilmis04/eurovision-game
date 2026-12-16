import { Box, Typography } from '@mui/material';
import type { ComponentType } from 'react';
import { BronzeStar, GoldStar, SilverStar } from '@/components/icons/icons';
import type { Player } from '@/types/leaderboard.types';
import { styles } from './PlayerRow.styles';

const medalsByPosition: Record<number, ComponentType> = {
    1: GoldStar,
    2: SilverStar,
    3: BronzeStar,
};

export const PlayerRow = ({ username, points, position }: Player) => {
    const Medal = medalsByPosition[position];

    return (
        <Box sx={styles.container}>
            <Typography variant="body1" sx={styles.position}>
                {position}
            </Typography>
            <Box sx={styles.textContainer}>
                <Typography variant="body1" sx={styles.username}>
                    {username}
                </Typography>
                <Typography variant="body1" sx={styles.points}>
                    {`${points} points`}
                </Typography>
            </Box>
            <Box sx={styles.medal}>{Medal && <Medal />}</Box>
        </Box>
    );
};
