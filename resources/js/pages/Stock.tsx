import ButtonLink from '../components/ButtonLink';
import Empty from '../components/Empty';
import Filters from '../components/Filters';
import Pagination from '../components/Pagination';
import ServerTable from '../components/ServerTable';
import AppLayout from '../layouts/AppLayout';
import { formatIDR } from '../lib/format';
import type { Option, TableData } from '../types';

interface Props {
    table: TableData;
    filters: { q: string; warehouse: number; page: number };
    warehouses: Option[] | null;
    value: string | null;
    pages: number;
    matches: number;
}

export default function Stock({ table, filters, warehouses, value, pages, matches }: Props) {
    return (
        <AppLayout
            title="Stok gudang"
            action={
                <ButtonLink variant="quiet" href="/documents/stock_adjustment">
                    Penyesuaian stok
                </ButtonLink>
            }
        >
            {value !== null && (
                <p className="mb-6">
                    <span className="text-muted">Nilai persediaan</span>
                    <span className="heading block text-[clamp(1.75rem,5vw,2.75rem)] tabular-nums">
                        {formatIDR(value)}
                    </span>
                </p>
            )}
            <Filters
                href="/stock"
                values={{ q: filters.q, warehouse: filters.warehouse ? String(filters.warehouse) : '' }}
                searchLabel="Cari SKU, nama, atau barcode"
            >
                {(values, set) => (
                    <select
                        aria-label="Gudang"
                        value={values.warehouse}
                        onChange={(event) => set('warehouse', event.target.value)}
                        className="control w-auto max-w-full"
                    >
                        <option value="">Semua gudang</option>
                        {warehouses?.map((warehouse) => (
                            <option key={warehouse.value} value={warehouse.value}>
                                {warehouse.label}
                            </option>
                        ))}
                    </select>
                )}
            </Filters>
            <ServerTable
                label="Stok"
                table={table}
                empty={
                    <Empty title={filters.q || filters.warehouse ? 'Tidak ada yang cocok' : 'Belum ada stok'}>
                        Stok muncul setelah penerimaan barang atau stok awal diposting.
                    </Empty>
                }
            />
            <Pagination page={filters.page} pages={pages} matches={matches} />
        </AppLayout>
    );
}
