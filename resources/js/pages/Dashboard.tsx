import { Link, usePage } from '@inertiajs/react';
import Empty from '../components/Empty';
import WaitingList, { type Waiting } from '../components/WaitingList';
import AppLayout from '../layouts/AppLayout';
import { asText, formatIDR, formatMonth, formatQty } from '../lib/format';
import type { Row, SharedProps } from '../types';

interface Figure {
    label: string;
    value: string;
    type: 'money' | 'qty';
    href: string;
    attention: boolean;
}

interface Props {
    figures: Figure[];
    waiting: Waiting[];
    outOfStock: Row[] | null;
    trend: { month: string; amount: string | number }[] | null;
    setup: { label: string; href: string; done: boolean }[] | null;
}

export default function Dashboard({ figures, waiting, outOfStock, trend, setup }: Props) {
    const { workplace } = usePage<SharedProps>().props;
    const [main, ...rest] = figures;

    return (
        <AppLayout title="Dasbor">
            {setup && setup.length > 0 && <Setup steps={setup} />}

            <div className="grid gap-x-10 gap-y-9 xl:grid-cols-[1fr_20rem]">
                <div className="min-w-0 space-y-9">
                    {main && (
                        <section aria-label="Ringkasan">
                            <Link href={main.href} viewTransition className="group inline-block">
                                <span className="text-muted">
                                    {main.label} {workplace?.companyName}
                                </span>
                                <span className="heading mt-1 block text-[clamp(2rem,6vw,3.75rem)] break-words tabular-nums underline-offset-8 group-hover:underline">
                                    {show(main)}
                                </span>
                            </Link>
                            {rest.length > 0 && (
                                <ul className="mt-6 grid border-t border-line sm:grid-cols-2 sm:gap-x-10">
                                    {rest.map((figure) => (
                                        <li key={figure.label} className="border-b border-line">
                                            <Link
                                                href={figure.href}
                                                viewTransition
                                                className="group flex min-h-13 items-center justify-between gap-4 py-2"
                                            >
                                                <span className={figure.attention ? 'font-medium' : 'text-muted'}>
                                                    {figure.label}
                                                </span>
                                                <span
                                                    className={`rounded-[3px] text-lg font-semibold tabular-nums underline-offset-4 group-hover:underline ${figure.attention ? 'bg-ply-pink px-2' : ''}`}
                                                >
                                                    {show(figure)}
                                                </span>
                                            </Link>
                                        </li>
                                    ))}
                                </ul>
                            )}
                        </section>
                    )}

                    <section aria-labelledby="persetujuan">
                        <h2 id="persetujuan" className="heading mb-4 text-xl">
                            Menunggu keputusan Anda
                        </h2>
                        <WaitingList rows={waiting.slice(0, 6)} />
                        {waiting.length > 6 && (
                            <Link
                                href="/approvals"
                                className="mt-3 inline-block font-semibold text-carbon underline-offset-4 hover:underline"
                            >
                                Lihat semua ({waiting.length})
                            </Link>
                        )}
                    </section>
                </div>

                <div className="space-y-9">
                    {trend && <Trend months={trend} />}
                    {outOfStock && outOfStock.length > 0 && (
                        <section className="rounded bg-ply-pink p-5">
                            <h2 className="heading text-xl">Produk tanpa stok</h2>
                            <ul className="mt-3 divide-y divide-ink/12">
                                {outOfStock.slice(0, 8).map((product) => (
                                    <li
                                        key={asText(product.id)}
                                        className="flex items-baseline justify-between gap-4 py-2"
                                    >
                                        <span className="min-w-0 font-medium">{asText(product.name)}</span>
                                        <span className="code shrink-0 text-sm">{asText(product.sku)}</span>
                                    </li>
                                ))}
                            </ul>
                            {outOfStock.length > 8 && <p className="mt-2 text-sm">dan produk lainnya.</p>}
                        </section>
                    )}
                </div>
            </div>
        </AppLayout>
    );
}

const show = (figure: Figure) => (figure.type === 'money' ? formatIDR(figure.value) : formatQty(figure.value));

function Setup({ steps }: { steps: { label: string; href: string; done: boolean }[] }) {
    return (
        <section className="mb-9 rounded bg-ply-yellow p-5">
            <h2 className="heading text-xl">Mulai dari sini</h2>
            <ol className="mt-3 grid gap-x-8 sm:grid-cols-2">
                {steps.map((step) => (
                    <li key={step.href} className="flex min-h-10 items-center gap-3 border-b border-ink/12">
                        <span
                            aria-hidden="true"
                            className={`size-3 rounded-full border-2 border-ink ${step.done ? 'bg-ink' : ''}`}
                        />
                        <Link href={step.href} className="font-medium underline-offset-4 hover:underline">
                            {step.label}
                        </Link>
                        {step.done && <span className="ml-auto text-sm">Selesai</span>}
                    </li>
                ))}
            </ol>
        </section>
    );
}

function Trend({ months }: { months: { month: string; amount: string | number }[] }) {
    const highest = Math.max(...months.map((month) => Number(month.amount)), 0);

    return (
        <section aria-labelledby="tren">
            <h2 id="tren" className="heading mb-3 text-xl">
                Penjualan enam bulan
            </h2>
            {highest === 0 ? (
                <Empty title="Belum ada penjualan">Faktur pertama akan muncul di sini.</Empty>
            ) : (
                <ul className="space-y-2.5">
                    {months.map((month) => (
                        <li key={month.month}>
                            <div className="flex justify-between gap-3 text-sm">
                                <span className="text-muted">{formatMonth(month.month)}</span>
                                <span className="font-medium tabular-nums">{formatIDR(String(month.amount))}</span>
                            </div>
                            <div aria-hidden="true" className="mt-1 h-2 bg-line/60">
                                <div
                                    className="bar h-full bg-carbon"
                                    style={{ width: `${Math.max(0, (Number(month.amount) / highest) * 100)}%` }}
                                />
                            </div>
                        </li>
                    ))}
                </ul>
            )}
        </section>
    );
}
