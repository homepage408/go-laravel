import { Link, router, usePage } from '@inertiajs/react';
import ButtonLink from '../components/ButtonLink';
import Empty from '../components/Empty';
import AppLayout from '../layouts/AppLayout';
import { asText, formatDate, formatIDR, formatMonth } from '../lib/format';

interface Invoice {
    id: number;
    number: string;
    doc_date: string;
    customer: string;
    tax_amount: string;
    tax_invoice_no: string | null;
    problems: string[] | null;
}

export default function Coretax({ month, invoices }: { month: string; invoices: Invoice[] | null }) {
    const { errors } = usePage().props;
    const rows = invoices ?? [];
    const ready = rows.filter((invoice) => !invoice.problems?.length).length;

    return (
        <AppLayout
            title="Faktur pajak"
            action={
                ready > 0 && (
                    <ButtonLink download href={`/coretax/export?month=${month}`}>
                        Unduh XML ({ready} faktur)
                    </ButtonLink>
                )
            }
        >
            <div className="mb-6 max-w-prose rounded bg-ply-yellow px-4 py-3">
                <p className="font-semibold">Uji dengan satu faktur dulu</p>
                <p className="mt-1">
                    Susunan file mengikuti contoh XML dari DJP, tetapi belum pernah diunggah ke Coretax. Periksa hasil
                    validasinya di sana sebelum memakai file untuk satu bulan penuh.
                </p>
            </div>
            <label className="mb-5 block w-48">
                <span className="mb-1.5 block text-sm font-medium">Masa pajak</span>
                <input
                    type="month"
                    value={month}
                    onChange={(event) => event.target.value && router.get('/coretax', { month: event.target.value })}
                    className="control"
                />
            </label>
            {Object.values(errors).map((message) => (
                <p key={message} role="alert" className="mb-4 rounded bg-ply-pink px-4 py-3 font-medium">
                    {message}
                </p>
            ))}
            {rows.length === 0 ? (
                <div className="rounded border border-line bg-white px-6 py-10">
                    <Empty title={`Tidak ada faktur ber-PPN pada ${formatMonth(month)}`}>
                        Faktur penjualan yang memungut PPN akan muncul di sini setelah diposting.
                    </Empty>
                </div>
            ) : (
                <>
                    {ready < rows.length && (
                        <p className="mb-3 font-medium">
                            {rows.length - ready} faktur belum lengkap, jadi tidak ikut ke dalam file.
                        </p>
                    )}
                    <ul className="divide-y divide-line rounded border border-line bg-white">
                        {rows.map((invoice) => (
                            <li key={invoice.id} className="px-4 py-3 sm:px-5">
                                <div className="flex flex-wrap items-baseline justify-between gap-x-6">
                                    <span>
                                        <Link
                                            href={`/documents/customer_invoice/${invoice.id}`}
                                            viewTransition
                                            className="code text-carbon underline-offset-4 hover:underline"
                                        >
                                            {invoice.number}
                                        </Link>{' '}
                                        <span className="font-medium">{invoice.customer}</span>
                                        <span className="block text-sm text-muted">
                                            {formatDate(invoice.doc_date)}
                                            {invoice.tax_invoice_no &&
                                                `, nomor faktur ${asText(invoice.tax_invoice_no)}`}
                                        </span>
                                    </span>
                                    <span className="tabular-nums">PPN {formatIDR(invoice.tax_amount)}</span>
                                </div>
                                {invoice.problems && invoice.problems.length > 0 && (
                                    <ul className="mt-2 flex flex-wrap gap-2 text-sm">
                                        {invoice.problems.map((problem) => (
                                            <li key={problem} className="rounded-[3px] bg-ply-pink px-2 py-0.5">
                                                {problem}
                                            </li>
                                        ))}
                                    </ul>
                                )}
                            </li>
                        ))}
                    </ul>
                </>
            )}
        </AppLayout>
    );
}
