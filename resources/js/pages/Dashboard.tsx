import { Head, usePage } from '@inertiajs/react';
import AppLayout from '../layouts/AppLayout';
import type { SharedProps } from '../types';

const summaryMetrics = [
    { label: 'Active SKUs', value: '0', hint: 'Master Data module pending' },
    { label: 'Open Purchase Orders', value: '0', hint: 'Procurement module pending' },
    { label: 'Open Sales Orders', value: '0', hint: 'Sales module pending' },
    { label: 'Stock Accuracy', value: '—', hint: 'Ledger engine pending' },
];

const nextMilestones = [
    {
        phase: 'Fase 1.1',
        title: 'Foundation & RBAC',
        detail: 'Multi-company, branches, roles, permissions, and immutable audit trail.',
        status: 'In Progress',
    },
    {
        phase: 'Fase 1.2',
        title: 'Master Data',
        detail: 'Products (SKU/UoM), warehouses, customers, and vendors.',
        status: 'Planned',
    },
    {
        phase: 'Fase 1.3',
        title: 'Inventory Ledger Engine',
        detail: 'Append-only stock ledger with idempotency keys and row-level locking.',
        status: 'Planned',
    },
    {
        phase: 'Fase 2',
        title: 'Finance & Auto-Posting',
        detail: 'Chart of accounts, balanced journal engine, AP/AR, and financial reports.',
        status: 'Planned',
    },
];

export default function Dashboard() {
    const { auth } = usePage<SharedProps>().props;
    const firstName = auth?.user?.name?.split(' ')[0] || 'there';

    return (
        <AppLayout title="Dashboard">
            <Head title="Dashboard" />

            <div className="mb-10">
                <p className="text-xs font-medium tracking-[0.16em] text-stone-400 uppercase">ERP Command Center</p>
                <h1 className="mt-2 font-serif text-4xl font-normal tracking-tight text-stone-900">
                    Welcome back, {firstName}
                </h1>
                <p className="mt-2 max-w-2xl text-sm text-stone-500">
                    Your Laravel for Go monolith workspace is ready. Modules will light up here as each ERP phase is
                    completed.
                </p>
            </div>

            {/* Key Metrics — clean open hairline grid */}
            <section
                aria-label="Key metrics"
                className="mb-12 grid grid-cols-1 gap-6 border-y border-stone-200/80 py-7 sm:grid-cols-2 lg:grid-cols-4"
            >
                {summaryMetrics.map((metric) => (
                    <div key={metric.label}>
                        <p className="text-xs font-medium tracking-wide text-stone-500 uppercase">{metric.label}</p>
                        <p className="mt-2 font-serif text-3xl text-stone-900 tabular-nums">{metric.value}</p>
                        <p className="mt-1 text-xs text-stone-400">{metric.hint}</p>
                    </div>
                ))}
            </section>

            {/* Implementation Roadmap */}
            <section aria-label="Implementation roadmap">
                <div className="mb-5 flex items-baseline justify-between">
                    <h2 className="text-sm font-semibold tracking-tight text-stone-900">ERP Implementation Roadmap</h2>
                    <span className="text-xs text-stone-400">Modular Monolith (Go)</span>
                </div>

                <div className="divide-y divide-stone-200/80 border-t border-stone-200/80">
                    {nextMilestones.map((item) => (
                        <div
                            key={item.phase}
                            className="flex flex-col gap-2 py-4 sm:flex-row sm:items-center sm:justify-between"
                        >
                            <div>
                                <div className="flex items-center gap-3">
                                    <span className="text-xs font-medium text-stone-400">{item.phase}</span>
                                    <span className="text-sm font-medium text-stone-900">{item.title}</span>
                                </div>
                                <p className="mt-1 text-xs text-stone-500">{item.detail}</p>
                            </div>
                            <span
                                className={`inline-flex w-fit shrink-0 items-center rounded-full px-2.5 py-0.5 text-[11px] font-medium ${
                                    item.status === 'In Progress'
                                        ? 'bg-amber-100 text-amber-800'
                                        : 'bg-stone-200/70 text-stone-600'
                                }`}
                            >
                                {item.status}
                            </span>
                        </div>
                    ))}
                </div>
            </section>
        </AppLayout>
    );
}
