import { createContext, useContext } from 'react';
import type { ShowToast } from './Toast.types';

export const ToastContext = createContext<ShowToast>(() => {});

export const useToast = () => useContext(ToastContext);
