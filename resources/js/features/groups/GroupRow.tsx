import { Button, Typography } from '@mui/material';
import { routes } from '@/routes';
import { styles } from './GroupRow.styles';

interface GroupRowProps {
    groupId: number;
    name: string;
    memberCount: number;
}

export const GroupRow = ({ groupId, name, memberCount }: GroupRowProps) => (
    <Button sx={styles.container} variant="contained" href={routes.group(groupId)}>
        <Typography variant="h3" sx={styles.title}>
            {name}
        </Typography>
        <Typography variant="body1" sx={styles.subtitle}>
            {`${memberCount} ${memberCount === 1 ? 'member' : 'members'}`}
        </Typography>
    </Button>
);
