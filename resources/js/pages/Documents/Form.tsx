import { router } from '@inertiajs/react';
import { useRef, useState } from 'react';
import Button from '../../components/Button';
import ButtonLink from '../../components/ButtonLink';
import { AnyField } from '../../components/Field';
import AppLayout from '../../layouts/AppLayout';
import { asText, formatDate, formatIDR, formatQty } from '../../lib/format';
import type { FormField, Option, Values } from '../../types';

interface Props {
    kind: { slug: string; name: string; href: string };
    document: Values & { id: number };
    title: string;
    party: string;
    fields: FormField[];
    columns: FormField[];
    overrides: string[];
    lines: Values[];
    sources: number[] | null;
    formKey: string;
    pickable: { name: string; href: string }[] | null;
    canAddLines: boolean;
    hasLines: boolean;
}

interface Line extends Values {
    key: number;
}

const amounts = new Set(['money', 'qty', 'percent']);

export default function DocumentForm(props: Props) {
    const {
        kind,
        document,
        title,
        party,
        fields,
        columns,
        overrides,
        sources,
        formKey,
        pickable,
        canAddLines,
        hasLines,
    } = props;
    const nextKey = useRef(0);
    const lineOf = (values: Values): Line => ({ ...values, key: nextKey.current++ });
    const blank = () =>
        lineOf({
            id: 0,
            ...Object.fromEntries(columns.map((column) => [column.name, column.name === 'qty' ? '1' : ''])),
        });

    const [header, setHeader] = useState<Values>(() =>
        Object.fromEntries(
            fields.map((field) => {
                const value = document[field.name] ?? '';

                return [
                    field.name,
                    field.name === 'variant' && value === ''
                        ? 'correction'
                        : field.name === 'total' && value === '0'
                          ? ''
                          : value,
                ];
            }),
        ),
    );
    const [lines, setLines] = useState<Line[]>(() => {
        const initial = props.lines.map(lineOf);

        return initial.length === 0 && canAddLines && hasLines
            ? kind.slug === 'journal'
                ? [blank(), blank()]
                : [blank()]
            : initial;
    });
    const [errors, setErrors] = useState<Record<string, string>>({});
    const [sending, setSending] = useState<'draft' | 'submit'>();

    const change = (key: number, name: string, value: unknown, option?: Option | null) =>
        setLines((current) =>
            current.map((line) => {
                if (line.key !== key) return line;
                const next = { ...line, [name]: value };
                if (name === 'product_id' && option) {
                    // A product brings its own unit, price, and tax.
                    for (const column of columns) {
                        if (['uom_id', 'unit_price', 'tax_code_id'].includes(column.name)) {
                            next[column.name] = option[column.name] ?? '';
                        }
                    }
                    next.account_id = '';
                }
                if (name === 'account_id' && value) next.product_id = '';

                return next;
            }),
        );

    const send = (submit: boolean) => {
        const clean = (values: Values, described: FormField[]) =>
            Object.fromEntries(
                described.map(({ name, type }) => {
                    const value = values[name];
                    if (value !== '' && value !== null && value !== undefined) return [name, value];

                    return [
                        name,
                        amounts.has(type) && !['unit_price', 'counted_qty'].includes(name)
                            ? '0'
                            : type === 'text' || type === 'textarea'
                              ? ''
                              : null,
                    ];
                }),
            );
        const payload = {
            ...clean(header, fields),
            // Fields that the source or the party decides aren't on the form.
            vendor_id: header.vendor_id || document.vendor_id || null,
            customer_id: header.customer_id || document.customer_id || null,
            branch_id: header.branch_id || document.branch_id || null,
            warehouse_id: header.warehouse_id || document.warehouse_id || null,
            sources: sources ?? [],
            form_key: formKey,
            submit,
            lines: hasLines
                ? lines
                      .filter((line) => !isEmpty(line, columns))
                      .map((line) => ({
                          ...clean(line, columns),
                          id: line.id ?? 0,
                          source_line_id: line.source_line_id ?? null,
                          target_id: line.target_id ?? null,
                      }))
                : [],
        };
        const options = {
            preserveState: true,
            preserveScroll: true,
            onStart: () => setSending(submit ? 'submit' : 'draft'),
            onFinish: () => setSending(undefined),
            onError: (failed: Record<string, string>) => {
                setErrors(failed);
                requestAnimationFrame(() =>
                    window.document
                        .querySelector<HTMLElement>('[role=alert], [aria-invalid=true]')
                        ?.scrollIntoView({ block: 'center' }),
                );
            },
        };
        // The server checks every field again, so the loose shape is fine here.
        const body = payload as unknown as Record<string, string>;
        if (document.id) router.put(`${kind.href}/${document.id}`, body, options);
        else router.post(kind.href, body, options);
    };

    const known = new Set(fields.map((field) => field.name));
    const other = Object.entries(errors).filter(([name]) => !known.has(name));

    return (
        <AppLayout
            title={title}
            parent={{ label: kind.name, href: kind.href }}
            action={
                pickable?.[0] && (
                    <ButtonLink variant="quiet" href={pickable[0].href}>
                        Ambil dari {pickable[0].name.toLowerCase()}
                    </ButtonLink>
                )
            }
        >
            <form
                onSubmit={(event) => {
                    event.preventDefault();
                    send(true);
                }}
                className="space-y-8"
            >
                {party && <p className="heading text-xl">{party}</p>}

                <div className="grid gap-x-6 gap-y-5 sm:grid-cols-2 xl:grid-cols-3">
                    {fields.map((field) => (
                        <div
                            key={field.name}
                            className={field.type === 'textarea' ? 'sm:col-span-2 xl:col-span-3' : ''}
                        >
                            <AnyField
                                field={field}
                                value={header[field.name]}
                                error={errors[field.name]}
                                onChange={(value) => setHeader((current) => ({ ...current, [field.name]: value }))}
                            />
                        </div>
                    ))}
                </div>

                {kind.slug === 'stock_count' && !document.id && (
                    <p className="rounded bg-ply-yellow px-4 py-3">
                        Simpan draf dulu. Daftar barang di gudang ini dibekukan saat itu, lalu isi hasil hitungnya.
                    </p>
                )}

                {hasLines && (
                    <section aria-labelledby="baris">
                        <h2 id="baris" className="heading mb-3 text-xl">
                            {columns.some((column) => column.name === 'amount') ? 'Alokasi' : 'Baris'}
                        </h2>
                        {lines.length === 0 ? (
                            <p className="rounded border border-line bg-white px-6 py-8 text-muted">
                                Tidak ada yang tersisa untuk diproses.
                            </p>
                        ) : (
                            <ol className="divide-y divide-line rounded border border-line bg-white">
                                {lines.map((line, index) => (
                                    <LineRow
                                        key={line.key}
                                        line={line}
                                        index={index}
                                        columns={columns}
                                        overrides={overrides}
                                        onChange={(name, value, option) => change(line.key, name, value, option)}
                                        onRemove={
                                            canAddLines || line.source_line_id
                                                ? () =>
                                                      setLines((current) =>
                                                          current.filter((one) => one.key !== line.key),
                                                      )
                                                : undefined
                                        }
                                    />
                                ))}
                            </ol>
                        )}
                        <div className="mt-3 flex flex-wrap items-center justify-between gap-4">
                            {canAddLines ? (
                                <Button variant="outline" onClick={() => setLines((current) => [...current, blank()])}>
                                    Tambah baris
                                </Button>
                            ) : (
                                <span />
                            )}
                            <Summary lines={lines} columns={columns} />
                        </div>
                    </section>
                )}

                {other.length > 0 && (
                    <div role="alert" className="rounded bg-ply-pink px-4 py-3 font-medium">
                        {other.map(([name, message]) => (
                            <p key={name}>{message}</p>
                        ))}
                    </div>
                )}

                <div className="flex flex-wrap gap-2 border-t border-line pt-5">
                    {!(kind.slug === 'stock_count' && !document.id) && (
                        <Button type="submit" disabled={sending !== undefined}>
                            {sending === 'submit' ? 'Mengajukan…' : 'Simpan dan ajukan'}
                        </Button>
                    )}
                    <Button variant="outline" onClick={() => send(false)} disabled={sending !== undefined}>
                        {sending === 'draft' ? 'Menyimpan…' : 'Simpan draf'}
                    </Button>
                </div>
            </form>
        </AppLayout>
    );
}

