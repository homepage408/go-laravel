import { router, useForm, usePage } from '@inertiajs/react';
import { useState } from 'react';
import Button from '../components/Button';
import Combobox from '../components/Combobox';
import Dialog from '../components/Dialog';
import Empty from '../components/Empty';
import { Field } from '../components/Field';
import FileForm from '../components/FileForm';
import AppLayout from '../layouts/AppLayout';
import { asText, formatDate, formatIDR } from '../lib/format';
import type { Option, Row } from '../types';

interface Props {
    accounts: { id: number; name: string }[];
    bank: { id: number; name: string };
    statement: Row[] | null;
    ledger: Row[] | null;
    matched: Row[] | null;
    summary: { ledger: string; statement: string };
    others: Option[];
}

export default function Bank({ accounts, bank, statement, ledger, matched, summary, others }: Props) {
    const { errors } = usePage().props;
    const [selected, setSelected] = useState<string>();
    const [booking, setBooking] = useState<Row>();
    const lines = statement ?? [];
    const line = lines.find((one) => asText(one.id) === selected);
    // Lines with the same amount come first, because those are what someone looks for.
    const entries = (ledger ?? []).toSorted((a, b) => Number(sameAmount(b, line)) - Number(sameAmount(a, line)));
    const match = (id: string, journalLine: number) =>
        router.put(
            `/bank/${bank.id}/lines/${id}`,
            { journal_line_id: journalLine },
            { preserveScroll: true, onSuccess: () => setSelected(undefined) },
        );

    return (
        <AppLayout title="Rekonsiliasi bank">
            <div className="mb-7 flex flex-wrap items-end justify-between gap-x-10 gap-y-5">
                <Field label="Rekening">
                    {(control) => (
                        <select
                            {...control}
                            value={bank.id}
                            onChange={(event) => router.get('/bank', { account: event.target.value })}
                            className="control w-auto"
                        >
                            {accounts.map((account) => (
                                <option key={account.id} value={account.id}>
                                    {account.name}
                                </option>
                            ))}
                        </select>
                    )}
                </Field>
                <dl className="flex flex-wrap gap-x-10 gap-y-2">
                    {[
                        ['Saldo buku', summary.ledger],
                        ['Jumlah mutasi bank', summary.statement],
                    ].map(([label, value]) => (
                        <div key={label}>
                            <dt className="text-sm text-muted">{label}</dt>
                            <dd className="heading text-xl tabular-nums">{formatIDR(asText(value))}</dd>
                        </div>
                    ))}
                </dl>
            </div>

            <div className="mb-8 rounded border border-line bg-white px-5 py-4">
                <p className="mb-3 text-muted">
                    Unggah mutasi rekening (CSV atau Excel) dengan kolom Tanggal, Keterangan, dan Jumlah, atau Debit dan
                    Kredit. Baris yang sudah pernah dibaca dilewati.
                </p>
                <FileForm
                    key={bank.id}
                    action={`/bank/${bank.id}/statements`}
                    label="Baca mutasi"
                    accept=".csv,.xlsx"
                />
            </div>

            {Object.entries(errors)
                .filter(([name]) => name !== 'file' && name !== 'account_id')
                .map(([name, message]) => (
                    <p key={name} role="alert" className="mb-5 rounded bg-ply-pink px-4 py-3 font-medium">
                        {message}
                    </p>
                ))}

            <div className="grid items-start gap-8 xl:grid-cols-2">
                <section aria-labelledby="mutasi">
                    <h2 id="mutasi" className="heading text-xl">
                        Mutasi belum cocok
                    </h2>
                    <p className="mt-1 mb-3 text-sm text-muted">Pilih satu, lalu pilih pasangannya di buku.</p>
                    {lines.length === 0 ? (
                        <div className="rounded border border-line bg-white px-6 py-8">
                            <Empty title="Semua mutasi sudah cocok" />
                        </div>
                    ) : (
                        <ul className="divide-y divide-line rounded border border-line bg-white">
                            {lines.map((one) => {
                                const id = asText(one.id);
                                const active = id === selected;

                                return (
                                    <li key={id} className={active ? 'bg-ply-yellow' : ''}>
                                        <button
                                            type="button"
                                            aria-pressed={active}
                                            onClick={() => setSelected(active ? undefined : id)}
                                            className="block w-full cursor-pointer px-4 pt-3 pb-2 text-left"
                                        >
                                            <Line row={one} />
                                        </button>
                                        {active && (
                                            <div className="px-4 pb-3">
                                                <Button variant="outline" onClick={() => setBooking(one)}>
                                                    Belum dibukukan, buat jurnal
                                                </Button>
                                            </div>
                                        )}
                                    </li>
                                );
                            })}
                        </ul>
                    )}
                </section>
                <section aria-labelledby="buku">
                    <h2 id="buku" className="heading text-xl">
                        Di buku, belum ada di bank
                    </h2>
                    <p className="mt-1 mb-3 text-sm text-muted">
                        {line ? 'Jumlah yang sama ada di atas.' : 'Transaksi yang belum muncul di mutasi.'}
                    </p>
                    {entries.length === 0 ? (
                        <div className="rounded border border-line bg-white px-6 py-8">
                            <Empty title="Semua transaksi sudah cocok" />
                        </div>
                    ) : (
                        <ul className="divide-y divide-line rounded border border-line bg-white">
                            {entries.map((entry) => (
                                <li key={asText(entry.id)} className="flex items-center gap-3 px-4 py-3">
                                    <div className="min-w-0 flex-1">
                                        <Line row={entry} />
                                    </div>
                                    {line && sameAmount(entry, line) && (
                                        <Button onClick={() => match(asText(line.id), Number(entry.id))}>
                                            Cocokkan
                                        </Button>
                                    )}
                                </li>
                            ))}
                        </ul>
                    )}
                </section>
            </div>

            {matched && matched.length > 0 && (
                <details className="mt-8 rounded border border-line bg-white">
                    <summary className="cursor-pointer px-5 py-3 font-semibold">Terakhir dicocokkan</summary>
                    <ul className="divide-y divide-line border-t border-line">
                        {matched.map((one) => (
                            <li key={asText(one.id)} className="flex items-center gap-3 px-5 py-2.5">
                                <div className="min-w-0 flex-1">
                                    <Line row={one} />
                                </div>
                                <Button variant="quiet" onClick={() => match(asText(one.id), 0)}>
                                    Lepas
                                </Button>
                            </li>
                        ))}
                    </ul>
                </details>
            )}
            {booking && <Book bank={bank.id} line={booking} others={others} onClose={() => setBooking(undefined)} />}
        </AppLayout>
    );
}

