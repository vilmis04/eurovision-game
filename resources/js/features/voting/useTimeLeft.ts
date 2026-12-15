import { useEffect, useState } from 'react';
import { calculateRemainingTime } from './calculateRemainingTime';

const TICK_MS = 1000;

export const useTimeLeft = (endTime: string | null) => {
    const [timeLeft, setTimeLeft] = useState(() => calculateRemainingTime(endTime));

    useEffect(() => {
        setTimeLeft(calculateRemainingTime(endTime));
        if (endTime === null) {
            return;
        }

        const timer = setInterval(() => setTimeLeft(calculateRemainingTime(endTime)), TICK_MS);

        return () => clearInterval(timer);
    }, [endTime]);

    return timeLeft;
};
