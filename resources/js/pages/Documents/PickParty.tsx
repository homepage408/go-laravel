import { Link } from '@inertiajs/react';
import { useState } from 'react';
import Empty from '../../components/Empty';
import AppLayout from '../../layouts/AppLayout';
import { formatDate, formatIDR } from '../../lib/format';

interface Party {
    id: number;
    code: string;
    name: string;
    open: string | number;
    documents: number;
    due_date: string | null;
}

interface Props {
    kind: { name: string; href: string };
    party: 'vendor' | 'customer';
    rows: Party[];
}

/** Chooses whose bills or invoices to settle. Whoever has the most open comes first. */
export default function PickParty({ kind, party, rows }: Props) {
    const [query, setQuery] = useState('');
    const label = party === 'vendor' ? 'vendor' : 'pelanggan';
    const visible = rows.filter((row) => `${row.code} ${row.name}`.toLowerCase().includes(query.trim().toLowerCase()));

    return (
        <AppLayout title={`Pilih ${label}`} parent={{ label: kind.name, href: kind.href }}>
            {rows.length === 0 ? (
                <div className="rounded border border-line bg-white px-6 py-10">
                    <Empty title={`Belum ada ${label}`}>Daftarkan dulu di menu Data.</Empty>
                </div>
            ) : (
                <>
                    <input
                        type="search"
                        aria-label={`Cari ${label}`}
                        placeholder="Cari kode atau nama"
                        value={query}
                        onChange={(event) => setQuery(event.target.value)}
                        className="control mb-4 max-w-md"
                    />
                    <ul className="divide-y divide-line rounded border border-line bg-white">
                        {visible.slice(0, 200).map((row) => (
                            <li key={row.id}>
                                <Link
                                    href={`${kind.href}/create?party=${row.id}`}
                                    viewTransition
                                    className="flex flex-wrap items-baseline justify-between gap-x-6 gap-y-1 px-4 py-3 transition-colors duration-120 hover:bg-canvas"
                                >
                                    <span>
                                        <span className="font-medium">{row.name}</span>{' '}
                                        <span className="code text-sm text-muted">{row.code}</span>
                                    </span>
                                    <span className="text-sm text-muted">
                                        {row.documents > 0 ? (
                                            <>
                                                {row.documents} terbuka
                                                {row.due_date && `, jatuh tempo ${formatDate(row.due_date)}`}{' '}
                                                <span className="ml-3 text-base font-semibold text-ink tabular-nums">
                                                    {formatIDR(String(row.open))}
                                                </span>
                                            </>
                                        ) : (
                                            'Tidak ada yang terbuka'
                                        )}
                                    </span>
                                </Link>
                            </li>
                        ))}
                    </ul>
                </>
            )}
        </AppLayout>
    );
}
