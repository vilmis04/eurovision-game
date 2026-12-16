import { Link } from '@inertiajs/react';
import { Box, Typography } from '@mui/material';
import { styles } from './AuthForm.styles';

interface AuthPageHeaderProps {
    title: string;
    question: string;
    linkLabel: string;
    linkHref: string;
}

export const AuthPageHeader = ({ title, question, linkLabel, linkHref }: AuthPageHeaderProps) => (
    <>
        <Typography variant="h1" sx={styles.title}>
            {title}
        </Typography>
        <Typography variant="body1" sx={styles.linkWrapper}>
            {`${question} `}
            <Box component={Link} href={linkHref} sx={styles.link}>
                {linkLabel}
            </Box>
        </Typography>
    </>
);
