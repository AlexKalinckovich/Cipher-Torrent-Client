const UINT32_BITS = 32;
const UINT32_RANGE: number = 2 ** UINT32_BITS;        // 4_294_967_296
const UINT8_RANGE: number = 2 ** 8;                   // 256
const HEX_RADIX = 16;
const BIT_COUNT_IN_BYTE: number = UINT32_BITS / 4;    // 8
const HEX_PAD_CHAR = '0';
const IPV4_OCTET_COUNT = 4;
const SINGLE = 1;

const randomUint32 = (): number => {
    const array = new Uint32Array(SINGLE);
    crypto.getRandomValues(array);
    return array[0];
};

export const randomInt = (max: number): number => randomUint32() % max;

export const randomFloat = (): number => randomUint32() / UINT32_RANGE;

export const randomHex = (length: number): string => {
    const array = new Uint32Array(Math.ceil(length / BIT_COUNT_IN_BYTE));
    crypto.getRandomValues(array);
    return Array.from(array, (value: number): string =>
        value.toString(HEX_RADIX).padStart(BIT_COUNT_IN_BYTE, HEX_PAD_CHAR),
    )
        .join('')
        .substring(0, length)
        .toUpperCase();
};

export const randomIp = (): string => {
    const array = new Uint32Array(IPV4_OCTET_COUNT);
    crypto.getRandomValues(array);
    return Array.from(array, (value: number): number => value % UINT8_RANGE).join('.');
};