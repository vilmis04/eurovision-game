import { Form } from '@inertiajs/react';
import { Box } from '@mui/material';
import { SubmitButton } from '@/components/SubmitButton/SubmitButton';
import { useIsFormComplete } from '@/components/SubmitButton/useIsFormComplete';
import { TextFormField } from '@/components/TextFormField/TextFormField';
import { USERNAME_MAX_LENGTH } from '@/features/auth/auth.constants';
import { styles } from '@/features/auth/AuthForm.styles';
import { AuthPageHeader } from '@/features/auth/AuthPageHeader';
import { routes } from '@/routes';

export default function LoginPage() {
    const { isFormComplete, updateFormCompletion } = useIsFormComplete();

    return (
        <Box sx={styles.contentWrapper}>
            <AuthPageHeader title="Login" question="New user?" linkLabel="Sign up" linkHref={routes.signUp} />
            <Form action={routes.login} method="post" onChange={updateFormCompletion}>
                {({ errors, processing }) => (
                    <Box sx={styles.form}>
                        <TextFormField
                            name="username"
                            label="Nickname"
                            autoComplete="username"
                            maxLength={USERNAME_MAX_LENGTH}
                            autoFocus
                            required
                        />
                        <TextFormField
                            name="password"
                            type="password"
                            label="Password"
                            autoComplete="current-password"
                            errorMessage={errors.password}
                            required
                        />
                        {/* A failed login or the throttle comes back on username but is about the whole form. */}
                        <SubmitButton
                            isLoading={processing}
                            isDisabled={!isFormComplete}
                            errorMessage={errors.username}
                        >
                            Login
                        </SubmitButton>
                    </Box>
                )}
            </Form>
        </Box>
    );
}
