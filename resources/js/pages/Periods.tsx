import { router, useForm, usePage } from '@inertiajs/react';
import { useState } from 'react';
import Button from '../components/Button';
import ButtonLink from '../components/ButtonLink';
import Dialog from '../components/Dialog';
import { TextField } from '../components/Field';
import Status from '../components/Status';
import AppLayout from '../layouts/AppLayout';
import { asText, formatDateTime, formatMonth, formatQty } from '../lib/format';
import type { Row } from '../types';

interface Props {
    periods: Row[];
    current: string;
    checklist: { label: string; count: number }[] | null;
    runs: Row[] | null;
}

export default function Periods({ periods, current, checklist, runs }: Props) {
    const { errors } = usePage().props;
    const [busy, setBusy] = useState(false);
    const [reopening, setReopening] = useState<string>();
    const blockers = (checklist ?? []).filter((item) => item.count > 0);
    const active = periods.find((period) => period.month === current);
    const closing = active?.status === 'closing';

    const act = (month: string, action: string) =>
        router.put(
            `/periods/${month}`,
            { action },
            { preserveScroll: true, onStart: () => setBusy(true), onFinish: () => setBusy(false) },
        );

    return (
        <AppLayout
            title="Tutup buku"
            action={
                <ButtonLink variant="quiet" href="/reports/reconciliation">
                    Lihat rekonsiliasi
                </ButtonLink>
            }
        >
            {Object.values(errors).map((message) => (
                <p key={message} role="alert" className="mb-5 rounded bg-ply-pink px-4 py-3 font-medium">
                    {message}
                </p>
            ))}

            <div className="grid gap-x-12 gap-y-9 xl:grid-cols-[1fr_1fr]">
                {current && (
                    <section aria-labelledby="sekarang">
                        <h2 id="sekarang" className="heading text-xl">
                            {formatMonth(current)}
                        </h2>
                        <p className="mt-1 text-muted">Bulan tertua yang belum dikunci. Bulan dikunci berurutan.</p>
                        <ul className="mt-4 divide-y divide-line border-y border-line">
                            {(checklist ?? []).map((item) => (
                                <li key={item.label} className="flex items-center justify-between gap-4 py-2.5">
                                    <span className={item.count > 0 ? 'font-medium' : 'text-muted'}>{item.label}</span>
                                    {item.count > 0 ? (
                                        <span className="rounded-[3px] bg-ply-pink px-2 font-semibold tabular-nums">
                                            {formatQty(String(item.count))}
                                        </span>
                                    ) : (
                                        <span className="text-sm text-muted">Selesai</span>
                                    )}
                                </li>
                            ))}
                        </ul>
                        <div className="mt-5 flex flex-wrap gap-2">
                            {!closing && (
                                <Button disabled={busy} onClick={() => act(current, 'close')}>
                                    Mulai menutup
                                </Button>
                            )}
                            {closing && (
                                <Button disabled={busy || blockers.length > 0} onClick={() => act(current, 'lock')}>
                                    Kunci bulan
                                </Button>
                            )}
                            <Button variant="outline" disabled={busy} onClick={() => act(current, 'accrue')}>
                                Akrualkan yang belum difakturkan
                            </Button>
                        </div>
                        <p className="mt-3 max-w-prose text-sm text-muted">
                            Akrual mencatat pendapatan dari barang yang sudah dikirim tetapi belum difakturkan, lalu
                            membaliknya di awal bulan berikutnya.
                        </p>
                    </section>
                )}

                <section aria-labelledby="riwayat">
                    <h2 id="riwayat" className="heading text-xl">
                        Semua bulan
                    </h2>
                    <ul className="mt-4 divide-y divide-line rounded border border-line bg-white">
                        {periods.map((period) => {
                            const month = asText(period.month);

                            return (
                                <li
                                    key={month}
                                    className="flex min-h-14 flex-wrap items-center gap-x-4 gap-y-1 px-4 py-2"
                                >
                                    <span className="font-medium">{formatMonth(month)}</span>
                                    <Status value={asText(period.status)} />
                                    <span className="text-sm text-muted">
                                        {formatQty(asText(period.entries))} jurnal
                                    </span>
                                    <span className="ml-auto flex">
                                        {month.endsWith('-12') &&
                                            period.status === 'closing' &&
                                            !period.year_closed && (
                                                <Button
                                                    variant="quiet"
                                                    disabled={busy}
                                                    onClick={() => act(month, 'close-year')}
                                                >
                                                    Tutup tahun
                                                </Button>
                                            )}
                                        {period.status !== 'open' && (
                                            <Button variant="quiet" disabled={busy} onClick={() => setReopening(month)}>
                                                Buka lagi
                                            </Button>
                                        )}
                                    </span>
                                </li>
                            );
                        })}
                    </ul>
                    {runs && runs.length > 0 && (
                        <>
                            <h2 className="heading mt-8 text-lg">Rekonsiliasi harian</h2>
                            <ul className="mt-2 text-sm">
                                {runs.map((run) => (
                                    <li
                                        key={asText(run.id)}
                                        className="flex justify-between gap-4 border-b border-line py-2"
                                    >
                                        <span className="text-muted">{formatDateTime(asText(run.created_at))}</span>
                                        <span
                                            className={
                                                Number(run.differences) > 0
                                                    ? 'rounded-[3px] bg-ply-pink px-2 font-semibold'
                                                    : ''
                                            }
                                        >
                                            {Number(run.differences) > 0
                                                ? `${asText(run.differences)} selisih`
                                                : 'Cocok'}
                                        </span>
                                    </li>
                                ))}
                            </ul>
                        </>
                    )}
                </section>
            </div>
            {reopening && <Reopen month={reopening} onClose={() => setReopening(undefined)} />}
        </AppLayout>
    );
}

function Reopen({ month, onClose }: { month: string; onClose: () => void }) {
    const { data, setData, put, processing, errors } = useForm({ action: 'reopen', reason: '' });

    return (
        <Dialog title={`Buka ${formatMonth(month)} lagi`} onClose={onClose}>
            <form
                onSubmit={(event) => {
                    event.preventDefault();
                    put(`/periods/${month}`, { preserveScroll: true, onSuccess: onClose });
                }}
                className="mt-3 space-y-4"
            >
                <TextField
                    label="Alasan"
                    required
                    value={data.reason}
                    error={Object.values(errors)[0]}
                    hint="Dicatat di jejak audit."
                    onChange={(event) => setData('reason', event.target.value)}
                />
                <div className="flex gap-2">
                    <Button type="submit" variant="danger" disabled={processing}>
                        Buka bulan
                    </Button>
                    <Button variant="quiet" onClick={onClose}>
                        Batal
                    </Button>
                </div>
            </form>
        </Dialog>
    );
}
