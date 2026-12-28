import { router } from '@inertiajs/react';
import { type FormEvent, type ReactNode, useEffect, useRef, useState } from 'react';
import type { FormField, Values } from '../types';
import Button from './Button';
import { AnyField, defaultsOf } from './Field';

interface Props {
    title: string;
    action: string;
    method?: 'post' | 'put';
    submitLabel: string;
    fields: FormField[];
    values?: Values;
    onClose: () => void;
    children?: ReactNode;
}

/** A form on a carbon-copy sheet that slides in beside the table it belongs to. */
export default function Sheet({
    title,
    action,
    method = 'post',
    submitLabel,
    fields,
    values,
    onClose,
    children,
}: Props) {
    const dialog = useRef<HTMLDialogElement>(null);
    const [data, setData] = useState<Values>(() => ({ ...defaultsOf(fields), ...values }));
    const [errors, setErrors] = useState<Record<string, string>>({});
    const [processing, setProcessing] = useState(false);

    useEffect(() => {
        dialog.current?.showModal();
        requestAnimationFrame(() =>
            dialog.current?.querySelector<HTMLElement>('form input, form select, form textarea')?.focus(),
        );
    }, []);

    const submit = (event: FormEvent) => {
        event.preventDefault();
        const send = Object.fromEntries(fields.map((field) => [field.name, data[field.name] ?? null]));
        router[method](action, send as Record<string, string>, {
            preserveState: true,
            preserveScroll: true,
            onStart: () => setProcessing(true),
            onFinish: () => setProcessing(false),
            onSuccess: () => dialog.current?.close(),
            onError: (failed) => {
                setErrors(failed);
                requestAnimationFrame(() => dialog.current?.querySelector<HTMLElement>('[aria-invalid=true]')?.focus());
            },
        });
    };

    const known = new Set(fields.map((field) => field.name));
    const others = Object.entries(errors).filter(([name]) => !known.has(name));

    return (
        <dialog
            ref={dialog}
            aria-label={title}
            className="sheet"
            // Waits for the sheet to slide out before it unmounts.
            onClose={() => setTimeout(onClose, 320)}
        >
            <div aria-hidden="true" className="ply ply-yellow" />
            <div aria-hidden="true" className="ply ply-pink" />
            <div className="ply ply-top">
                <form onSubmit={submit} className="flex h-full flex-col">
                    <h2 className="heading border-b border-line px-6 py-5 text-xl sm:px-8">{title}</h2>
                    <div className="flex-1 space-y-5 overflow-y-auto px-6 py-6 sm:px-8">
                        {children}
                        {fields.map((field) => (
                            <AnyField
                                key={field.name}
                                field={field}
                                value={data[field.name]}
                                error={errors[field.name]}
                                onChange={(value) => setData((current) => ({ ...current, [field.name]: value }))}
                            />
                        ))}
                        {others.map(([name, message]) => (
                            <p key={name} role="alert" className="text-sm text-danger">
                                {message}
                            </p>
                        ))}
                    </div>
                    <div className="flex gap-2 border-t border-line px-6 py-4 sm:px-8">
                        <Button type="submit" disabled={processing}>
                            {processing ? 'Menyimpan…' : submitLabel}
                        </Button>
                        <Button variant="quiet" onClick={() => dialog.current?.close()}>
                            Batal
                        </Button>
                    </div>
                </form>
            </div>
        </dialog>
    );
}
