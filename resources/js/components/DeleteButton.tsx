import { router } from '@inertiajs/react';
import { useRef, useState } from 'react';
import Button from './Button';

interface Props {
    kind: string;
    name: string;
    href: string;
}

export default function DeleteButton({ kind, name, href }: Props) {
    const dialog = useRef<HTMLDialogElement>(null);
    const cancel = useRef<HTMLButtonElement>(null);
    const [processing, setProcessing] = useState(false);
    const [error, setError] = useState<string>();

    const open = () => {
        setError(undefined);
        dialog.current?.showModal();
        cancel.current?.focus();
    };

    const destroy = () => {
        router.delete(href, {
            preserveState: true,
            preserveScroll: true,
            onStart: () => setProcessing(true),
            onFinish: () => setProcessing(false),
            onError: (errors) => {
                setError(errors.delete ?? 'Data tidak dapat dihapus. Coba lagi.');
                cancel.current?.focus();
            },
            // The row and its button are gone, so return focus to the page...
            onSuccess: () => document.querySelector('h1')?.focus(),
        });
    };

    return (
        <>
            <button
                type="button"
                onClick={open}
                aria-label={`Hapus ${kind} ${name}`}
                className="-my-1 cursor-pointer rounded px-2 py-1 text-sm font-medium text-muted transition-colors duration-120 hover:text-danger pointer-coarse:min-h-11"
            >
                Hapus
            </button>

            <dialog ref={dialog} aria-label={`Hapus ${kind}`} className="confirm">
                <h2 className="heading text-xl">Hapus {kind} ini?</h2>
                <p className="mt-2 text-muted">
                    <strong className="font-semibold text-ink">{name}</strong> akan dihapus permanen.
                </p>
                <p role="alert" className="text-sm text-danger not-empty:mt-3">
                    {error}
                </p>
                <div className="mt-6 flex gap-2">
                    <Button variant="danger" onClick={destroy} disabled={processing}>
                        {processing ? 'Menghapus…' : `Hapus ${kind}`}
                    </Button>
                    <Button ref={cancel} variant="quiet" onClick={() => dialog.current?.close()}>
                        Batal
                    </Button>
                </div>
            </dialog>
        </>
    );
}
