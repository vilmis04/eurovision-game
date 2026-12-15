import { ArrowBack, MoreVert } from '@mui/icons-material';
import { Box, IconButton, Typography } from '@mui/material';
import { routes } from '@/routes';
import { getGroupNameMotion, styles } from './Navbar.styles';

interface NavbarProps {
    groupName: string;
    titleOpacity: number;
    onOpenMenu: () => void;
}

export const Navbar = ({ groupName, titleOpacity, onOpenMenu }: NavbarProps) => (
    <Box sx={[styles.nav, titleOpacity === 1 && styles.navDivider]}>
        <IconButton aria-label="Back to groups" href={routes.groups} sx={styles.iconButton}>
            <ArrowBack />
        </IconButton>
        <Typography sx={[styles.groupName, getGroupNameMotion(titleOpacity)]} variant="body1">
            {groupName}
        </Typography>
        <IconButton aria-label="More actions" onClick={onOpenMenu} sx={styles.iconButton}>
            <MoreVert />
        </IconButton>
    </Box>
);
