import { Button } from '@mui/material';
import { useMemo } from 'react';
import { Gradient } from '@/components/Background/Background.types';
import { MessageScreen } from '@/components/MessageScreen/MessageScreen';
import { messageScreenButtonStyle } from '@/components/MessageScreen/MessageScreen.styles';
import { describeError } from '@/features/error/describeError';
import { routes } from '@/routes';
import type { ErrorPageProps } from '@/types/error.types';

export default function ErrorPage({ error }: ErrorPageProps) {
    const { title, message, canRetry } = useMemo(() => describeError(error), [error]);
    const action = canRetry ? (
        <Button variant="contained" onClick={() => window.location.reload()} sx={messageScreenButtonStyle}>
            Refresh
        </Button>
    ) : (
        <Button variant="contained" href={routes.voting} sx={messageScreenButtonStyle}>
            Back to voting
        </Button>
    );

    return <MessageScreen title={title} message={message} action={action} />;
}

ErrorPage.layout = { gradient: Gradient.SOLID_1 };
