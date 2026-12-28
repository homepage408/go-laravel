import Empty from '../components/Empty';
import Filters from '../components/Filters';
import Pagination from '../components/Pagination';
import AppLayout from '../layouts/AppLayout';
import { entityName } from '../lib/entities';
import { asText, formatDateTime } from '../lib/format';
import { actionLabel } from '../lib/history';
import type { Row } from '../types';

interface Props {
    rows: Row[] | null;
    filters: { q: string; page: number };
    pages: number;
    matches: number;
}

export default function Audit({ rows, filters, pages, matches }: Props) {
    const entries = rows ?? [];

    return (
        <AppLayout title="Jejak audit">
            <Filters href="/audit" values={{ q: filters.q }} searchLabel="Cari orang, jenis data, atau alasan" />
            {entries.length === 0 ? (
                <div className="rounded border border-line bg-white px-6 py-10">
                    <Empty title="Tidak ada catatan yang cocok" />
                </div>
            ) : (
                <ul className="divide-y divide-line rounded border border-line bg-white">
                    {entries.map((entry) => {
                        const changes = changesOf(entry);

                        return (
                            <li key={asText(entry.id)} className="px-4 py-3 sm:px-5">
                                <div className="flex flex-wrap justify-between gap-x-6">
                                    <p>
                                        <span className="font-semibold">{asText(entry.user_name) || 'Sistem'}</span>{' '}
                                        {actionLabel(asText(entry.action)).toLowerCase()}{' '}
                                        <span className="font-medium">{entityName(asText(entry.entity_type))}</span>{' '}
                                        <span className="code text-muted">#{asText(entry.entity_id)}</span>
                                    </p>
                                    <p className="text-sm text-muted">{formatDateTime(asText(entry.created_at))}</p>
                                </div>
                                {entry.reason !== null && <p className="mt-1">Alasan: {asText(entry.reason)}</p>}
                                {changes.length > 0 && (
                                    <details className="mt-1 text-sm">
                                        <summary className="cursor-pointer text-carbon">
                                            {changes.length} kolom berubah
                                        </summary>
                                        <dl className="mt-2 space-y-1">
                                            {changes.map(([name, before, after]) => (
                                                <div key={name} className="grid gap-x-4 sm:grid-cols-[12rem_1fr]">
                                                    <dt className="text-muted">{name}</dt>
                                                    <dd className="break-all">
                                                        {before && (
                                                            <span className="mr-2 text-muted line-through">
                                                                {before}
                                                            </span>
                                                        )}
                                                        {after}
                                                    </dd>
                                                </div>
                                            ))}
                                        </dl>
                                    </details>
                                )}
                            </li>
                        );
                    })}
                </ul>
            )}
            <Pagination page={filters.page} pages={pages} matches={matches} />
        </AppLayout>
    );
}

function changesOf(entry: Row): [string, string, string][] {
    const values = (value: unknown) =>
        typeof value === 'object' && value !== null && !Array.isArray(value) ? (value as Row) : {};
    const before = values(entry.old_values);
    const after = values(entry.new_values);

    return [...new Set([...Object.keys(before), ...Object.keys(after)])]
        .map((name): [string, string, string] => [name, asText(before[name]), asText(after[name])])
        .filter(([, old, now]) => old !== now);
}
