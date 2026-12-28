import { usePage } from '@inertiajs/react';
import type { PropsWithChildren } from 'react';
import type { SharedProps } from '../types';

export default function AuthLayout({ title, children }: PropsWithChildren<{ title: string }>) {
    const { name } = usePage<SharedProps>().props;

    return (
        <main className="flex min-h-screen items-center justify-center bg-canvas text-ink">
            <div className="receipt relative w-full max-w-120">
                <div aria-hidden="true" className="ply ply-yellow" />
                <div aria-hidden="true" className="ply ply-pink" />
                <div aria-hidden="true" className="ply ply-top" />
                <div className="relative py-14 pr-9 pl-13 sm:py-16 sm:pr-14 sm:pl-18">
                    <p className="font-medium text-muted">{name}</p>
                    <h1 className="heading mt-1 text-3xl">{title}</h1>
                    {children}
                </div>
            </div>
        </main>
    );
}
