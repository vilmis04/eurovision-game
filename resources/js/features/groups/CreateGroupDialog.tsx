import { Close as CloseIcon } from '@mui/icons-material';
import { ErrorOutlineTwoTone as ErrorIcon } from '@mui/icons-material';
import { Form } from '@inertiajs/react';
import { Box, Dialog, IconButton, Typography } from '@mui/material';
import { useState } from 'react';
import { Background } from '@/components/Background/Background';
import { Gradient } from '@/components/Background/Background.types';
import { SubmitButton } from '@/components/SubmitButton/SubmitButton';
import { TextFormField } from '@/components/TextFormField/TextFormField';
import { routes } from '@/routes';
import { styles } from './CreateGroupDialog.styles';

interface CreateGroupDialogProps {
    isOpen: boolean;
    onClose: () => void;
}

// A hint only: the server's rule decides, and this matches it.
const GROUP_NAME_MAX_LENGTH = 20;

export const CreateGroupDialog = ({ isOpen, onClose }: CreateGroupDialogProps) => {
    const [name, setName] = useState('');
    const charactersLeft = GROUP_NAME_MAX_LENGTH - name.length;

    return (
        <Dialog open={isOpen} onClose={onClose}>
            <Background gradient={Gradient.SOLID_1}>
                <Form action={routes.groups} method="post">
                    {({ errors, processing }) => (
                        <Box sx={styles.form}>
                            <Box sx={styles.topbar}>
                                <IconButton aria-label="Close" onClick={onClose} sx={styles.closeButton}>
                                    <CloseIcon />
                                </IconButton>
                            </Box>
                            <Typography variant="h1" sx={styles.title}>
                                Name your group
                            </Typography>
                            <TextFormField
                                name="name"
                                label="Group name"
                                value={name}
                                onChange={(event) => setName(event.target.value)}
                                errorMessage={errors.name}
                                sx={styles.field}
                                autoFocus
                                endAdornment={
                                    <Typography variant="body1" sx={styles.adornment}>
                                        {charactersLeft >= 0 ? charactersLeft : <ErrorIcon color="error" />}
                                    </Typography>
                                }
                            />
                            <SubmitButton isLoading={processing}>Save</SubmitButton>
                        </Box>
                    )}
                </Form>
            </Background>
        </Dialog>
    );
};
