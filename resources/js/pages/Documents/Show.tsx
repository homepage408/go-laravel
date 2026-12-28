import { router, useForm } from '@inertiajs/react';
import { type FormEvent, useState } from 'react';
import Button from '../../components/Button';
import ButtonLink from '../../components/ButtonLink';
import Dialog from '../../components/Dialog';
import { TextField } from '../../components/Field';
import ServerTable from '../../components/ServerTable';
import Status from '../../components/Status';
import AppLayout from '../../layouts/AppLayout';
import { asText, format, formatDate, formatDateTime, formatIDR, formatMoney } from '../../lib/format';
import { actionLabel } from '../../lib/history';
import type { ColumnType, Row, TableData } from '../../types';

interface Fact {
    label: string;
    value: unknown;
    type: ColumnType;
}

interface Action {
    name: string;
    label: string;
    style: 'primary' | 'danger' | 'quiet';
    asks?: string[];
    explain?: string;
}

interface Props {
    kind: { name: string; href: string };
    document: { id: number; number: string; status: string; hold_reason: string | null; revision: number };
    facts: Fact[];
    items: TableData;
    allocations: TableData | null;
    totals: Fact[] | null;
    actions: Action[];
    canEdit: boolean;
    canAttach: boolean;
    next: { label: string; href: string }[];
    related: Row[];
    approvals: Row[];
    history: Row[];
    attachments: Row[];
    journal: Row[] | null;
    today: string;
}

export default function DocumentShow(props: Props) {
    const { kind, document, facts, items, allocations, totals, actions, canEdit, canAttach, next, today } = props;
    const { related, approvals, history, attachments, journal } = props;
    const [asking, setAsking] = useState<Action>();
    const [error, setError] = useState<string>();
    const [busy, setBusy] = useState(false);
    const url = `${kind.href}/${document.id}`;

    const run = (action: Action) => {
        if (action.asks?.length) {
            setAsking(action);

            return;
        }
        router.post(
            `${url}/transitions`,
            { action: action.name },
            {
                preserveScroll: true,
                preserveState: true,
                onStart: () => {
                    setBusy(true);
                    setError(undefined);
                },
                onFinish: () => setBusy(false),
                onError: (errors) => {
                    setError(Object.values(errors)[0]);
                    window.scrollTo({ top: 0 });
                },
            },
        );
    };

    return (
        <AppLayout
            title={document.number}
            parent={{ label: kind.name, href: kind.href }}
            action={
                <>
                    <ButtonLink variant="quiet" href={`${url}/print`} download>
                        Unduh PDF
                    </ButtonLink>
                    {canEdit && (
                        <ButtonLink variant="quiet" href={`${url}/edit`}>
                            Ubah
                        </ButtonLink>
                    )}
                </>
            }
        >
            <div className="mb-6 flex flex-wrap items-center gap-x-4 gap-y-2">
                <Status value={document.status} />
                {document.revision > 0 && <span className="text-sm text-muted">Revisi {document.revision}</span>}
                {document.hold_reason && document.status === 'held' && (
                    <span className="font-medium">{document.hold_reason}</span>
                )}
            </div>

            {error && (
                <p role="alert" className="mb-6 rounded bg-ply-pink px-4 py-3 font-medium">
                    {error}
                </p>
            )}

            {(actions.length > 0 || next.length > 0) && (
                <div className="mb-8 flex flex-wrap gap-2">
                    {actions.map((action) => (
                        <Button
                            key={action.name}
                            variant={
                                action.style === 'quiet' ? 'outline' : action.style === 'danger' ? 'quiet' : 'primary'
                            }
                            className={action.style === 'danger' ? 'text-danger hover:text-danger-deep' : ''}
                            disabled={busy}
                            onClick={() => run(action)}
                        >
                            {action.label}
                        </Button>
                    ))}
                    {next.map((step) => (
                        <ButtonLink key={step.href} variant="quiet" href={step.href}>
                            {step.label}
                        </ButtonLink>
                    ))}
                </div>
            )}

            <div className="grid gap-x-10 gap-y-9 xl:grid-cols-[1fr_19rem]">
                <div className="min-w-0 space-y-8">
                    <dl className="grid gap-x-8 sm:grid-cols-2">
                        {facts.map((fact) => (
                            <div key={fact.label} className="flex justify-between gap-4 border-b border-line py-2">
                                <dt className="text-muted">{fact.label}</dt>
                                <dd className="text-right font-medium break-words">{format(fact.type, fact.value)}</dd>
                            </div>
                        ))}
                    </dl>

                    {items.columns && (items.rows?.length ?? 0) > 0 && (
                        <ServerTable label="Baris dokumen" table={items} empty={null} />
                    )}
                    {allocations && (
                        <section aria-labelledby="alokasi">
                            <h2 id="alokasi" className="heading mb-3 text-xl">
                                Alokasi
                            </h2>
                            <ServerTable label="Alokasi" table={allocations} empty={null} />
                        </section>
                    )}

                    {totals && totals.length > 0 && (
                        <dl className="ml-auto max-w-sm">
                            {totals.map((total) => (
                                <div
                                    key={total.label}
                                    className="flex justify-between gap-6 border-b border-line py-2 last:border-b-2 last:border-ink/70 last:text-lg last:font-semibold"
                                >
                                    <dt>{total.label}</dt>
                                    <dd className="tabular-nums">{formatIDR(asText(total.value))}</dd>
                                </div>
                            ))}
                        </dl>
                    )}

                    {journal && journal.length > 0 && <Journal lines={journal} />}
                </div>

                <aside className="space-y-8">
                    {approvals.length > 0 && <Approvals steps={approvals} />}
                    {related.length > 0 && (
                        <Side title="Dokumen terkait">
                            <ul className="divide-y divide-line">
                                {related.map((row) => (
                                    <li key={asText(row.id)} className="py-2">
                                        <a
                                            href={asText(row.href)}
                                            onClick={(event) => {
                                                if (event.metaKey || event.ctrlKey) return;
                                                event.preventDefault();
                                                router.visit(asText(row.href), { viewTransition: true });
                                            }}
                                            className="group block"
                                        >
                                            <span className="code text-carbon underline-offset-4 group-hover:underline">
                                                {asText(row.number)}
                                            </span>
                                            <span className="mt-0.5 flex items-center justify-between gap-2 text-sm text-muted">
                                                {asText(row.name)}
                                                <Status value={asText(row.status)} />
                                            </span>
                                        </a>
                                    </li>
                                ))}
                            </ul>
                        </Side>
                    )}
                    <Attachments url={url} rows={attachments} canAttach={canAttach} />
                    <Side title="Riwayat">
                        <ol className="space-y-3 text-sm">
                            {history.map((entry) => (
                                <li key={asText(entry.id)}>
                                    <span className="font-medium">{actionLabel(asText(entry.action))}</span> oleh{' '}
                                    {asText(entry.user_name)}
                                    <span className="block text-muted">{formatDateTime(asText(entry.created_at))}</span>
                                    {entry.reason !== null && <span className="block">{asText(entry.reason)}</span>}
                                </li>
                            ))}
                        </ol>
                    </Side>
                </aside>
            </div>

            {asking && (
                <Ask
                    key={asking.name}
                    action={asking}
                    url={`${url}/transitions`}
                    today={today}
                    onClose={() => setAsking(undefined)}
                />
            )}
        </AppLayout>
    );
}

