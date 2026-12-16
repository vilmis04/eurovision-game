import '../css/app.css';
import type { Page, PageProps } from '@inertiajs/core';
import { createInertiaApp } from '@inertiajs/react';
import { ThemeProvider } from '@mui/material';
import type { ReactElement } from 'react';
import { initAnalytics } from './analytics';
import { GlobalStyles } from './components/GlobalStyles/GlobalStyles';
import { AppLayout } from './layouts/AppLayout';
import { AuthLayout } from './layouts/AuthLayout';
import { theme } from './theme';

const PAGES_WITHOUT_NAVIGATION = new Set(['Auth/Login', 'Auth/SignUp', 'Groups/Join']);

// Error pages reach guests too, whose navigation would only lead back to the login page.
const isSignedIn = ({ auth }: PageProps) =>
    typeof auth === 'object' && auth !== null && 'user' in auth && auth.user !== null;

const selectLayout = (name: string, page: Page) => {
    if (PAGES_WITHOUT_NAVIGATION.has(name) || !isSignedIn(page.props)) {
        return AuthLayout;
    }

    return AppLayout;
};

void createInertiaApp({
    serverHead: true,
    progress: {
        color: theme.palette.primary.main,
    },
    layout: selectLayout,
    withApp: (app: ReactElement) => (
        <ThemeProvider theme={theme}>
            <GlobalStyles />
            {app}
        </ThemeProvider>
    ),
});

void initAnalytics();
