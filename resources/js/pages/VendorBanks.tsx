import { router, usePage } from '@inertiajs/react';
import { useState } from 'react';
import Button from '../components/Button';
import Empty from '../components/Empty';
import Sheet from '../components/Sheet';
import Status from '../components/Status';
import AppLayout from '../layouts/AppLayout';
import { asText } from '../lib/format';
import type { Option, Row } from '../types';

interface Props {
    rows: Row[] | null;
    vendors: Option[] | null;
    canRequest: boolean;
    canDecide: boolean;
}

export default function VendorBanks({ rows, vendors, canRequest, canDecide }: Props) {
    const { errors } = usePage().props;
    const [adding, setAdding] = useState(false);
    const accounts = rows ?? [];
    const decide = (row: Row, approve: boolean) =>
        router.put(`/vendor-banks/${asText(row.id)}`, { approve }, { preserveScroll: true });

    return (
        <AppLayout
            title="Rekening vendor"
            action={canRequest && <Button onClick={() => setAdding(true)}>Ajukan rekening</Button>}
        >
            <p className="mb-5 max-w-prose text-muted">
                Rekening baru harus disetujui orang lain. Cocokkan dulu dengan vendor lewat kontak yang sudah Anda
                kenal, bukan lewat pesan yang meminta perubahan.
            </p>
            {errors.decision && (
                <p role="alert" className="mb-4 rounded bg-ply-pink px-4 py-3 font-medium">
                    {errors.decision}
                </p>
            )}
            {accounts.length === 0 ? (
                <div className="rounded border border-line bg-white px-6 py-10">
                    <Empty title="Belum ada rekening vendor">
                        Pembayaran tetap bisa dicatat tanpa rekening tujuan.
                    </Empty>
                </div>
            ) : (
                <ul className="divide-y divide-line rounded border border-line bg-white">
                    {accounts.map((row) => (
                        <li
                            key={asText(row.id)}
                            className="flex flex-wrap items-center gap-x-6 gap-y-2 px-4 py-3 sm:px-5"
                        >
                            <div className="min-w-0 flex-1 basis-64">
                                <p className="font-semibold">{asText(row.vendor)}</p>
                                <p>
                                    {asText(row.bank_name)} <span className="code">{asText(row.account_number)}</span>{' '}
                                    a.n. {asText(row.account_name)}
                                </p>
                                <p className="text-sm text-muted">
                                    Diajukan {asText(row.requested_by)}
                                    {row.decided_by !== null && `, disetujui ${asText(row.decided_by)}`}
                                </p>
                            </div>
                            <Status value={asText(row.status)} />
                            {canDecide && row.status === 'pending' && !row.own && (
                                <div className="flex gap-1">
                                    <Button onClick={() => decide(row, true)}>Setujui</Button>
                                    <Button variant="quiet" onClick={() => decide(row, false)}>
                                        Tolak
                                    </Button>
                                </div>
                            )}
                        </li>
                    ))}
                </ul>
            )}
            {adding && (
                <Sheet
                    title="Ajukan rekening"
                    action="/vendor-banks"
                    submitLabel="Ajukan"
                    fields={[
                        { name: 'vendor_id', label: 'Vendor', type: 'select', required: true, options: vendors },
                        { name: 'bank_name', label: 'Bank', type: 'text', required: true },
                        { name: 'account_number', label: 'Nomor rekening', type: 'text', required: true },
                        { name: 'account_name', label: 'Atas nama', type: 'text', required: true },
                    ]}
                    onClose={() => setAdding(false)}
                />
            )}
        </AppLayout>
    );
}
