import { router } from '@inertiajs/react';
import { type FormEvent, useState } from 'react';
import Button from '../../components/Button';
import ButtonLink from '../../components/ButtonLink';
import Empty from '../../components/Empty';
import { AnyField } from '../../components/Field';
import ServerTable from '../../components/ServerTable';
import AppLayout from '../../layouts/AppLayout';
import { asText } from '../../lib/format';
import type { FormField, TableData, Values } from '../../types';

interface Props {
    report: { slug: string; name: string; description: string };
    fields: FormField[];
    params: Values;
    ready: boolean;
    table: TableData;
    notes: string[] | null;
    count: number;
    hidden: number;
    queries: string;
}

export default function ReportShow({ report, fields, params, ready, table, notes, count, hidden, queries }: Props) {
    const [values, setValues] = useState<Values>(() =>
        Object.fromEntries(fields.map((field) => [field.name, params[field.name] === 0 ? '' : params[field.name]])),
    );
    const href = `/reports/${report.slug}`;
    const file = (format: string) => `${href}/export?${queries ? `${queries}&` : ''}format=${format}`;

    const submit = (event: FormEvent) => {
        event.preventDefault();
        router.get(
            href,
            Object.fromEntries(
                Object.entries(values)
                    .map(([name, value]) => [name, asText(value)])
                    .filter(([, value]) => value !== ''),
            ),
            { preserveState: true, preserveScroll: true },
        );
    };

    return (
        <AppLayout
            title={report.name}
            parent={{ label: 'Laporan', href: '/reports' }}
            action={
                ready &&
                count > 0 && (
                    <>
                        <ButtonLink variant="quiet" download href={file('xlsx')}>
                            Unduh Excel
                        </ButtonLink>
                        <ButtonLink variant="quiet" download href={file('pdf')}>
                            Unduh PDF
                        </ButtonLink>
                    </>
                )
            }
        >
            <p className="mb-5 max-w-prose text-muted">{report.description}</p>
            {fields.length > 0 && (
                <form onSubmit={submit} className="mb-6 flex flex-wrap items-end gap-3">
                    {fields.map((field) => (
                        <div key={field.name} className={field.type === 'select' ? 'w-full sm:w-64' : 'w-40'}>
                            <AnyField
                                field={{ ...field, hint: undefined }}
                                compact
                                value={values[field.name]}
                                onChange={(value) => setValues((current) => ({ ...current, [field.name]: value }))}
                            />
                        </div>
                    ))}
                    <Button type="submit" variant="outline">
                        Tampilkan
                    </Button>
                </form>
            )}
            {ready ? (
                <>
                    <ServerTable
                        label={report.name}
                        table={table}
                        empty={<Empty title="Tidak ada data">Ubah tanggal atau filternya.</Empty>}
                    />
                    {hidden > 0 && (
                        <p className="mt-3 text-sm font-medium">
                            {hidden.toLocaleString('id-ID')} baris lagi tidak ditampilkan. Unduhannya lengkap.
                        </p>
                    )}
                    {notes?.map((note) => (
                        <p key={note} className="mt-3 max-w-prose text-sm text-muted">
                            {note}
                        </p>
                    ))}
                </>
            ) : (
                <div className="rounded border border-line bg-white px-6 py-10">
                    <Empty title="Pilih filternya dulu">
                        Laporan ini butuh {fields.find((field) => field.required)?.label.toLowerCase()}.
                    </Empty>
                </div>
            )}
        </AppLayout>
    );
}
