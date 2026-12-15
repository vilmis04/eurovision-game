import { Form } from '@inertiajs/react';
import { Box } from '@mui/material';
import { SubmitButton } from '@/components/SubmitButton/SubmitButton';
import { useIsFormComplete } from '@/components/SubmitButton/useIsFormComplete';
import { TextFormField } from '@/components/TextFormField/TextFormField';
import { USERNAME_MAX_LENGTH } from '@/features/auth/auth.constants';
import { styles } from '@/features/auth/AuthForm.styles';
import { AuthPageHeader } from '@/features/auth/AuthPageHeader';
import { routes } from '@/routes';

export default function SignUpPage() {
    const { isFormComplete, updateFormCompletion } = useIsFormComplete();

    return (
        <Box sx={styles.contentWrapper}>
            <AuthPageHeader title="Sign Up" question="Already a user?" linkLabel="Login" linkHref={routes.login} />
            <Form action={routes.signUp} method="post" onChange={updateFormCompletion}>
                {({ errors, processing }) => (
                    <Box sx={styles.form}>
                        <TextFormField
                            name="username"
                            label="Nickname"
                            autoComplete="username"
                            maxLength={USERNAME_MAX_LENGTH}
                            errorMessage={errors.username}
                            autoFocus
                            required
                        />
                        <TextFormField
                            name="password"
                            type="password"
                            label="Password"
                            autoComplete="new-password"
                            errorMessage={errors.password}
                            required
                        />
                        <TextFormField
                            name="password_confirmation"
                            type="password"
                            label="Repeat password"
                            autoComplete="new-password"
                            errorMessage={errors.password_confirmation}
                            required
                        />
                        <SubmitButton isLoading={processing} isDisabled={!isFormComplete}>
                            Sign Up
                        </SubmitButton>
                    </Box>
                )}
            </Form>
        </Box>
    );
}
