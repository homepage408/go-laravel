import { Form } from '@inertiajs/react';
import { type ReactNode, useRef, useState } from 'react';
import Button from './Button';

interface Props {
    trigger: string;
    title: string;
    action: string;
    submitLabel: string;
    disabled?: boolean;
    children: (errors: Record<string, string>) => ReactNode;
}

/** A form on a carbon-copy sheet that slides in beside the table it adds to. */
export default function SheetForm({ trigger, title, action, submitLabel, disabled, children }: Props) {
    const dialog = useRef<HTMLDialogElement>(null);
    const [session, setSession] = useState(0);

    const open = () => {
        setSession((current) => current + 1);
        dialog.current?.showModal();
        requestAnimationFrame(() => focusFirst('input:not([type=hidden]), select'));
    };

    const focusFirst = (selector: string) => dialog.current?.querySelector<HTMLElement>(selector)?.focus();

    return (
        <>
            <Button onClick={open} disabled={disabled}>
                {trigger}
            </Button>

            <dialog ref={dialog} aria-label={title} className="sheet">
                <div aria-hidden="true" className="ply ply-yellow" />
                <div aria-hidden="true" className="ply ply-pink" />
                <div className="ply ply-top">
                    <Form
                        key={session}
                        action={action}
                        method="post"
                        options={{ preserveState: true, preserveScroll: true }}
                        onSuccess={() => dialog.current?.close()}
                        onError={() => requestAnimationFrame(() => focusFirst('[aria-invalid=true]'))}
                        className="flex h-full flex-col"
                    >
                        {({ errors, processing }) => (
                            <>
                                <h2 className="heading border-b border-line px-6 py-5 text-xl sm:px-8">{title}</h2>
                                <div className="flex-1 space-y-5 overflow-y-auto px-6 py-6 sm:px-8">
                                    {children(errors)}
                                </div>
                                <div className="flex gap-2 border-t border-line px-6 py-4 sm:px-8">
                                    <Button type="submit" disabled={processing}>
                                        {processing ? 'Menyimpan…' : submitLabel}
                                    </Button>
                                    <Button variant="quiet" onClick={() => dialog.current?.close()}>
                                        Batal
                                    </Button>
                                </div>
                            </>
                        )}
                    </Form>
                </div>
            </dialog>
        </>
    );
}
