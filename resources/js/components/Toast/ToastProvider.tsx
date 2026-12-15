import { CheckCircle, Error as ErrorIcon } from '@mui/icons-material';
import { Alert, Snackbar, Typography } from '@mui/material';
import { router, usePage } from '@inertiajs/react';
import { type PropsWithChildren, useCallback, useEffect, useState } from 'react';
import { styles } from './Toast.styles';
import { ToastSeverity, type ShowToast, type ToastState } from './Toast.types';
import { ToastContext } from './ToastContext';

const TOAST_DURATION_MS = 4000;

/** Shows the server's flashed `toast` and messages the page raises itself, such as a rejected vote. */
export const ToastProvider = ({ children }: PropsWithChildren) => {
    const { flash } = usePage();
    const [toast, setToast] = useState<ToastState>(() => ({
        isOpen: typeof flash.toast === 'string',
        message: typeof flash.toast === 'string' ? flash.toast : '',
        severity: ToastSeverity.SUCCESS,
    }));

    const showToast = useCallback<ShowToast>((message, severity = ToastSeverity.SUCCESS) => {
        setToast({ isOpen: true, message, severity });
    }, []);

    useEffect(
        () =>
            router.on('flash', ({ detail }) => {
                if (typeof detail.flash.toast === 'string') {
                    showToast(detail.flash.toast);
                }
            }),
        [showToast],
    );

    const closeToast = () => setToast((current) => ({ ...current, isOpen: false }));
    const isError = toast.severity === ToastSeverity.ERROR;

    return (
        <ToastContext.Provider value={showToast}>
            {children}
            <Snackbar open={toast.isOpen} autoHideDuration={TOAST_DURATION_MS} onClose={closeToast} sx={styles.toast}>
                <Alert severity={toast.severity} sx={styles.alert} icon={isError ? <ErrorIcon /> : <CheckCircle />}>
                    <Typography variant="body1" sx={styles.message}>
                        {toast.message}
                    </Typography>
                </Alert>
            </Snackbar>
        </ToastContext.Provider>
    );
};