function Side({ title, children }: { title: string; children: React.ReactNode }) {
    return (
        <section>
            <h2 className="heading mb-2 text-lg">{title}</h2>
            {children}
        </section>
    );
}

function Ask({ action, url, today, onClose }: { action: Action; url: string; today: string; onClose: () => void }) {
    const asks = new Set(action.asks);
    const { data, setData, post, processing, errors } = useForm({
        action: action.name,
        reason: '',
        date: asks.has('date') ? today : null,
        tax_invoice_no: '',
        withholding_no: '',
    });
    const other = Object.entries(errors).find(([name]) => !asks.has(name) || name === 'date');

    const submit = (event: FormEvent) => {
        event.preventDefault();
        post(url, { preserveScroll: true, onSuccess: onClose });
    };

    return (
        <Dialog title={action.label} onClose={onClose}>
            <form onSubmit={submit} className="mt-2 space-y-4">
                {action.explain && <p className="text-muted">{action.explain}</p>}
                {asks.has('date') && (
                    <TextField
                        label="Tanggal"
                        type="date"
                        required
                        value={data.date ?? ''}
                        onChange={(event) => setData('date', event.target.value)}
                    />
                )}
                {asks.has('reason') && (
                    <TextField
                        label="Alasan"
                        required
                        maxLength={500}
                        value={data.reason}
                        error={errors.reason}
                        onChange={(event) => setData('reason', event.target.value)}
                    />
                )}
                {asks.has('tax_invoice_no') && (
                    <TextField
                        label="Nomor faktur pajak"
                        maxLength={40}
                        value={data.tax_invoice_no}
                        error={errors.tax_invoice_no}
                        onChange={(event) => setData('tax_invoice_no', event.target.value)}
                    />
                )}
                {asks.has('withholding_no') && (
                    <TextField
                        label="Nomor bukti potong"
                        maxLength={40}
                        value={data.withholding_no}
                        error={errors.withholding_no}
                        onChange={(event) => setData('withholding_no', event.target.value)}
                    />
                )}
                {other && (
                    <p role="alert" className="text-sm text-danger">
                        {other[1]}
                    </p>
                )}
                <div className="flex gap-2 pt-2">
                    <Button
                        type="submit"
                        variant={action.style === 'danger' ? 'danger' : 'primary'}
                        disabled={processing}
                    >
                        {processing ? 'Memproses…' : action.label}
                    </Button>
                    <Button variant="quiet" onClick={onClose}>
                        Tutup
                    </Button>
                </div>
            </form>
        </Dialog>
    );
}

