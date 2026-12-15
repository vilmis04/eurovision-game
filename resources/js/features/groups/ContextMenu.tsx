import { ContentCopy, DeleteOutline, Logout } from '@mui/icons-material';
import { router } from '@inertiajs/react';
import { Drawer, MenuItem, Typography } from '@mui/material';
import { routes } from '@/routes';
import { styles } from './ContextMenu.styles';

interface ContextMenuProps {
    isOpen: boolean;
    /** Only the owner can invite and delete, so these are left out for other members. */
    onCopyLink?: () => void;
    onDeleteGroup?: () => void;
    onClose: () => void;
}

export const ContextMenu = ({ isOpen, onCopyLink, onDeleteGroup, onClose }: ContextMenuProps) => {
    const runAndClose = (action: () => void) => () => {
        action();
        onClose();
    };

    return (
        <Drawer open={isOpen} onClose={onClose} anchor="bottom" PaperProps={{ sx: styles.menu }}>
            {onCopyLink && (
                <MenuItem onClick={runAndClose(onCopyLink)}>
                    <Typography variant="body1" sx={styles.row}>
                        <ContentCopy />
                        Copy invite link
                    </Typography>
                </MenuItem>
            )}
            {onDeleteGroup && (
                <MenuItem onClick={runAndClose(onDeleteGroup)}>
                    <Typography variant="body1" sx={styles.row}>
                        <DeleteOutline /> Delete Group
                    </Typography>
                </MenuItem>
            )}
            <MenuItem onClick={() => router.post(routes.logout)}>
                <Typography variant="body1" sx={styles.row}>
                    <Logout /> Logout
                </Typography>
            </MenuItem>
        </Drawer>
    );
};
