const UNITS: string[] = ['B/s', 'KB/s', 'MB/s', 'GB/s', 'TB/s'];

const calculateIndex = (value: number): number => {
    return Math.floor(Math.log(value) / Math.log(1024));
};

const getSafeIndex = (value: number): number => {
    if (value === 0) {
        return 0;
    }
    return calculateIndex(value);
};

export const formatSpeed = (bps: number = 0): string => {
    const index: number = getSafeIndex(bps);
    const size: number = bps / Math.pow(1024, index);
    return `${size.toFixed(1)} ${UNITS[index]}`;
};