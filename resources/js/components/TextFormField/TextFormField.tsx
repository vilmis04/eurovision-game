import { ErrorOutlineTwoTone as ErrorIcon } from '@mui/icons-material';
import { Box, TextField, type TextFieldProps } from '@mui/material';
import type { ReactNode } from 'react';
import { styles } from './TextFormField.styles';

type TextFormFieldProps = Pick<
    TextFieldProps,
    'name' | 'label' | 'type' | 'autoComplete' | 'autoFocus' | 'required' | 'value' | 'onChange' | 'sx'
> & {
    name: string;
    errorMessage?: string;
    maxLength?: number;
    endAdornment?: ReactNode;
};

export const TextFormField = ({ errorMessage, maxLength, endAdornment, ...textFieldProps }: TextFormFieldProps) => (
    <TextField
        {...textFieldProps}
        variant="standard"
        helperText={
            <Box component="span" sx={styles.errorContainer}>
                {errorMessage && (
                    <>
                        <ErrorIcon sx={styles.icon} />
                        {errorMessage}
                    </>
                )}
            </Box>
        }
        InputLabelProps={{ sx: styles.label, shrink: true, required: false }}
        inputProps={{ sx: styles.input, maxLength }}
        InputProps={{ endAdornment }}
    />
);
