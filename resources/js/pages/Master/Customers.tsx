import { Form, Head, router } from '@inertiajs/react';
import { useState } from 'react';
import AppLayout from '../../layouts/AppLayout';

interface Customer {
    id: number;
    code: string;
    name: string;
    email: string | null;
    phone: string | null;
    credit_limit: string;
}

interface Props {
    customers: Customer[];
}

const formatIDR = (amount: string) =>
    new Intl.NumberFormat('id-ID', {
        style: 'currency',
        currency: 'IDR',
        maximumFractionDigits: 0,
    }).format(Number(amount));

export default function Customers({ customers }: Props) {
    const [showForm, setShowForm] = useState(false);

    const handleDelete = (id: number, name: string) => {
        if (!window.confirm(`Delete customer "${name}"?`)) return;
        router.delete(`/customers/${id}`);
    };

    return (
        <AppLayout title="Customers">
            <Head title="Customers" />

            <div className="mb-8 flex flex-wrap items-end justify-between gap-4">
                <div>
                    <p className="text-xs font-medium tracking-[0.16em] text-stone-400 uppercase">Master Data</p>
                    <h1 className="mt-2 font-serif text-4xl font-normal tracking-tight text-stone-900">Customers</h1>
                </div>
                <button
                    type="button"
                    onClick={() => setShowForm((v) => !v)}
                    className="cursor-pointer rounded-full bg-stone-900 px-5 py-2.5 text-xs font-medium text-white transition-all duration-200 hover:-translate-y-0.5 hover:bg-stone-800"
                >
                    {showForm ? 'Close form' : '+ New customer'}
                </button>
            </div>

            {showForm && (
                <Form
                    action="/customers"
                    method="post"
                    onSuccess={() => setShowForm(false)}
                    className="mb-10 border-y border-stone-200 py-6"
                >
                    {({ errors, processing }) => (
                        <div className="grid grid-cols-1 gap-5 sm:grid-cols-2 lg:grid-cols-5">
                            <div>
                                <label
                                    htmlFor="code"
                                    className="block text-xs font-medium tracking-wide text-stone-500 uppercase"
                                >
                                    Code
                                </label>
                                <input
                                    id="code"
                                    name="code"
                                    type="text"
                                    required
                                    placeholder="CUST-001"
                                    className="mt-1.5 w-full border-0 border-b border-stone-300 bg-transparent px-0 py-2 text-sm text-stone-900 focus:border-stone-900 focus:outline-none focus:ring-0"
                                />
                                {errors.code && <p className="mt-1 text-xs text-red-600">{errors.code}</p>}
                            </div>

                            <div className="lg:col-span-2">
                                <label
                                    htmlFor="name"
                                    className="block text-xs font-medium tracking-wide text-stone-500 uppercase"
                                >
                                    Name
                                </label>
                                <input
                                    id="name"
                                    name="name"
                                    type="text"
                                    required
                                    placeholder="PT Maju Jaya"
                                    className="mt-1.5 w-full border-0 border-b border-stone-300 bg-transparent px-0 py-2 text-sm text-stone-900 focus:border-stone-900 focus:outline-none focus:ring-0"
                                />
                                {errors.name && <p className="mt-1 text-xs text-red-600">{errors.name}</p>}
                            </div>

                            <div>
                                <label
                                    htmlFor="email"
                                    className="block text-xs font-medium tracking-wide text-stone-500 uppercase"
                                >
                                    Email
                                </label>
                                <input
                                    id="email"
                                    name="email"
                                    type="email"
                                    placeholder="billing@company.com"
                                    className="mt-1.5 w-full border-0 border-b border-stone-300 bg-transparent px-0 py-2 text-sm text-stone-900 focus:border-stone-900 focus:outline-none focus:ring-0"
                                />
                            </div>

                            <div>
                                <label
                                    htmlFor="credit_limit"
                                    className="block text-xs font-medium tracking-wide text-stone-500 uppercase"
                                >
                                    Credit limit
                                </label>
                                <input
                                    id="credit_limit"
                                    name="credit_limit"
                                    type="number"
                                    step="0.01"
                                    min="0"
                                    defaultValue="0"
                                    className="mt-1.5 w-full border-0 border-b border-stone-300 bg-transparent px-0 py-2 text-sm text-stone-900 tabular-nums focus:border-stone-900 focus:outline-none focus:ring-0"
                                />
                            </div>

                            <div className="flex items-end gap-3 sm:col-span-2 lg:col-span-5">
                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="cursor-pointer rounded-full bg-stone-900 px-6 py-2 text-xs font-medium text-white transition-colors hover:bg-stone-800 disabled:opacity-60"
                                >
                                    {processing ? 'Saving...' : 'Save customer'}
                                </button>
                                <button
                                    type="button"
                                    onClick={() => setShowForm(false)}
                                    className="cursor-pointer text-xs font-medium text-stone-500 hover:text-stone-900"
                                >
                                    Cancel
                                </button>
                            </div>
                        </div>
                    )}
                </Form>
            )}

            <div className="overflow-x-auto border-t border-stone-200/80">
                <table className="w-full text-left text-sm">
                    <thead>
                        <tr className="border-b border-stone-200/80 text-xs font-medium tracking-wide text-stone-500 uppercase">
                            <th className="py-3.5 pr-4">Code</th>
                            <th className="py-3.5 pr-4">Name</th>
                            <th className="py-3.5 pr-4">Email</th>
                            <th className="py-3.5 pr-4 text-right">Credit Limit</th>
                            <th className="py-3.5 text-right">Action</th>
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-stone-200/80">
                        {customers.length === 0 ? (
                            <tr>
                                <td colSpan={5} className="py-12 text-center text-sm text-stone-400">
                                    No customers yet. Click &ldquo;+ New customer&rdquo; to add your first customer.
                                </td>
                            </tr>
                        ) : (
                            customers.map((c) => (
                                <tr key={c.id} className="transition-colors hover:bg-stone-100/60">
                                    <td className="py-3.5 pr-4 font-mono text-xs text-stone-600">{c.code}</td>
                                    <td className="py-3.5 pr-4 font-medium text-stone-900">{c.name}</td>
                                    <td className="py-3.5 pr-4 text-xs text-stone-500">{c.email || '—'}</td>
                                    <td className="py-3.5 pr-4 text-right text-stone-900 tabular-nums">
                                        {formatIDR(c.credit_limit)}
                                    </td>
                                    <td className="py-3.5 text-right">
                                        <button
                                            type="button"
                                            onClick={() => handleDelete(c.id, c.name)}
                                            className="cursor-pointer text-xs font-medium text-stone-400 transition-colors hover:text-red-600"
                                        >
                                            Delete
                                        </button>
                                    </td>
                                </tr>
                            ))
                        )}
                    </tbody>
                </table>
            </div>
        </AppLayout>
    );
}
