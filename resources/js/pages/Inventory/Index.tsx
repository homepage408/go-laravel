import { Form, Head } from '@inertiajs/react';
import { useState } from 'react';
import AppLayout from '../../layouts/AppLayout';

interface Product {
    id: number;
    sku: string;
    name: string;
}

interface Warehouse {
    id: number;
    code: string;
    name: string;
}

interface Balance {
    id: number;
    product_id: number;
    warehouse_id: number;
    qty_on_hand: string;
    avg_cost: string;
    total_value: string;
}

interface LedgerEntry {
    id: number;
    product_id: number;
    warehouse_id: number;
    reference_type: string;
    qty_in: string;
    qty_out: string;
    unit_cost: string;
    notes: string | null;
    created_at: string;
}

interface Props {
    balances: Balance[];
    entries: LedgerEntry[];
    products: Product[];
    warehouses: Warehouse[];
    movementKey: string;
}

const formatQty = (value: string) => new Intl.NumberFormat('id-ID', { maximumFractionDigits: 4 }).format(Number(value));

const formatIDR = (value: string) =>
    new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 2 }).format(
        Number(value),
    );

export default function InventoryIndex({ balances, entries, products, warehouses, movementKey }: Props) {
    const [showForm, setShowForm] = useState(false);
    const [direction, setDirection] = useState<'in' | 'out'>('in');

    const productMap = new Map(products.map((p) => [p.id, `${p.sku} — ${p.name}`]));
    const warehouseMap = new Map(warehouses.map((w) => [w.id, `${w.code} — ${w.name}`]));

    return (
        <AppLayout title="Inventory">
            <Head title="Inventory Ledger" />

            <div className="mb-8 flex flex-wrap items-end justify-between gap-4">
                <div>
                    <p className="text-xs font-medium tracking-[0.16em] text-stone-400 uppercase">Operations</p>
                    <h1 className="mt-2 font-serif text-4xl font-normal tracking-tight text-stone-900">
                        Inventory Ledger
                    </h1>
                </div>
                <button
                    type="button"
                    onClick={() => setShowForm((v) => !v)}
                    className="cursor-pointer rounded-full bg-stone-900 px-5 py-2.5 text-xs font-medium text-white transition-all duration-200 hover:-translate-y-0.5 hover:bg-stone-800"
                >
                    {showForm ? 'Close form' : '+ Record movement'}
                </button>
            </div>

            {showForm && (
                <Form
                    action="/inventory"
                    method="post"
                    onSuccess={() => setShowForm(false)}
                    className="mb-10 border-y border-stone-200 py-6"
                >
                    {({ errors, processing }) => (
                        <div className="grid grid-cols-1 gap-5 sm:grid-cols-2 lg:grid-cols-6">
                            <input type="hidden" name="idempotency_key" value={movementKey} />

                            <div>
                                <label
                                    htmlFor="product_id"
                                    className="block text-xs font-medium tracking-wide text-stone-500 uppercase"
                                >
                                    Product
                                </label>
                                <select
                                    id="product_id"
                                    name="product_id"
                                    required
                                    defaultValue={products[0]?.id ?? ''}
                                    className="mt-1.5 w-full border-0 border-b border-stone-300 bg-transparent px-0 py-2 text-sm text-stone-900 focus:border-stone-900 focus:outline-none focus:ring-0"
                                >
                                    {products.map((p) => (
                                        <option key={p.id} value={p.id}>
                                            {p.sku} — {p.name}
                                        </option>
                                    ))}
                                </select>
                                {errors.product_id && (
                                    <p className="mt-1.5 text-xs text-red-600">{errors.product_id}</p>
                                )}
                            </div>

                            <div>
                                <label
                                    htmlFor="warehouse_id"
                                    className="block text-xs font-medium tracking-wide text-stone-500 uppercase"
                                >
                                    Warehouse
                                </label>
                                <select
                                    id="warehouse_id"
                                    name="warehouse_id"
                                    required
                                    defaultValue={warehouses[0]?.id ?? ''}
                                    className="mt-1.5 w-full border-0 border-b border-stone-300 bg-transparent px-0 py-2 text-sm text-stone-900 focus:border-stone-900 focus:outline-none focus:ring-0"
                                >
                                    {warehouses.map((w) => (
                                        <option key={w.id} value={w.id}>
                                            {w.code} — {w.name}
                                        </option>
                                    ))}
                                </select>
                                {errors.warehouse_id && (
                                    <p className="mt-1.5 text-xs text-red-600">{errors.warehouse_id}</p>
                                )}
                            </div>

                            <div>
                                <label
                                    htmlFor="direction"
                                    className="block text-xs font-medium tracking-wide text-stone-500 uppercase"
                                >
                                    Type
                                </label>
                                <select
                                    id="direction"
                                    name="direction"
                                    value={direction}
                                    onChange={(e) => setDirection(e.target.value as 'in' | 'out')}
                                    className="mt-1.5 w-full border-0 border-b border-stone-300 bg-transparent px-0 py-2 text-sm text-stone-900 focus:border-stone-900 focus:outline-none focus:ring-0"
                                >
                                    <option value="in">Stock In (+)</option>
                                    <option value="out">Stock Out (-)</option>
                                </select>
                                {errors.direction && <p className="mt-1.5 text-xs text-red-600">{errors.direction}</p>}
                            </div>

                            <div>
                                <label
                                    htmlFor="qty"
                                    className="block text-xs font-medium tracking-wide text-stone-500 uppercase"
                                >
                                    Qty
                                </label>
                                <input
                                    id="qty"
                                    name="qty"
                                    type="number"
                                    step="0.0001"
                                    min="0.0001"
                                    required
                                    defaultValue="1"
                                    className="mt-1.5 w-full border-0 border-b border-stone-300 bg-transparent px-0 py-2 text-sm text-stone-900 tabular-nums focus:border-stone-900 focus:outline-none focus:ring-0"
                                />
                                {errors.qty && <p className="mt-1.5 text-xs text-red-600">{errors.qty}</p>}
                            </div>

                            {direction === 'in' && (
                                <div>
                                    <label
                                        htmlFor="unit_cost"
                                        className="block text-xs font-medium tracking-wide text-stone-500 uppercase"
                                    >
                                        Unit cost (IDR)
                                    </label>
                                    <input
                                        id="unit_cost"
                                        name="unit_cost"
                                        type="number"
                                        step="0.01"
                                        min="0"
                                        required
                                        className="mt-1.5 w-full border-0 border-b border-stone-300 bg-transparent px-0 py-2 text-sm text-stone-900 tabular-nums focus:border-stone-900 focus:outline-none focus:ring-0"
                                    />
                                    {errors.unit_cost && (
                                        <p className="mt-1.5 text-xs text-red-600">{errors.unit_cost}</p>
                                    )}
                                </div>
                            )}

                            <div>
                                <label
                                    htmlFor="notes"
                                    className="block text-xs font-medium tracking-wide text-stone-500 uppercase"
                                >
                                    Notes
                                </label>
                                <input
                                    id="notes"
                                    name="notes"
                                    type="text"
                                    placeholder="Opening stock / reason"
                                    className="mt-1.5 w-full border-0 border-b border-stone-300 bg-transparent px-0 py-2 text-sm text-stone-900 focus:border-stone-900 focus:outline-none focus:ring-0"
                                />
                            </div>

                            <div className="flex items-end gap-3 sm:col-span-2 lg:col-span-6">
                                <button
                                    type="submit"
                                    disabled={processing || products.length === 0 || warehouses.length === 0}
                                    className="cursor-pointer rounded-full bg-stone-900 px-6 py-2 text-xs font-medium text-white transition-colors hover:bg-stone-800 disabled:opacity-60"
                                >
                                    {processing ? 'Recording...' : 'Record movement'}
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

            {/* Current Stock Balances */}
            <section className="mb-12">
                <h2 className="mb-4 text-sm font-semibold tracking-tight text-stone-900">Current Stock Balances</h2>
                <div className="overflow-x-auto border-t border-stone-200/80">
                    <table className="w-full text-left text-sm">
                        <thead>
                            <tr className="border-b border-stone-200/80 text-xs font-medium tracking-wide text-stone-500 uppercase">
                                <th className="py-3 pr-4">Product</th>
                                <th className="py-3 pr-4">Warehouse</th>
                                <th className="py-3 pr-4 text-right">On Hand</th>
                                <th className="py-3 pr-4 text-right">Average Cost</th>
                                <th className="py-3 text-right">Stock Value</th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-stone-200/80">
                            {balances.length === 0 ? (
                                <tr>
                                    <td colSpan={5} className="py-10 text-center text-sm text-stone-400">
                                        No stock balances yet. Record your first movement above.
                                    </td>
                                </tr>
                            ) : (
                                balances.map((b) => (
                                    <tr key={b.id} className="hover:bg-stone-100/60">
                                        <td className="py-3 pr-4 font-medium text-stone-900">
                                            {productMap.get(b.product_id) ?? `#${b.product_id}`}
                                        </td>
                                        <td className="py-3 pr-4 text-xs text-stone-500">
                                            {warehouseMap.get(b.warehouse_id) ?? `#${b.warehouse_id}`}
                                        </td>
                                        <td className="py-3 pr-4 text-right font-medium text-stone-900 tabular-nums">
                                            {formatQty(b.qty_on_hand)}
                                        </td>
                                        <td className="py-3 pr-4 text-right text-stone-600 tabular-nums">
                                            {formatIDR(b.avg_cost)}
                                        </td>
                                        <td className="py-3 text-right text-stone-900 tabular-nums">
                                            {formatIDR(b.total_value)}
                                        </td>
                                    </tr>
                                ))
                            )}
                        </tbody>
                    </table>
                </div>
            </section>

            {/* Recent Ledger Entries */}
            <section>
                <h2 className="mb-4 text-sm font-semibold tracking-tight text-stone-900">Recent Ledger Entries</h2>
                <div className="overflow-x-auto border-t border-stone-200/80">
                    <table className="w-full text-left text-sm">
                        <thead>
                            <tr className="border-b border-stone-200/80 text-xs font-medium tracking-wide text-stone-500 uppercase">
                                <th className="py-3 pr-4">Product</th>
                                <th className="py-3 pr-4">Warehouse</th>
                                <th className="py-3 pr-4">Ref</th>
                                <th className="py-3 pr-4 text-right">In</th>
                                <th className="py-3 pr-4 text-right">Out</th>
                                <th className="py-3">Notes</th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-stone-200/80">
                            {entries.length === 0 ? (
                                <tr>
                                    <td colSpan={6} className="py-10 text-center text-sm text-stone-400">
                                        No ledger entries yet.
                                    </td>
                                </tr>
                            ) : (
                                entries.map((e) => (
                                    <tr key={e.id} className="hover:bg-stone-100/60">
                                        <td className="py-3 pr-4 font-medium text-stone-900">
                                            {productMap.get(e.product_id) ?? `#${e.product_id}`}
                                        </td>
                                        <td className="py-3 pr-4 text-xs text-stone-500">
                                            {warehouseMap.get(e.warehouse_id) ?? `#${e.warehouse_id}`}
                                        </td>
                                        <td className="py-3 pr-4 font-mono text-xs text-stone-500">
                                            {e.reference_type}
                                        </td>
                                        <td className="py-3 pr-4 text-right text-emerald-700 tabular-nums">
                                            {Number(e.qty_in) > 0 ? `+${formatQty(e.qty_in)}` : '—'}
                                        </td>
                                        <td className="py-3 pr-4 text-right text-red-700 tabular-nums">
                                            {Number(e.qty_out) > 0 ? `-${formatQty(e.qty_out)}` : '—'}
                                        </td>
                                        <td className="py-3 text-xs text-stone-500">{e.notes || '—'}</td>
                                    </tr>
                                ))
                            )}
                        </tbody>
                    </table>
                </div>
            </section>
        </AppLayout>
    );
}