/** Leaves out rows that someone added but never filled in. */
const isEmpty = (line: Line, columns: FormField[]) =>
    !line.id &&
    !line.source_line_id &&
    !line.target_id &&
    columns.every((column) => column.name === 'qty' || asText(line[column.name]) === '');

interface LineRowProps {
    line: Line;
    index: number;
    columns: FormField[];
    overrides: string[];
    onChange: (name: string, value: unknown, option?: Option | null) => void;
    onRemove?: () => void;
}

function LineRow({ line, index, columns, overrides, onChange, onRemove }: LineRowProps) {
    const fixed = Boolean(line.source_line_id) || Boolean(line.target_id) || line.system_qty !== undefined;
    const editable = columns.filter((column) => !line.source_line_id || overrides.includes(column.name));
    const fields = editable.filter((column) => !fixed || column.name !== 'description' || line.source_line_id);

    return (
        <li className="px-4 py-4 sm:px-5">
            <fieldset>
                <legend className="sr-only">Baris {index + 1}</legend>
                {fixed && (
                    <div className="mb-3 flex flex-wrap items-baseline gap-x-5 gap-y-1">
                        <span className="font-semibold">{asText(line.label) || asText(line.description)}</span>
                        <span className="text-sm text-muted">{about(line)}</span>
                    </div>
                )}
                <div className="grid grid-cols-2 gap-x-3 gap-y-3 md:grid-cols-4 xl:grid-cols-6">
                    {fields.map((field) => (
                        <div
                            key={field.name}
                            className={
                                field.name === 'product_id' ||
                                field.name === 'account_id' ||
                                field.name === 'description'
                                    ? 'col-span-2 xl:col-span-3'
                                    : field.name === 'debit' || field.name === 'credit' || field.name === 'amount'
                                      ? 'xl:col-span-2'
                                      : ''
                            }
                        >
                            <AnyField
                                field={{ ...field, options: optionsFor(field, line, columns) }}
                                value={line[field.name]}
                                compact
                                onChange={(value, option) => onChange(field.name, value, option)}
                            />
                        </div>
                    ))}
                    {line.target_id !== null && line.target_id !== undefined && (
                        <Button
                            variant="quiet"
                            onClick={() => onChange('amount', asText(line.left))}
                            className="self-end"
                        >
                            Isi penuh
                        </Button>
                    )}
                    {onRemove && (
                        <Button
                            variant="quiet"
                            onClick={onRemove}
                            aria-label={`Hapus baris ${index + 1}`}
                            className="self-end justify-self-start"
                        >
                            Hapus
                        </Button>
                    )}
                </div>
            </fieldset>
        </li>
    );
}

