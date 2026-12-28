import { formatDateTime, formatQty } from '../lib/format';
import type { Product, StockEntry, Warehouse } from '../types';
import DataTable, { type Column } from './DataTable';
import Empty from './Empty';

interface Props {
    entries: StockEntry[];
    products: Pick<Product, 'id' | 'sku' | 'name'>[];
    warehouses: Pick<Warehouse, 'id' | 'code'>[];
}

export default function Movements({ entries, products, warehouses }: Props) {
    const productById = new Map(products.map((product) => [product.id, product]));
    const warehouseById = new Map(warehouses.map((warehouse) => [warehouse.id, warehouse]));

    const columns: Column<StockEntry>[] = [
        {
            header: 'Waktu',
            cell: (entry) => <span className="whitespace-nowrap text-muted">{formatDateTime(entry.created_at)}</span>,
            secondary: true,
        },
        { header: 'Produk', cell: (entry) => <ProductName product={productById.get(entry.product_id)} /> },
        {
            header: 'Gudang',
            cell: (entry) => <span className="code">{warehouseById.get(entry.warehouse_id)?.code}</span>,
        },
        {
            header: 'Jumlah',
            cell: (entry) =>
                Number(entry.qty_in) > 0 ? (
                    <span className="font-semibold text-carbon">+{formatQty(entry.qty_in)}</span>
                ) : (
                    <span className="font-semibold">−{formatQty(entry.qty_out)}</span>
                ),
            numeric: true,
        },
        {
            header: 'Catatan',
            cell: (entry) => <span className="text-muted">{entry.notes}</span>,
            secondary: true,
        },
    ];

    return (
        <DataTable
            label="Pergerakan stok terakhir"
            rows={entries}
            columns={columns}
            empty={
                <Empty title="Belum ada pergerakan stok">
                    Setiap barang masuk dan keluar tercatat di sini, dari yang terbaru.
                </Empty>
            }
        />
    );
}

export function ProductName({ product }: { product?: Pick<Product, 'sku' | 'name'> }) {
    return (
        <>
            <span className="block font-medium">{product?.name}</span>
            <span className="code text-sm text-muted">{product?.sku}</span>
        </>
    );
}
