import { Link } from '@inertiajs/react';
import { useState } from 'react';
import DataTable, { type Column } from '../../components/DataTable';
import Empty from '../../components/Empty';
import { ChoiceField, NumberField, SelectField, TextField } from '../../components/Field';
import Movements, { ProductName } from '../../components/Movements';
import SheetForm from '../../components/SheetForm';
import AppLayout from '../../layouts/AppLayout';
import { formatIDR, formatQty } from '../../lib/format';
import type { Product, StockBalance, StockEntry, Warehouse } from '../../types';

interface Props {
    balances: StockBalance[];
    entries: StockEntry[];
    products: Product[];
    warehouses: Warehouse[];
    movementKey: string;
}

const balanceVersion = (balance: StockBalance) => `${balance.qty_on_hand}|${balance.total_value}`;

export default function InventoryIndex({ balances, entries, products, warehouses, movementKey }: Props) {
    const productById = new Map(products.map((product) => [product.id, product]));
    const warehouseById = new Map(warehouses.map((warehouse) => [warehouse.id, warehouse]));
    const ready = products.length > 0 && warehouses.length > 0;

    const columns: Column<StockBalance>[] = [
        { header: 'Produk', cell: (balance) => <ProductName product={productById.get(balance.product_id)} /> },
        {
            header: 'Gudang',
            cell: (balance) => <span className="code">{warehouseById.get(balance.warehouse_id)?.code}</span>,
        },
        {
            header: 'Stok',
            cell: (balance) =>
                Number(balance.qty_on_hand) > 0 ? (
                    <span className="font-semibold">{formatQty(balance.qty_on_hand)}</span>
                ) : (
                    <span className="rounded bg-ply-pink px-2 py-0.5 text-sm font-semibold">Habis</span>
                ),
            numeric: true,
        },
        { header: 'Harga rata-rata', cell: (balance) => formatIDR(balance.avg_cost), numeric: true, secondary: true },
        { header: 'Nilai', cell: (balance) => formatIDR(balance.total_value), numeric: true, secondary: true },
    ];

    return (
        <AppLayout
            title="Stok"
            action={
                <SheetForm
                    trigger="Catat pergerakan"
                    title="Pergerakan stok"
                    action="/inventory"
                    submitLabel="Simpan pergerakan"
                    disabled={!ready}
                >
                    {(errors) => (
                        <MovementFields
                            errors={errors}
                            products={products}
                            warehouses={warehouses}
                            movementKey={movementKey}
                        />
                    )}
                </SheetForm>
            }
        >
            {!ready && (
                <p className="mb-4 rounded bg-ply-pink px-4 py-3">
                    Stok dicatat per produk dan gudang. Tambahkan{' '}
                    <Link href="/products" className="font-semibold underline underline-offset-2">
                        produk
                    </Link>{' '}
                    dan{' '}
                    <Link href="/warehouses" className="font-semibold underline underline-offset-2">
                        gudang
                    </Link>{' '}
                    lebih dulu.
                </p>
            )}

            <DataTable
                label="Saldo stok"
                rows={balances}
                columns={columns}
                version={balanceVersion}
                empty={
                    <Empty title="Belum ada saldo stok">
                        Catat barang masuk pertama, misalnya stok awal, beserta harga belinya.
                    </Empty>
                }
            />

            <h2 className="heading mt-10 mb-4 text-xl">Pergerakan terakhir</h2>
            <Movements entries={entries} products={products} warehouses={warehouses} />
        </AppLayout>
    );
}

interface MovementFieldsProps extends Pick<Props, 'products' | 'warehouses' | 'movementKey'> {
    errors: Record<string, string>;
}

function MovementFields({ errors, products, warehouses, movementKey }: MovementFieldsProps) {
    const [direction, setDirection] = useState<'in' | 'out'>('in');

    return (
        <>
            <input type="hidden" name="idempotency_key" value={movementKey} />
            <ChoiceField
                label="Jenis"
                name="direction"
                value={direction}
                onChange={setDirection}
                options={[
                    { value: 'in', label: 'Barang masuk' },
                    { value: 'out', label: 'Barang keluar' },
                ]}
            />
            <SelectField label="Produk" placeholder="Pilih produk" name="product_id" required error={errors.product_id}>
                {products.map((product) => (
                    <option key={product.id} value={product.id}>
                        {product.sku}, {product.name}
                    </option>
                ))}
            </SelectField>
            <SelectField
                label="Gudang"
                placeholder="Pilih gudang"
                name="warehouse_id"
                required
                error={errors.warehouse_id}
            >
                {warehouses.map((warehouse) => (
                    <option key={warehouse.id} value={warehouse.id}>
                        {warehouse.code}, {warehouse.name}
                    </option>
                ))}
            </SelectField>
            <NumberField label="Jumlah" name="qty" required error={errors.qty} />
            {direction === 'in' && (
                <NumberField
                    label="Harga beli per satuan"
                    name="unit_cost"
                    prefix="Rp"
                    required
                    error={errors.unit_cost}
                />
            )}
            <TextField label="Catatan (opsional)" name="notes" maxLength={255} error={errors.notes} />
        </>
    );
}