function about(line: Line): string {
    const uom = asText(line.uom);
    const parts: string[] = [];
    if (line.origin) parts.push(asText(line.origin));
    if (line.reference) parts.push(asText(line.reference));
    if (line.note) parts.push('Nota retur, mengurangi yang dibayar');
    if (line.due_date) parts.push(`Jatuh tempo ${formatDate(asText(line.due_date))}`);
    if (line.left !== undefined) {
        parts.push(`Sisa ${line.target_id ? formatIDR(asText(line.left)) : `${formatQty(asText(line.left))} ${uom}`}`);
    }
    if (line.system_qty !== undefined) parts.push(`Di sistem ${formatQty(asText(line.system_qty))} ${uom}`);

    return parts.join(', ');
}

/** A line only offers the product's own unit and the ones it can be converted from. */
function optionsFor(field: FormField, line: Line, columns: FormField[]) {
    if (field.name !== 'uom_id') return field.options;
    const product = columns
        .find((column) => column.name === 'product_id')
        ?.options?.find((option) => String(option.value) === asText(line.product_id));
    if (!product) return field.options;
    const allowed = [product.uom_id, ...((product.other_uoms as number[] | null) ?? [])];

    return field.options?.filter((option) => allowed.includes(option.value));
}

/** Adds up what is on screen. The server works out taxes and has the final word. */
function Summary({ lines, columns }: { lines: Line[]; columns: FormField[] }) {
    const has = (name: string) => columns.some((column) => column.name === name);
    const number = (value: unknown) => Number(asText(value)) || 0;
    const total = (value: (line: Line) => number) => lines.reduce((sum, line) => sum + value(line), 0).toFixed(2);

    if (has('debit')) {
        const debit = total((line) => number(line.debit));
        const credit = total((line) => number(line.credit));

        return (
            <p className="font-medium tabular-nums">
                Debit {formatIDR(debit)}, kredit {formatIDR(credit)}
                {debit !== credit && <span className="ml-3 rounded-[3px] bg-ply-pink px-2 py-0.5">Belum seimbang</span>}
            </p>
        );
    }
    if (has('amount')) {
        return (
            <p className="font-medium tabular-nums">
                Uang untuk alokasi{' '}
                {formatIDR(total((line) => (line.note ? -1 : 1) * number(line.amount) - number(line.withheld)))}
            </p>
        );
    }
    if (has('unit_price')) {
        return (
            <p className="font-medium tabular-nums">
                Subtotal{' '}
                {formatIDR(
                    total(
                        (line) =>
                            number(line.qty) * number(line.unit_price) * (1 - number(line.discount_percent) / 100),
                    ),
                )}
                <span className="ml-2 text-sm font-normal text-muted">Pajak dihitung saat disimpan.</span>
            </p>
        );
    }

    return null;
}
