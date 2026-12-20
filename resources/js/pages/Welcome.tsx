import { Head, Link, usePage } from '@inertiajs/react';
import type { SharedProps } from '../types';

interface Props {
    laravelVersion: string;
}

export default function Welcome({ laravelVersion }: Props) {
    const { auth, name } = usePage<SharedProps>().props;
    const isAuthenticated = Boolean(auth?.user);

    return (
        <div className="relative min-h-screen overflow-hidden bg-stone-50 text-stone-900">
            <Head title="Welcome" />

            <div aria-hidden="true" className="pointer-events-none absolute inset-0 overflow-hidden">
                <div className="animate-auth-float motion-reduce:animate-none absolute -top-32 -left-24 h-[28rem] w-[28rem] rounded-full bg-amber-200/45 blur-3xl" />
                <div className="animate-auth-float-reverse motion-reduce:animate-none absolute -right-24 bottom-0 h-[30rem] w-[30rem] rounded-full bg-stone-300/50 blur-3xl" />
                <div className="animate-auth-float motion-reduce:animate-none absolute top-1/2 left-1/2 h-80 w-80 -translate-x-1/2 -translate-y-1/2 rounded-full bg-orange-100/55 blur-3xl" />
            </div>

            <div className="relative mx-auto flex min-h-screen w-full max-w-5xl flex-col px-6 py-8 sm:px-10">
                <header className="flex items-center justify-between">
                    <Link
                        href="/"
                        className="group inline-flex items-center gap-2.5 text-sm font-semibold tracking-tight text-stone-900 transition-opacity hover:opacity-75"
                    >
                        <span className="h-2.5 w-2.5 rounded-full bg-stone-900 transition-transform duration-300 ease-out group-hover:scale-125" />
                        <span>{name || 'Laravel'}</span>
                    </Link>

                    <nav className="flex items-center gap-5">
                        {isAuthenticated ? (
                            <Link
                                href="/dashboard"
                                className="rounded-full bg-stone-900 px-4 py-2 text-xs font-medium text-white transition-all duration-300 hover:-translate-y-0.5 hover:bg-stone-800 hover:shadow-md"
                            >
                                Dashboard
                            </Link>
                        ) : (
                            <>
                                <Link
                                    href="/login"
                                    className="text-xs font-medium text-stone-600 transition-colors hover:text-stone-900"
                                >
                                    Sign in
                                </Link>
                                <Link
                                    href="/login"
                                    className="rounded-full bg-stone-900 px-4 py-2 text-xs font-medium text-white transition-all duration-300 hover:-translate-y-0.5 hover:bg-stone-800 hover:shadow-md"
                                >
                                    Get started
                                </Link>
                            </>
                        )}
                    </nav>
                </header>

                <main className="flex flex-1 flex-col justify-center py-20">
                    <p className="mb-5 text-xs font-medium tracking-[0.2em] text-stone-500 uppercase">
                        Laravel for Go &middot; v{laravelVersion}
                    </p>

                    <h1 className="max-w-3xl font-serif text-5xl leading-[1.08] font-normal tracking-tight text-stone-900 sm:text-7xl">
                        Build fast, stay simple, ship with confidence.
                    </h1>

                    <p className="mt-6 max-w-xl text-base leading-relaxed text-stone-600 sm:text-lg">
                        A clean full-stack starter powered by Go, Inertia, React, and Tailwind CSS — ready for
                        authentication, APIs, and modern web experiences.
                    </p>

                    <div className="mt-10 flex flex-wrap items-center gap-5">
                        <Link
                            href={isAuthenticated ? '/dashboard' : '/login'}
                            className="group inline-flex items-center gap-2.5 rounded-full bg-stone-900 px-7 py-3.5 text-sm font-medium text-white transition-all duration-300 ease-out hover:-translate-y-0.5 hover:bg-stone-800 hover:shadow-lg hover:shadow-stone-900/15"
                        >
                            <span>{isAuthenticated ? 'Go to Dashboard' : 'Get started'}</span>
                            <span className="transition-transform duration-300 group-hover:translate-x-1">&rarr;</span>
                        </Link>

                        <a
                            href="https://laravel.com/go/docs"
                            target="_blank"
                            rel="noreferrer"
                            className="text-sm font-medium text-stone-600 underline decoration-stone-300 underline-offset-4 transition-colors hover:text-stone-900 hover:decoration-stone-900"
                        >
                            Read documentation
                        </a>
                    </div>
                </main>

                <footer className="flex flex-wrap items-center justify-between gap-4 border-t border-stone-200/80 pt-6 text-xs text-stone-500">
                    <span>{name || 'Laravel'} &middot; Full-stack Go starter</span>
                    <div className="flex items-center gap-6">
                        <span>Inertia + React</span>
                        <span>PostgreSQL</span>
                        <span>Tailwind CSS</span>
                    </div>
                </footer>
            </div>
        </div>
    );
}
