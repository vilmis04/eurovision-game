import dayjs from 'dayjs';

const formatTwoDigits = (time: number) => String(time).padStart(2, '0');

export const calculateRemainingTime = (endTime: string | null) => {
    if (endTime === null) {
        return '';
    }

    const remainingSeconds = dayjs(endTime).diff(dayjs(), 'seconds');
    if (remainingSeconds < 0) {
        return '';
    }

    return `${formatTwoDigits(Math.floor(remainingSeconds / 60))}:${formatTwoDigits(remainingSeconds % 60)}`;
};
