import { type ComponentProps, type ReactNode, useId, useState } from 'react';
import { parseNumber, writeNumber } from '../lib/format';

interface FieldProps {
    label: string;
    error?: string;
    hint?: string;
}

interface ControlProps {
    id: string;
    'aria-invalid': true | undefined;
    'aria-describedby': string | undefined;
}

function Field({ label, error, hint, children }: FieldProps & { children: (control: ControlProps) => ReactNode }) {
    const id = useId();
    const note = error ?? hint;

    return (
        <div>
            <label htmlFor={id} className="mb-1.5 block text-sm font-medium text-ink">
                {label}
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

export function SelectField({
    label,
    error,
    hint,
    placeholder,
    children,
    ...select
}: FieldProps & { placeholder: string } & ComponentProps<'select'>) {
    return (
        <Field label={label} error={error} hint={hint}>
            {(control) => (
                <select defaultValue="" {...select} {...control} className="control">
                    <option value="" disabled>
                        {placeholder}
                    </option>
                    {children}
                </select>
            )}
        </Field>
    );
}

interface NumberFieldProps extends FieldProps {
    name: string;
    defaultValue?: string;
    prefix?: string;
    required?: boolean;
}

/** Accepts Indonesian number formatting and submits a plain decimal. */
export function NumberField({ label, error, hint, name, defaultValue = '', prefix, required }: NumberFieldProps) {
    const [text, setText] = useState(() => writeNumber(defaultValue));

    return (
        <Field label={label} error={error} hint={hint}>
            {(control) => (
                <div className="relative">
                    <input type="hidden" name={name} value={parseNumber(text)} />
                    {prefix && (
                        <span aria-hidden="true" className="absolute inset-y-0 left-3 flex items-center text-muted">
                            {prefix}
                        </span>
                    )}
                    <input
                        {...control}
                        type="text"
                        inputMode="decimal"
                        autoComplete="off"
                        required={required}
                        value={text}
                        onChange={(event) => setText(event.target.value)}
                        onBlur={() => setText(writeNumber(parseNumber(text)))}
                        className={`control text-right tabular-nums ${prefix ? 'pl-10' : ''}`}
                    />
                </div>
            )}
        </Field>
    );
}

interface ChoiceFieldProps<T extends string> {
    label: string;
    name: string;
    value: T;
    onChange: (value: T) => void;
    options: { value: T; label: string }[];
}

export function ChoiceField<T extends string>({ label, name, value, onChange, options }: ChoiceFieldProps<T>) {
    return (
        <fieldset>
            <legend className="mb-1.5 text-sm font-medium text-ink">{label}</legend>
            <div className="flex rounded border border-control bg-white p-0.5">
                {options.map((option) => (
                    <label
                        key={option.value}
                        className="flex min-h-9 flex-1 cursor-pointer items-center justify-center rounded-[3px] text-sm font-medium text-muted transition-colors duration-120 has-checked:bg-carbon has-checked:text-white has-focus-visible:outline-2 has-focus-visible:outline-offset-2 has-focus-visible:outline-carbon pointer-coarse:min-h-11"
                    >
                        <input
                            type="radio"
                            name={name}
                            value={option.value}
                            checked={value === option.value}
                            onChange={() => onChange(option.value)}
                            className="sr-only"
                        />
                        {option.label}
                    </label>
                ))}
            </div>
        </fieldset>
    );
}
