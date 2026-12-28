import { type ComponentProps, type ReactNode, useId, useState } from 'react';
import { asText, parseNumber, writeNumber } from '../lib/format';
import type { FormField, Option, Values } from '../types';
import Combobox from './Combobox';

interface FieldProps {
    label: string;
    error?: string;
    hint?: string;
    required?: boolean;
    /** Hides the label where a table header already says the same. */
    compact?: boolean;
}

interface ControlProps {
    id: string;
    'aria-invalid': true | undefined;
    'aria-describedby': string | undefined;
}

export function Field({
    label,
    error,
    hint,
    required,
    compact,
    children,
}: FieldProps & { children: (control: ControlProps) => ReactNode }) {
    const id = useId();
    const note = error ?? hint;

    return (
        <div className="min-w-0">
            <label htmlFor={id} className={`mb-1.5 block text-sm font-medium text-ink ${compact ? 'xl:sr-only' : ''}`}>
                {label}
                {required === false && <span className="font-normal text-muted"> (opsional)</span>}
            </label>
            {children({
                id,
                'aria-invalid': error ? true : undefined,
                'aria-describedby': note ? `${id}-note` : undefined,
            })}
            {note && (
                <p id={`${id}-note`} className={`mt-1.5 text-sm ${error ? 'text-danger' : 'text-muted'}`}>
                    {note}
                </p>
            )}
        </div>
    );
}

export function TextField({ label, error, hint, className = '', ...input }: FieldProps & ComponentProps<'input'>) {
    return (
        <Field label={label} error={error} hint={hint}>
            {(control) => <input type="text" {...input} {...control} className={`control ${className}`} />}
        </Field>
    );
}

interface NumberInputProps extends Partial<ControlProps> {
    value: string;
    onChange: (value: string) => void;
    required?: boolean;
    prefix?: string;
}

/** Accepts Indonesian number formatting and reports a plain decimal. */
export function NumberInput({ value, onChange, prefix, ...input }: NumberInputProps) {
    // While someone types, their text stays as it is. Otherwise the value is shown formatted.
    const [typed, setTyped] = useState<string | null>(null);

    return (
        <div className="relative">
            {prefix && (
                <span aria-hidden="true" className="absolute inset-y-0 left-3 flex items-center text-muted">
                    {prefix}
                </span>
            )}
            <input
                {...input}
                type="text"
                inputMode="decimal"
                autoComplete="off"
                value={typed ?? writeNumber(value)}
                onChange={(event) => {
                    setTyped(event.target.value);
                    onChange(parseNumber(event.target.value));
                }}
                onFocus={(event) => event.target.select()}
                onBlur={() => setTyped(null)}
                className={`control text-right tabular-nums ${prefix ? 'pl-10' : ''}`}
            />
        </div>
    );
}

interface AnyFieldProps {
    field: FormField;
    value: unknown;
    onChange: (value: unknown, option?: Option | null) => void;
    error?: string;
    compact?: boolean;
}

/** One input, as the server described it. */
export function AnyField({ field, value, onChange, error, compact }: AnyFieldProps) {
    const text = asText(value);

    if (field.type === 'bool') {
        return (
            <div>
                <label className="flex min-h-11 cursor-pointer items-center gap-3">
                    <input
                        type="checkbox"
                        checked={value === true || value === 'true'}
                        onChange={(event) => onChange(event.target.checked)}
                        className="size-5 accent-carbon"
                    />
                    <span className="font-medium">{field.label}</span>
                </label>
                {(error ?? field.hint) && (
                    <p className={`text-sm ${error ? 'text-danger' : 'text-muted'}`}>{error ?? field.hint}</p>
                )}
            </div>
        );
    }

    return (
        <Field
            label={field.label}
            hint={field.hint}
            error={error}
            required={field.required || compact ? undefined : false}
            compact={compact}
        >
            {(control) => {
                switch (field.type) {
                    case 'select': {
                        const options = field.options ?? [];
                        if (options.length > 12) {
                            return (
                                <Combobox
                                    id={control.id}
                                    describedBy={control['aria-describedby']}
                                    invalid={control['aria-invalid']}
                                    options={options}
                                    value={value}
                                    required={field.required}
                                    onChange={(option) => onChange(option?.value ?? null, option)}
                                />
                            );
                        }

                        return (
                            <select
                                {...control}
                                value={text}
                                required={field.required}
                                onChange={(event) => {
                                    const option = options.find((one) => String(one.value) === event.target.value);
                                    onChange(option?.value ?? null, option ?? null);
                                }}
                                className="control"
                            >
                                <option value="" disabled={field.required}>
                                    {field.required ? 'Pilih…' : 'Tidak dipilih'}
                                </option>
                                {options.map((option) => (
                                    <option key={option.value} value={option.value}>
                                        {option.label}
                                    </option>
                                ))}
                            </select>
                        );
                    }
                    case 'money':
                    case 'qty':
                    case 'percent':
                    case 'integer':
                        return (
                            <NumberInput
                                {...control}
                                value={text}
                                onChange={onChange}
                                required={field.required}
                                prefix={field.type === 'money' && !compact ? 'Rp' : undefined}
                            />
                        );
                    case 'date':
                        return (
                            <input
                                {...control}
                                type="date"
                                value={text}
                                required={field.required}
                                onChange={(event) => onChange(event.target.value)}
                                className="control"
                            />
                        );
                    case 'textarea':
                        return (
                            <textarea
                                {...control}
                                rows={2}
                                value={text}
                                required={field.required}
                                onChange={(event) => onChange(event.target.value)}
                                className="control py-2"
                            />
                        );
                    default:
                        return (
                            <input
                                {...control}
                                type="text"
                                value={text}
                                required={field.required}
                                autoComplete="off"
                                onChange={(event) => onChange(event.target.value)}
                                className={`control ${field.type === 'code' ? 'uppercase' : ''}`}
                            />
                        );
                }
            }}
        </Field>
    );
}

/** What a new record starts with. */
export const defaultsOf = (fields: FormField[]): Values =>
    Object.fromEntries(fields.map((field) => [field.name, field.default ?? (field.type === 'bool' ? false : '')]));
