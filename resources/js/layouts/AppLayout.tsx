import { Link, router, usePage } from '@inertiajs/react';
import { type PropsWithChildren, useState } from 'react';
import type { SharedProps } from '../types';

interface AppLayoutProps extends PropsWithChildren {
    title?: string;
}

interface NavItem {
    label: string;
    href: string;
    badge?: string;
    active?: boolean;
}

const navGroups: { heading: string; items: NavItem[] }[] = [
    {
        heading: 'Overview',
        items: [{ label: 'Dashboard', href: '/dashboard' }],
    },
    {
        heading: 'Master Data',
        items: [
            { label: 'Products', href: '/products' },
            { label: 'Warehouses', href: '#', badge: 'Soon' },
            { label: 'Customers', href: '#', badge: 'Soon' },
            { label: 'Vendors', href: '#', badge: 'Soon' },
        ],
    },
    {
        heading: 'Operations',
        items: [
            { label: 'Inventory', href: '#', badge: 'Soon' },
            { label: 'Procurement', href: '#', badge: 'Soon' },
            { label: 'Sales', href: '#', badge: 'Soon' },
        ],
    },
    {
        heading: 'Finance',
        items: [
            { label: 'Chart of Accounts', href: '#', badge: 'Soon' },
            { label: 'Journals', href: '#', badge: 'Soon' },
            { label: 'Reports', href: '#', badge: 'Soon' },
        ],
    },
];

export default function AppLayout({ title, children }: AppLayoutProps) {
    const page = usePage<SharedProps>();
    const { auth, name, status } = page.props;
    const currentUrl = page.url;
    const [sidebarOpen, setSidebarOpen] = useState(false);

    const handleLogout = () => {
        router.post('/logout');
    };

    const userInitial = auth?.user?.name?.charAt(0)?.toUpperCase() || 'U';

    return (
        <div className="min-h-screen bg-stone-50 text-stone-900">
            {/* Mobile overlay */}
            {sidebarOpen && (
                <div
                    aria-hidden="true"
                    onClick={() => setSidebarOpen(false)}
                    className="fixed inset-0 z-30 bg-stone-900/20 backdrop-blur-[1px] lg:hidden"
                />
            )}

            {/* Sidebar */}
            <aside
                className={`fixed inset-y-0 left-0 z-40 flex w-64 flex-col border-r border-stone-200/80 bg-stone-50/95 transition-transform duration-300 ease-out lg:translate-x-0 ${
                    sidebarOpen ? 'translate-x-0' : '-translate-x-full'
                }`}
            >
                <div className="flex h-16 items-center justify-between px-6">
                    <Link
                        href="/dashboard"
                        className="group inline-flex items-center gap-2.5 text-sm font-semibold tracking-tight text-stone-900"
                    >
                        <span className="h-2.5 w-2.5 rounded-full bg-stone-900 transition-transform duration-300 group-hover:scale-125" />
                        <span>{name || 'Laravel ERP'}</span>
                    </Link>
                    <button
                        type="button"
                        onClick={() => setSidebarOpen(false)}
                        aria-label="Close sidebar"
                        className="cursor-pointer rounded-md p-1 text-stone-500 hover:text-stone-900 lg:hidden"
                    >
                        &times;
                    </button>
                </div>

                <nav aria-label="Main navigation" className="flex-1 overflow-y-auto px-4 py-4">
                    <div className="space-y-7">
                        {navGroups.map((group) => (
                            <div key={group.heading}>
                                <p className="mb-2 px-2 text-[11px] font-medium tracking-[0.14em] text-stone-400 uppercase">
                                    {group.heading}
                                </p>
                                <ul className="space-y-0.5">
                                    {group.items.map((item) => {
                                        const isActive = item.href !== '#' && currentUrl.startsWith(item.href);
                                        return (
                                            <li key={item.label}>
                                                {item.href !== '#' ? (
                                                    <Link
                                                        href={item.href}
                                                        className={`flex items-center justify-between rounded-lg px-3 py-2 text-sm font-medium transition-colors ${
                                                            isActive
                                                                ? 'bg-stone-900 text-white'
                                                                : 'text-stone-600 hover:bg-stone-200/60 hover:text-stone-900'
                                                        }`}
                                                    >
                                                        <span>{item.label}</span>
                                                    </Link>
                                                ) : (
                                                    <span
                                                        aria-disabled="true"
                                                        className="flex cursor-default items-center justify-between rounded-lg px-3 py-2 text-sm text-stone-400"
                                                    >
                                                        <span>{item.label}</span>
                                                        {item.badge && (
                                                            <span className="text-[10px] font-medium tracking-wide text-stone-400 uppercase">
                                                                {item.badge}
                                                            </span>
                                                        )}
                                                    </span>
                                                )}
                                            </li>
                                        );
                                    })}
                                </ul>
                            </div>
                        ))}
                    </div>
                </nav>

                <div className="border-t border-stone-200/80 p-4">
                    <div className="flex items-center gap-3">
                        <div className="flex h-8 w-8 shrink-0 items-center justify-center rounded-full bg-stone-200 text-xs font-semibold text-stone-700">
                            {userInitial}
                        </div>
                        <div className="min-w-0 flex-1">
                            <p className="truncate text-sm font-medium text-stone-900">{auth?.user?.name || 'User'}</p>
                            <p className="truncate text-xs text-stone-500">{auth?.user?.email || ''}</p>
                        </div>
                        <button
                            type="button"
                            onClick={handleLogout}
                            className="cursor-pointer rounded-md px-2 py-1 text-xs font-medium text-stone-500 transition-colors hover:bg-stone-200/70 hover:text-stone-900"
                        >
                            Logout
                        </button>
                    </div>
                </div>
            </aside>

            {/* Main area */}
            <div className="flex min-h-screen flex-col lg:pl-64">
                <header className="sticky top-0 z-20 flex h-16 items-center justify-between border-b border-stone-200/80 bg-stone-50/90 px-6 backdrop-blur-xs">
                    <div className="flex items-center gap-3">
                        <button
                            type="button"
                            onClick={() => setSidebarOpen(true)}
                            aria-label="Open sidebar"
                            className="cursor-pointer rounded-md border border-stone-200 px-2.5 py-1.5 text-xs font-medium text-stone-700 hover:bg-stone-100 lg:hidden"
                        >
                            Menu
                        </button>
                        {title && <span className="text-sm font-medium text-stone-600">{title}</span>}
                    </div>
                    <span className="text-xs text-stone-400">Workspace &middot; Default Branch</span>
                </header>

                <main className="mx-auto w-full max-w-6xl flex-1 px-6 py-10">
                    {typeof status === 'string' && status.length > 0 && (
                        <div className="mb-6 border-l-2 border-emerald-500 py-1 pl-3.5 text-sm text-emerald-800">
                            {status}
                        </div>
                    )}
                    {children}
                </main>
            </div>
        </div>
    );
}
