import { router, usePage } from '@inertiajs/react';
import { useState } from 'react';
import Button from '../components/Button';
import ButtonLink from '../components/ButtonLink';
import AppLayout from '../layouts/AppLayout';
import { asText, format, isNumeric } from '../lib/format';
import type { ColumnType } from '../types';

interface Props {
    kind: { slug: string; name: string; back: string };
    id: number;
    columns: { name: string; label: string; type: ColumnType }[];
    rows: { line: number; values: Record<string, unknown>; errors: string[] | null }[];
    total: number;
    wrong: number;
    completed: boolean;
}

export default function ImportPreview({ kind, id, columns, rows, total, wrong, completed }: Props) {
    const { errors } = usePage().props;
    const [busy, setBusy] = useState(false);
    const used = columns.filter((column) => rows.some((row) => asText(row.values[column.name]) !== ''));
    const save = () =>
        router.put(
            `/imports/${kind.slug}/${id}`,
            {},
            { onStart: () => setBusy(true), onFinish: () => setBusy(false), preserveScroll: true },
        );

    return (
        <AppLayout title={`Pratinjau ${kind.name.toLowerCase()}`} parent={{ label: kind.name, href: kind.back }}>
            <div className={`mb-6 rounded px-5 py-4 ${wrong > 0 ? 'bg-ply-pink' : 'bg-ply-yellow'}`}>
                <p className="font-semibold">
                    {completed
                        ? 'File ini sudah diimpor.'
                        : wrong > 0
                          ? `${wrong} dari ${total} baris perlu diperbaiki.`
                          : `${total} baris siap diimpor.`}
                </p>
                {!completed && (
                    <p className="mt-1">
                        {wrong > 0
                            ? 'Perbaiki filenya, lalu unggah lagi. Tidak ada baris yang tersimpan.'
                            : 'Semua baris disimpan sekaligus. Jika satu gagal, tidak ada yang tersimpan.'}
                    </p>
                )}
                {Object.values(errors).map((message) => (
                    <p key={message} role="alert" className="mt-2 font-medium text-danger">
                        {message}
                    </p>
                ))}
                <div className="mt-4 flex flex-wrap gap-2">
                    {!completed && wrong === 0 && (
                        <Button onClick={save} disabled={busy}>
                            {busy ? 'Mengimpor…' : `Impor ${total} baris`}
                        </Button>
                    )}
                    <ButtonLink variant="quiet" href={`/imports/${kind.slug}`}>
                        Unggah file lain
                    </ButtonLink>
                </div>
            </div>
            <div className="overflow-x-auto rounded border border-line bg-white">
                <table className="w-full text-left text-sm" aria-label="Isi file">
                    <thead>
                        <tr className="border-b border-line text-muted">
                            <th scope="col" className="px-3 py-2 font-medium">
                                Baris
                            </th>
                            {used.map((column) => (
                                <th key={column.name} scope="col" className="px-3 py-2 font-medium whitespace-nowrap">
                                    {column.label}
                                </th>
                            ))}
                        </tr>
                    </thead>
                    <tbody>
                        {rows.map((row) => (
                            <tr key={row.line} className="border-b border-line/70 align-top last:border-0">
                                <td className="px-3 py-2 tabular-nums">
                                    {row.line}
                                    {row.errors?.map((message) => (
                                        <span
                                            key={message}
                                            className="mt-1 block min-w-48 rounded-[3px] bg-ply-pink px-2 py-1"
                                        >
                                            {message}
                                        </span>
                                    ))}
                                </td>
                                {used.map((column) => {
                                    const value = row.values[column.name];
                                    const bad = isNumeric(column.type) && Number.isNaN(Number(value));

                                    return (
                                        <td key={column.name} className="px-3 py-2">
                                            {bad
                                                ? asText(value)
                                                : format(column.type === 'date' ? 'text' : column.type, value)}
                                        </td>
                                    );
                                })}
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>
            {rows.length < total && (
                <p className="mt-3 text-sm text-muted">
                    Menampilkan {rows.length} dari {total} baris, yang bermasalah lebih dulu.
                </p>
            )}
        </AppLayout>
    );
}
