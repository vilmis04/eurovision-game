import { useCallback } from 'react';
import { ToastSeverity } from '@/components/Toast/Toast.types';
import { useToast } from '@/components/Toast/ToastContext';

export const useCopyInviteLink = () => {
    const showToast = useToast();

    return useCallback(
        async (inviteUrl: string) => {
            try {
                await navigator.clipboard.writeText(inviteUrl);
                showToast('Invite link copied.');
            } catch {
                showToast('Failed to copy invite link.', ToastSeverity.ERROR);
            }
        },
        [showToast],
    );
};