function Approvals({ steps }: { steps: Row[] }) {
    return (
        <Side title="Persetujuan">
            <ol className="space-y-3">
                {steps.map((step) => (
                    <li key={asText(step.id)} className="text-sm">
                        <span className="flex items-center justify-between gap-2">
                            <span className="font-medium">
                                Tahap {asText(step.level)}, {asText(step.role)}
                            </span>
                            <Status value={asText(step.status)} />
                        </span>
                        {step.decided_by !== null && (
                            <span className="block text-muted">
                                {asText(step.decided_by)}
                                {step.delegated_from !== null && ` mewakili ${asText(step.delegated_from)}`},{' '}
                                {formatDateTime(asText(step.decided_at))}
                            </span>
                        )}
                        {step.note !== null && <span className="block">{asText(step.note)}</span>}
                    </li>
                ))}
            </ol>
        </Side>
    );
}

function Attachments({ url, rows, canAttach }: { url: string; rows: Row[]; canAttach: boolean }) {
    const { setData, post, processing, errors, progress } = useForm<{ file: File | null }>({ file: null });
    const [chosen, setChosen] = useState(false);
    if (!canAttach && rows.length === 0) return null;

    return (
        <Side title="Lampiran">
            <ul className="divide-y divide-line">
                {rows.map((row) => (
                    <li key={asText(row.id)} className="py-2">
                        <a
                            href={`${url}/attachments/${asText(row.id)}`}
                            className="font-medium break-all text-carbon underline-offset-4 hover:underline"
                        >
                            {asText(row.name)}
                        </a>
                        <span className="block text-sm text-muted">
                            {formatQtyOf(Number(row.size))}, {asText(row.creator)}
                        </span>
                    </li>
                ))}
            </ul>
            {canAttach && (
                <form
                    onSubmit={(event) => {
                        event.preventDefault();
                        const form = event.currentTarget;
                        post(`${url}/attachments`, {
                            preserveScroll: true,
                            onSuccess: () => {
                                form.reset();
                                setChosen(false);
                            },
                        });
                    }}
                    className="mt-2 space-y-2"
                >
                    <input
                        type="file"
                        aria-label="File lampiran"
                        accept=".pdf,.jpg,.jpeg,.png,.webp,.xlsx,.docx,.csv,.xml"
                        onChange={(event) => {
                            setData('file', event.target.files?.[0] ?? null);
                            setChosen(Boolean(event.target.files?.length));
                        }}
                        className="block w-full text-sm file:mr-3 file:min-h-10 file:cursor-pointer file:rounded file:border file:border-control file:bg-white file:px-3 file:font-semibold"
                    />
                    {errors.file && <p className="text-sm text-danger">{errors.file}</p>}
                    {chosen && (
                        <Button type="submit" variant="outline" disabled={processing}>
                            {progress ? `Mengunggah ${progress.percentage ?? 0}%` : 'Unggah'}
                        </Button>
                    )}
                </form>
            )}
        </Side>
    );
}

const formatQtyOf = (bytes: number) =>
    bytes < 1_000_000
        ? `${Math.max(1, Math.round(bytes / 1000))} KB`
        : `${(bytes / 1_000_000).toFixed(1).replace('.', ',')} MB`;

function Journal({ lines }: { lines: Row[] }) {
    return (
        <details className="rounded border border-line bg-white">
            <summary className="cursor-pointer px-5 py-3 font-semibold">Jurnal</summary>
            <div className="overflow-x-auto border-t border-line">
                <table className="w-full text-left text-sm">
                    <thead>
                        <tr className="text-muted">
                            <th scope="col" className="px-5 py-2 font-medium">
                                Akun
                            </th>
                            <th scope="col" className="px-3 py-2 text-right font-medium">
                                Debit
                            </th>
                            <th scope="col" className="px-5 py-2 text-right font-medium">
                                Kredit
                            </th>
                        </tr>
                    </thead>
                    <tbody>
                        {lines.map((line, index) => (
                            <JournalLine
                                key={asText(line.id)}
                                line={line}
                                first={lines[index - 1]?.number !== line.number}
                            />
                        ))}
                    </tbody>
                </table>
            </div>
        </details>
    );
}

function JournalLine({ line, first }: { line: Row; first: boolean }) {
    const amount = (value: unknown) => (Number(value) === 0 ? '' : formatMoney(asText(value)));

    return (
        <>
            {first && (
                <tr className="border-t border-line bg-canvas">
                    <th scope="rowgroup" colSpan={3} className="px-5 py-1.5 font-medium">
                        <span className="code">{asText(line.number)}</span>, {formatDate(asText(line.entry_date))}
                    </th>
                </tr>
            )}
            <tr className="border-t border-line/70">
                <td className={`py-2 pr-3 ${Number(line.credit) > 0 ? 'pl-10' : 'pl-5'}`}>{asText(line.account)}</td>
                <td className="px-3 py-2 text-right tabular-nums">{amount(line.debit)}</td>
                <td className="px-5 py-2 text-right tabular-nums">{amount(line.credit)}</td>
            </tr>
        </>
    );
}
