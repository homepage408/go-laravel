import { type ReactNode, useEffect, useRef } from 'react';

/** A small dialog that is open for as long as it is rendered. */
export default function Dialog({
    title,
    onClose,
    children,
}: {
    title: string;
    onClose: () => void;
    children: ReactNode;
}) {
    const dialog = useRef<HTMLDialogElement>(null);

    useEffect(() => {
        dialog.current?.showModal();
    }, []);

    return (
        <dialog ref={dialog} aria-label={title} className="confirm" onClose={onClose}>
            <h2 className="heading text-xl">{title}</h2>
            {children}
        </dialog>
    );
}
