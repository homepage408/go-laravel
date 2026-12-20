import { Link, usePage } from '@inertiajs/react';
import type { PropsWithChildren } from 'react';
import type { SharedProps } from '../types';

interface AuthLayoutProps extends PropsWithChildren {
    title?: string;
    description?: string;
}

export default function AuthLayout({ title, description, children }: AuthLayoutProps) {
    const { name } = usePage<SharedProps>().props;

    return (
        <div className="relative min-h-screen overflow-hidden bg-stone-50 text-stone-900">
            <div aria-hidden="true" className="pointer-events-none absolute inset-0 overflow-hidden">
                <div className="animate-auth-float motion-reduce:animate-none absolute -top-28 -left-24 h-96 w-96 rounded-full bg-amber-200/45 blur-3xl" />
                <div className="animate-auth-float-reverse motion-reduce:animate-none absolute -right-24 bottom-0 h-[28rem] w-[28rem] rounded-full bg-stone-300/50 blur-3xl" />
                <div className="animate-auth-float motion-reduce:animate-none absolute top-1/3 left-1/2 h-72 w-72 -translate-x-1/2 rounded-full bg-orange-100/60 blur-3xl" />
            </div>

            <div className="relative mx-auto flex min-h-screen w-full max-w-md flex-col justify-center px-6 py-12 sm:px-8">
                <header className="mb-10 flex items-center justify-between">
                    <Link
                        href="/"
                        className="group inline-flex items-center gap-2.5 text-sm font-semibold tracking-tight text-stone-900 transition-opacity hover:opacity-75"
                    >
                        <span className="h-2.5 w-2.5 rounded-full bg-stone-900 transition-transform duration-300 ease-out group-hover:scale-125" />
                        <span>{name || 'Laravel'}</span>
                    </Link>
                    <Link
                        href="/"
                        className="text-xs font-medium text-stone-500 transition-colors hover:text-stone-900"
                    >
                        Back to home
                    </Link>
                </header>

                {(title || description) && (
                    <div className="mb-8">
                        {title && (
                            <h1 className="font-serif text-4xl font-normal tracking-tight text-stone-900">{title}</h1>
                        )}
                        {description && <p className="mt-2 text-sm text-stone-500">{description}</p>}
                    </div>
                )}

                <main className="w-full">{children}</main>
            </div>
        </div>
    );
}
