import { Link } from '@inertiajs/react';
import { formatDate, formatIDR } from '../lib/format';
import Empty from './Empty';

export interface Waiting {
    id: number;
    href: string;
    name: string;
    number: string;
    doc_date: string;
    party: string;
    creator: string;
    total: string;
    hold_reason: string | null;
}

export default function WaitingList({ rows }: { rows: Waiting[] }) {
    if (rows.length === 0) {
        return (
            <div className="rounded border border-line bg-white px-6 py-8">
                <Empty title="Tidak ada yang menunggu">Dokumen yang perlu Anda setujui akan muncul di sini.</Empty>
            </div>
        );
    }

    return (
        <ul className="divide-y divide-line rounded border border-line bg-white">
            {rows.map((row) => (
                <li key={row.id}>
                    <Link
                        href={row.href}
                        viewTransition
                        className="flex flex-wrap items-baseline justify-between gap-x-6 gap-y-1 px-4 py-3 transition-colors duration-120 hover:bg-canvas sm:px-5"
                    >
                        <span className="min-w-0">
                            <span className="font-semibold">{row.name}</span>{' '}
                            <span className="code text-carbon">{row.number}</span>
                            <span className="block text-sm text-muted">
                                {[row.party, `dari ${row.creator}`, formatDate(row.doc_date)]
                                    .filter(Boolean)
                                    .join(', ')}
                            </span>
                            {row.hold_reason && (
                                <span className="mt-1 inline-block rounded-[3px] bg-ply-pink px-2 py-0.5 text-sm">
                                    {row.hold_reason}
                                </span>
                            )}
                        </span>
                        <span className="font-semibold tabular-nums">{formatIDR(row.total)}</span>
                    </Link>
                </li>
            ))}
        </ul>
    );
}
