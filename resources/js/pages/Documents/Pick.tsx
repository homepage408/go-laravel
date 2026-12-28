import { Link } from '@inertiajs/react';
import { useState } from 'react';
import ButtonLink from '../../components/ButtonLink';
import Empty from '../../components/Empty';
import AppLayout from '../../layouts/AppLayout';
import { formatDate } from '../../lib/format';

interface Source {
    id: number;
    number: string;
    doc_date: string;
    reference: string | null;
    party: string | null;
    party_id: number | null;
    warehouse: string | null;
}

interface Props {
    kind: { name: string; href: string };
    source: string;
    multiple: boolean;
    rows: Source[];
}

/** Chooses the documents that a new one continues from. */
export default function Pick({ kind, source, multiple, rows }: Props) {
    const [query, setQuery] = useState('');
    const [chosen, setChosen] = useState<Source[]>([]);

    const words = query.toLowerCase().split(/\s+/).filter(Boolean);
    const visible = rows.filter((row) => {
        const text = `${row.number} ${row.party ?? ''} ${row.reference ?? ''}`.toLowerCase();

        return (
            words.every((word) => text.includes(word)) && (chosen.length === 0 || chosen[0].party_id === row.party_id)
        );
    });
    const href = (ids: number[]) => `${kind.href}/create?${ids.map((id) => `sources[]=${id}`).join('&')}`;
    const toggle = (row: Source) =>
        setChosen(chosen.includes(row) ? chosen.filter((one) => one !== row) : [...chosen, row]);

    return (
        <AppLayout
            title={`Pilih ${source.toLowerCase()}`}
            parent={{ label: kind.name, href: kind.href }}
            action={
                multiple &&
                chosen.length > 0 && (
                    <ButtonLink href={href(chosen.map((row) => row.id))}>
                        Lanjut dengan {chosen.length} dokumen
                    </ButtonLink>
                )
            }
        >
            {rows.length === 0 ? (
                <div className="rounded border border-line bg-white px-6 py-10">
                    <Empty title={`Tidak ada ${source.toLowerCase()} yang dapat diproses`}>
                        {kind.name} selalu dibuat dari {source.toLowerCase()} yang masih punya sisa.
                    </Empty>
                </div>
            ) : (
                <>
                    <input
                        type="search"
                        aria-label="Cari"
                        placeholder="Cari nomor atau pihak"
                        value={query}
                        onChange={(event) => setQuery(event.target.value)}
                        className="control mb-4 max-w-md"
                    />
                    {multiple && (
                        <p className="mb-3 text-sm text-muted">
                            Centang beberapa dari pihak yang sama untuk menggabungkannya, atau buka salah satu.
                        </p>
                    )}
                    <ul className="divide-y divide-line rounded border border-line bg-white">
                        {visible.map((row) => (
                            <li
                                key={row.id}
                                className="flex items-center gap-1 transition-colors duration-120 hover:bg-canvas"
                            >
                                {multiple && (
                                    <label className="flex size-12 shrink-0 cursor-pointer items-center justify-center">
                                        <input
                                            type="checkbox"
                                            aria-label={`Pilih ${row.number}`}
                                            checked={chosen.includes(row)}
                                            onChange={() => toggle(row)}
                                            className="size-5 accent-carbon"
                                        />
                                    </label>
                                )}
                                <Link
                                    href={href([row.id])}
                                    viewTransition
                                    className={`flex flex-1 flex-wrap items-baseline gap-x-6 gap-y-1 py-3 pr-4 ${multiple ? '' : 'pl-4'}`}
                                >
                                    <span className="code text-carbon">{row.number}</span>
                                    <span className="font-medium">{row.party ?? row.warehouse}</span>
                                    <span className="text-sm text-muted">
                                        {[row.reference, formatDate(row.doc_date)].filter(Boolean).join(', ')}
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
