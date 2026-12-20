import { Form, Head, router } from '@inertiajs/react';
import { useState } from 'react';
import AppLayout from '../../layouts/AppLayout';

interface Warehouse {
    id: number;
    code: string;
    name: string;
    address: string | null;
    is_active: boolean;
}

interface Props {
    warehouses: Warehouse[];
}

export default function Warehouses({ warehouses }: Props) {
    const [showForm, setShowForm] = useState(false);

    const handleDelete = (id: number, name: string) => {
        if (!window.confirm(`Delete warehouse "${name}"?`)) return;
        router.delete(`/warehouses/${id}`);
    };

    return (
        <AppLayout title="Warehouses">
            <Head title="Warehouses" />

            <div className="mb-8 flex flex-wrap items-end justify-between gap-4">
                <div>
                    <p className="text-xs font-medium tracking-[0.16em] text-stone-400 uppercase">Master Data</p>
                    <h1 className="mt-2 font-serif text-4xl font-normal tracking-tight text-stone-900">Warehouses</h1>
                </div>
                <button
                    type="button"
                    onClick={() => setShowForm((v) => !v)}
                    className="cursor-pointer rounded-full bg-stone-900 px-5 py-2.5 text-xs font-medium text-white transition-all duration-200 hover:-translate-y-0.5 hover:bg-stone-800"
                >
                    {showForm ? 'Close form' : '+ New warehouse'}
                </button>
            </div>

            {showForm && (
                <Form
                    action="/warehouses"
                    method="post"
                    onSuccess={() => setShowForm(false)}
                    className="mb-10 border-y border-stone-200 py-6"
                >
                    {({ errors, processing }) => (
                        <div className="grid grid-cols-1 gap-5 sm:grid-cols-2 lg:grid-cols-4">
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
                                    placeholder="WH-01"
                                    className="mt-1.5 w-full border-0 border-b border-stone-300 bg-transparent px-0 py-2 text-sm text-stone-900 focus:border-stone-900 focus:outline-none focus:ring-0"
                                />
                                {errors.code && <p className="mt-1 text-xs text-red-600">{errors.code}</p>}
                            </div>

                            <div>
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
                                    placeholder="Main Warehouse"
                                    className="mt-1.5 w-full border-0 border-b border-stone-300 bg-transparent px-0 py-2 text-sm text-stone-900 focus:border-stone-900 focus:outline-none focus:ring-0"
                                />
                                {errors.name && <p className="mt-1 text-xs text-red-600">{errors.name}</p>}
                            </div>

                            <div className="sm:col-span-2">
                                <label
                                    htmlFor="address"
                                    className="block text-xs font-medium tracking-wide text-stone-500 uppercase"
                                >
                                    Address
                                </label>
                                <input
                                    id="address"
                                    name="address"
                                    type="text"
                                    placeholder="Optional street address"
                                    className="mt-1.5 w-full border-0 border-b border-stone-300 bg-transparent px-0 py-2 text-sm text-stone-900 focus:border-stone-900 focus:outline-none focus:ring-0"
                                />
                            </div>

                            <div className="flex items-end gap-3 sm:col-span-2 lg:col-span-4">
                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="cursor-pointer rounded-full bg-stone-900 px-6 py-2 text-xs font-medium text-white transition-colors hover:bg-stone-800 disabled:opacity-60"
                                >
                                    {processing ? 'Saving...' : 'Save warehouse'}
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
                            <th className="py-3.5 pr-4">Address</th>
                            <th className="py-3.5 text-right">Action</th>
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-stone-200/80">
                        {warehouses.length === 0 ? (
                            <tr>
                                <td colSpan={4} className="py-12 text-center text-sm text-stone-400">
                                    No warehouses yet. Click &ldquo;+ New warehouse&rdquo; to add your first location.
                                </td>
                            </tr>
                        ) : (
                            warehouses.map((w) => (
                                <tr key={w.id} className="transition-colors hover:bg-stone-100/60">
                                    <td className="py-3.5 pr-4 font-mono text-xs text-stone-600">{w.code}</td>
                                    <td className="py-3.5 pr-4 font-medium text-stone-900">{w.name}</td>
                                    <td className="py-3.5 pr-4 text-xs text-stone-500">{w.address || '—'}</td>
                                    <td className="py-3.5 text-right">
                                        <button
                                            type="button"
                                            onClick={() => handleDelete(w.id, w.name)}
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
