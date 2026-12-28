import { Head, Link, usePage } from '@inertiajs/react';
import type { PropsWithChildren, ReactNode } from 'react';
import type { SharedProps } from '../types';

interface Props extends PropsWithChildren {
    title: string;
    action?: ReactNode;
}

const navigation = [
    { label: 'Dasbor', href: '/dashboard' },
    { label: 'Stok', href: '/inventory' },
    { label: 'Produk', href: '/products' },
    { label: 'Gudang', href: '/warehouses' },
    { label: 'Pelanggan', href: '/customers' },
    { label: 'Vendor', href: '/vendors' },
];

export default function AppLayout({ title, action, children }: Props) {
    const { props, url } = usePage<SharedProps>();
    const { auth, name, status } = props;
    const path = url.split('?')[0];

    return (
        <div className="min-h-screen bg-canvas text-ink lg:grid lg:grid-cols-[14rem_1fr]">
            <Head title={title} />
            <a
                href="#isi"
                className="sr-only focus:not-sr-only focus:fixed focus:top-3 focus:left-3 focus:z-10 focus:rounded focus:bg-white focus:px-4 focus:py-2"
            >
                Langsung ke isi
            </a>

            <div className="flex flex-col border-line max-lg:border-b lg:sticky lg:top-0 lg:h-screen lg:border-r">
                <div className="flex items-center justify-between gap-4 px-4 pt-4 sm:px-6 lg:pt-7 lg:pb-6">
                    <span className="heading text-lg">{name}</span>
                    <LogoutLink className="lg:hidden" />
                </div>

                <nav aria-label="Menu utama" className="overflow-x-auto px-1 sm:px-3 lg:flex-1 lg:overflow-y-auto">
                    <ul className="flex lg:flex-col">
                        {navigation.map((item) => {
                            const active = path === item.href;

                            return (
                                <li key={item.href}>
                                    <Link
                                        href={item.href}
                                        viewTransition
                                        aria-current={active ? 'page' : undefined}
                                        className={`relative flex min-h-11 items-center px-3 font-medium whitespace-nowrap -outline-offset-2 transition-colors duration-120 ${
                                            active ? 'text-carbon' : 'text-muted hover:text-ink'
                                        }`}
                                    >
                                        {active && (
                                            <span
                                                aria-hidden="true"
                                                className="absolute bg-carbon [view-transition-name:nav-marker] max-lg:inset-x-3 max-lg:bottom-0 max-lg:h-0.75 lg:inset-y-2.5 lg:-left-3 lg:w-0.75"
                                            />
                                        )}
                                        {item.label}
                                    </Link>
                                </li>
                            );
                        })}
                    </ul>
                </nav>

                <div className="flex items-center justify-between gap-3 border-t border-line px-6 py-4 max-lg:hidden">
                    <div className="min-w-0 text-sm">
                        <p className="truncate font-medium">{auth.user?.name}</p>
                        <p className="truncate text-muted">{auth.user?.email}</p>
                    </div>
                    <LogoutLink />
                </div>
            </div>

            <main id="isi" className="min-w-0 px-4 py-6 sm:px-6 lg:px-10 lg:py-7">
                <header className="flex min-h-10 flex-wrap items-center justify-between gap-x-6 gap-y-4">
                    <h1 tabIndex={-1} className="heading text-3xl">
                        {title}
                    </h1>
                    {action}
                </header>
                <p role="status" className="mt-2 min-h-6 text-sm font-medium text-carbon">
                    {status}
                </p>
                <div className="mt-4">{children}</div>
            </main>
        </div>
    );
}

function LogoutLink({ className = '' }: { className?: string }) {
    return (
        <Link
            href="/logout"
            method="post"
            as="button"
            className={`-mr-2 min-h-9 shrink-0 cursor-pointer rounded px-2 text-sm font-medium text-muted transition-colors duration-120 hover:text-ink pointer-coarse:min-h-11 ${className}`}
        >
            Keluar
        </Link>
    );
}
