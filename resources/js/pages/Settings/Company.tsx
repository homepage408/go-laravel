import { router } from '@inertiajs/react';
import { useState } from 'react';
import Button from '../../components/Button';
import { AnyField } from '../../components/Field';
import Sheet from '../../components/Sheet';
import AppLayout from '../../layouts/AppLayout';
import type { FormField, Values } from '../../types';

interface Props {
    fields: FormField[];
    values: Values;
    newFields: FormField[];
}

export default function Company({ fields, values, newFields }: Props) {
    const [data, setData] = useState<Values>(() =>
        Object.fromEntries(fields.map((field) => [field.name, values[field.name] ?? ''])),
    );
    const [errors, setErrors] = useState<Record<string, string>>({});
    const [busy, setBusy] = useState(false);
    const [adding, setAdding] = useState(false);

    return (
        <AppLayout
            title="Perusahaan"
            action={
                <Button variant="outline" onClick={() => setAdding(true)}>
                    Tambah perusahaan
                </Button>
            }
        >
            <form
                onSubmit={(event) => {
                    event.preventDefault();
                    const body = Object.fromEntries(
                        Object.entries(data).map(([name, value]) => [name, value === '' ? null : value]),
                    );
                    router.put('/settings/company', body as Record<string, string>, {
                        preserveScroll: true,
                        preserveState: true,
                        onStart: () => setBusy(true),
                        onFinish: () => setBusy(false),
                        onSuccess: () => setErrors({}),
                        onError: setErrors,
                    });
                }}
                className="grid max-w-3xl gap-x-6 gap-y-5 sm:grid-cols-2"
            >
                {fields.map((field) => (
                    <div key={field.name} className={field.type === 'textarea' ? 'sm:col-span-2' : ''}>
                        <AnyField
                            field={field}
                            value={data[field.name]}
                            error={errors[field.name]}
                            onChange={(value) => setData((current) => ({ ...current, [field.name]: value }))}
                        />
                    </div>
                ))}
                <div className="border-t border-line pt-5 sm:col-span-2">
                    <Button type="submit" disabled={busy}>
                        {busy ? 'Menyimpan…' : 'Simpan'}
                    </Button>
                </div>
            </form>
            {adding && (
                <Sheet
                    title="Tambah perusahaan"
                    action="/settings/companies"
                    submitLabel="Buat"
                    fields={newFields}
                    onClose={() => setAdding(false)}
                >
                    <p className="text-muted">
                        Perusahaan baru langsung mendapat bagan akun, pajak, dan aturan persetujuan bawaan. Datanya
                        terpisah dari perusahaan ini.
                    </p>
                </Sheet>
            )}
        </AppLayout>
    );
}
