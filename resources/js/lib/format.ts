import type { ColumnType } from '../types';
import { statusLabel } from './status';

// The server sends decimals as strings, and Intl formats strings without rounding them through a float.
const decimal = (value: string) => value as Intl.StringNumericLiteral;

const quantity = new Intl.NumberFormat('id-ID', { maximumFractionDigits: 4 });
const money = new Intl.NumberFormat('id-ID', {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
    trailingZeroDisplay: 'stripIfInteger',
});
const dateOnly = new Intl.DateTimeFormat('id-ID', { dateStyle: 'medium', timeZone: 'UTC' });
const dateTime = new Intl.DateTimeFormat('id-ID', {
    dateStyle: 'medium',
    timeStyle: 'short',
    timeZone: 'Asia/Jakarta',
});
const monthOnly = new Intl.DateTimeFormat('id-ID', { month: 'long', year: 'numeric', timeZone: 'UTC' });

export const formatQty = (value: string) => quantity.format(decimal(value));
export const formatMoney = (value: string) => money.format(decimal(value));
export const formatIDR = (value: string) =>
    value.startsWith('-') ? `-Rp${formatMoney(value.slice(1))}` : `Rp${formatMoney(value)}`;
export const formatDate = (value: string) => dateOnly.format(new Date(value));
export const formatDateTime = (value: string) => dateTime.format(new Date(value));
export const formatMonth = (value: string) => monthOnly.format(new Date(`${value}-01`));

/** Text for anything the server sends. Objects never reach the page as "[object Object]". */
export function asText(value: unknown): string {
    if (typeof value === 'string') return value;
    if (typeof value === 'number' || typeof value === 'boolean') return String(value);

    return value === null || value === undefined ? '' : JSON.stringify(value);
}

export function format(type: ColumnType, value: unknown): string {
    const text = asText(value);
    if (text === '') return '';

    switch (type) {
        case 'money':
            return formatMoney(text);
        case 'qty':
        case 'percent':
        case 'integer':
            return formatQty(text);
        case 'date':
            return formatDate(text);
        case 'datetime':
            return formatDateTime(text);
        case 'status':
            return statusLabel(text);
        case 'bool':
            return text === 'true' ? 'Ya' : 'Tidak';
        default:
            return text;
    }
}

export const isNumeric = (type: ColumnType) => type === 'money' || type === 'qty' || type === 'percent';

/**
 * Reads a number the way it is written in Indonesia, so "1.500" is 1500 and "1.500,25" is 1500.25.
 * Text that isn't a number is returned as typed, so the server can reject it.
 */
export function parseNumber(text: string): string {
    const value = text.trim().replace('−', '-');

    if (/^-?\d{1,3}(\.\d{3})+(,\d+)?$/.test(value)) {
        return value.replaceAll('.', '').replace(',', '.');
    }

    return value.replace(/^(-?\d+),(\d+)$/, '$1.$2');
}

/** Writes a parsed number with Indonesian separators, or returns text that isn't a number unchanged. */
export function writeNumber(value: string): string {
    const match = /^(-?)(\d+)(?:\.(\d+))?$/.exec(value);
    if (!match) return value;

    const whole = match[2].replace(/\B(?=(\d{3})+$)/g, '.');
    const fraction = match[3]?.replace(/0+$/, '');

    return match[1] + (fraction ? `${whole},${fraction}` : whole);
}
