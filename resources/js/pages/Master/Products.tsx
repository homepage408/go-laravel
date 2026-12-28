import { Form, Head, router } from '@inertiajs/react';
import { useState } from 'react';
import AppLayout from '../../layouts/AppLayout';

interface UOM {
    id: number;
    code: string;
    name: string;
}

interface Product {
    id: number;
    sku: string;
    name: string;
    uom_id: number;
    standard_cost: string;
    selling_price: string;
    is_active: boolean;
}

interface Props {
    products: Product[];
    uoms: UOM[];
}

const formatIDR = (amount: string) =>
    new Intl.NumberFormat('id-ID', {
        style: 'currency',
        currency: 'IDR',
        maximumFractionDigits: 0,
    }).format(Number(amount));

export default function Products({ products, uoms }: Props) {
    const [showForm, setShowForm] = useState(false);
    const uomMap = new Map(uoms.map((u) => [u.id, u.code]));

    const handleDelete = (id: number, name: string) => {
        if (!window.confirm(`Delete product "${name}"?`)) return;
        router.delete(`/products/${id}`);
    };

    return (
        <AppLayout title="Products">
            <Head title="Products" />

            <div className="mb-8 flex flex-wrap items-end justify-between gap-4">
                <div>
                    <p className="text-xs font-medium tracking-[0.16em] text-stone-400 uppercase">Master Data</p>
                    <h1 className="mt-2 font-serif text-4xl font-normal tracking-tight text-stone-900">Products</h1>
                </div>
                <button
                    type="button"
                    onClick={() => setShowForm((v) => !v)}
                    className="cursor-pointer rounded-full bg-stone-900 px-5 py-2.5 text-xs font-medium text-white transition-all duration-200 hover:-translate-y-0.5 hover:bg-stone-800"
                >
                    {showForm ? 'Close form' : '+ New product'}
                </button>
            </div>

            {showForm && (
                <Form
                    action="/products"
                    method="post"
                    onSuccess={() => setShowForm(false)}
                    className="mb-10 border-y border-stone-200 py-6"
                >
                    {({ errors, processing }) => (
                        <div className="grid grid-cols-1 gap-5 sm:grid-cols-2 lg:grid-cols-5">
                            <div>
                                <label
                                    htmlFor="sku"
                                    className="block text-xs font-medium tracking-wide text-stone-500 uppercase"
                                >
                                    SKU
                                </label>
                                <input
                                    id="sku"
                                    name="sku"
                                    type="text"
                                    required
                                    placeholder="PRD-001"
                                    className="mt-1.5 w-full border-0 border-b border-stone-300 bg-transparent px-0 py-2 text-sm text-stone-900 focus:border-stone-900 focus:outline-none focus:ring-0"
                                />
                                {errors.sku && <p className="mt-1 text-xs text-red-600">{errors.sku}</p>}
                            </div>

                            <div className="lg:col-span-2">
                                <label
                                    htmlFor="name"
                                    className="block text-xs font-medium tracking-wide text-stone-500 uppercase"
                                >
                                    Product name
                                </label>
                                <input
                                    id="name"
                                    name="name"
                                    type="text"
                                    required
                                    placeholder="Sample product"
                                    className="mt-1.5 w-full border-0 border-b border-stone-300 bg-transparent px-0 py-2 text-sm text-stone-900 focus:border-stone-900 focus:outline-none focus:ring-0"
                                />
                                {errors.name && <p className="mt-1 text-xs text-red-600">{errors.name}</p>}
                            </div>

                            <div>
                                <label
                                    htmlFor="uom_id"
                                    className="block text-xs font-medium tracking-wide text-stone-500 uppercase"
                                >
                                    UoM
                                </label>
                                <select
                                    id="uom_id"
                                    name="uom_id"
                                    required
                                    defaultValue={uoms[0]?.id ?? ''}
                                    className="mt-1.5 w-full border-0 border-b border-stone-300 bg-transparent px-0 py-2 text-sm text-stone-900 focus:border-stone-900 focus:outline-none focus:ring-0"
                                >
                                    {uoms.map((u) => (
                                        <option key={u.id} value={u.id}>
                                            {u.code} — {u.name}
                                        </option>
                                    ))}
                                </select>
                            </div>

                            <div>
                                <label
                                    htmlFor="selling_price"
                                    className="block text-xs font-medium tracking-wide text-stone-500 uppercase"
                                >
                                    Selling price
                                </label>
                                <input
                                    id="selling_price"
                                    name="selling_price"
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
                                    {processing ? 'Saving...' : 'Save product'}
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
                            <th className="py-3.5 pr-4">SKU</th>
                            <th className="py-3.5 pr-4">Name</th>
                            <th className="py-3.5 pr-4">UoM</th>
                            <th className="py-3.5 pr-4 text-right">Cost</th>
                            <th className="py-3.5 pr-4 text-right">Price</th>
                            <th className="py-3.5 text-right">Action</th>
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-stone-200/80">
                        {products.length === 0 ? (
                            <tr>
                                <td colSpan={6} className="py-12 text-center text-sm text-stone-400">
                                    No products yet. Click &ldquo;+ New product&rdquo; to add your first SKU.
                                </td>
                            </tr>
                        ) : (
                            products.map((p) => (
                                <tr key={p.id} className="transition-colors hover:bg-stone-100/60">
                                    <td className="py-3.5 pr-4 font-mono text-xs text-stone-600">{p.sku}</td>
                                    <td className="py-3.5 pr-4 font-medium text-stone-900">{p.name}</td>
                                    <td className="py-3.5 pr-4 text-xs text-stone-500">
                                        {uomMap.get(p.uom_id) ?? '—'}
                                    </td>
                                    <td className="py-3.5 pr-4 text-right text-stone-600 tabular-nums">
                                        {formatIDR(p.standard_cost)}
                                    </td>
                                    <td className="py-3.5 pr-4 text-right font-medium text-stone-900 tabular-nums">
                                        {formatIDR(p.selling_price)}
                                    </td>
                                    <td className="py-3.5 text-right">
                                        <button
                                            type="button"
                                            onClick={() => handleDelete(p.id, p.name)}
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
