import { Box, Button, Dialog, Typography } from '@mui/material';
import { styles } from './DeleteDialog.styles';

interface DeleteDialogProps {
    isOpen: boolean;
    isDeleting: boolean;
    onDelete: () => void;
    onClose: () => void;
}

export const DeleteDialog = ({ isOpen, isDeleting, onDelete, onClose }: DeleteDialogProps) => (
    <Dialog open={isOpen} onClose={onClose} sx={styles.dialog}>
        <Typography variant="body1" sx={[styles.text, styles.title]}>
            Delete group?
        </Typography>
        <Typography variant="body1" sx={[styles.text, styles.mainText]}>
            The group can&apos;t be recovered once it&apos;s deleted.
        </Typography>
        <Box sx={styles.buttonWrapper}>
            <Button onClick={onClose} variant="text" sx={styles.cancelButton}>
                <Typography variant="body1">Cancel</Typography>
            </Button>
            <Button onClick={onDelete} disabled={isDeleting} sx={styles.deleteButton}>
                <Typography variant="body1">Delete</Typography>
            </Button>
        </Box>
    </Dialog>
);