const sameAmount = (a: Row, b?: Row) => b !== undefined && Number(a.amount) === Number(b.amount);

function Line({ row }: { row: Row }) {
    return (
        <span className="flex flex-wrap items-baseline justify-between gap-x-4">
            <span className="min-w-0">
                <span className="block break-words">{asText(row.description)}</span>
                <span className="text-sm text-muted">
                    {formatDate(asText(row.entry_date))}
                    {row.number !== undefined && <span className="code ml-3">{asText(row.number)}</span>}
                </span>
            </span>
            <span className="shrink-0 font-semibold tabular-nums">{formatIDR(asText(row.amount))}</span>
        </span>
    );
}

function Book({ bank, line, others, onClose }: { bank: number; line: Row; others: Option[]; onClose: () => void }) {
    const { data, setData, post, processing, errors } = useForm<{ account_id: number | null }>({ account_id: null });

    return (
        <Dialog title="Buat jurnal" onClose={onClose}>
            <form
                onSubmit={(event) => {
                    event.preventDefault();
                    post(`/bank/${bank}/lines/${asText(line.id)}/journal`);
                }}
                className="mt-3 space-y-4"
            >
                <Line row={line} />
                <Field
                    label="Akun lawan"
                    hint="Misalnya biaya admin bank atau pendapatan bunga."
                    error={Object.values(errors)[0]}
                >
                    {(control) => (
                        <Combobox
                            id={control.id}
                            describedBy={control['aria-describedby']}
                            invalid={control['aria-invalid']}
                            options={others}
                            value={data.account_id}
                            onChange={(option) => setData('account_id', option ? Number(option.value) : null)}
                        />
                    )}
                </Field>
                <div className="flex gap-2">
                    <Button type="submit" disabled={processing || data.account_id === null}>
                        Buat draf
                    </Button>
                    <Button variant="quiet" onClick={onClose}>
                        Batal
                    </Button>
                </div>
            </form>
        </Dialog>
    );
}
