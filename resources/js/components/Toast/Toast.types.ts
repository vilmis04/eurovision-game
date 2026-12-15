export enum ToastSeverity {
    SUCCESS = 'success',
    ERROR = 'error',
}

export type ShowToast = (message: string, severity?: ToastSeverity) => void;

export interface ToastState {
    isOpen: boolean;
    message: string;
    severity: ToastSeverity;
}
