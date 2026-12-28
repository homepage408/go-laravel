// The server sends decimals as strings, and Intl formats strings without rounding them through a float.
const decimal = (value: string) => value as Intl.StringNumericLiteral;

const quantity = new Intl.NumberFormat('id-ID', { maximumFractionDigits: 4 });
const rupiah = new Intl.NumberFormat('id-ID', {
    style: 'currency',
    currency: 'IDR',
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
    trailingZeroDisplay: 'stripIfInteger',
});
const dateTime = new Intl.DateTimeFormat('id-ID', { dateStyle: 'medium', timeStyle: 'short' });

export const formatQty = (value: string) => quantity.format(decimal(value));
export const formatIDR = (value: string) => rupiah.format(decimal(value));
export const formatDateTime = (value: string) => dateTime.format(new Date(value));

/**
 * Reads a number the way it is written in Indonesia, so "1.500" is 1500 and "1.500,25" is 1500.25.
 * Text that isn't a number is returned as typed, so the server can reject it.
 */
export function parseNumber(text: string): string {
    const value = text.trim();

    if (/^\d{1,3}(\.\d{3})+(,\d+)?$/.test(value)) {
        return value.replaceAll('.', '').replace(',', '.');
    }

    return value.replace(/^(\d+),(\d+)$/, '$1.$2');
}

/** Writes a parsed number with Indonesian separators, or returns text that isn't a number unchanged. */
export function writeNumber(value: string): string {
    const match = /^(\d+)(?:\.(\d+))?$/.exec(value);
    if (!match) return value;

    const whole = match[1].replace(/\B(?=(\d{3})+$)/g, '.');

    return match[2] ? `${whole},${match[2]}` : whole;
}
