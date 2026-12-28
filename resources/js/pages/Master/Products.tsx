import DataTable, { type Column } from '../../components/DataTable';
import DeleteButton from '../../components/DeleteButton';
import Empty from '../../components/Empty';
import { NumberField, SelectField, TextField } from '../../components/Field';
import { ProductName } from '../../components/Movements';
import SheetForm from '../../components/SheetForm';
import AppLayout from '../../layouts/AppLayout';
import { formatIDR } from '../../lib/format';
import type { Product, UOM } from '../../types';

export default function Products({ products, uoms }: { products: Product[]; uoms: UOM[] }) {
    const uomById = new Map(uoms.map((uom) => [uom.id, uom]));

    const columns: Column<Product>[] = [
        { header: 'Produk', cell: (row) => <ProductName product={row} /> },
        { header: 'Satuan', cell: (row) => uomById.get(row.uom_id)?.code, secondary: true },
        { header: 'Harga pokok standar', cell: (row) => formatIDR(row.standard_cost), numeric: true, secondary: true },
        { header: 'Harga jual', cell: (row) => formatIDR(row.selling_price), numeric: true },
        {
            header: 'Tindakan',
            hideHeader: true,
            numeric: true,
            cell: (row) => <DeleteButton kind="produk" name={row.name} href={`/products/${row.id}`} />,
        },
    ];

    return (
        <AppLayout
            title="Produk"
            action={
                <SheetForm trigger="Tambah produk" title="Produk baru" action="/products" submitLabel="Simpan produk">
                    {(errors) => (
                        <>
                            <TextField label="SKU" name="sku" required maxLength={100} error={errors.sku} />
                            <TextField label="Nama" name="name" required maxLength={255} error={errors.name} />
                            <SelectField
                                label="Satuan"
                                placeholder="Pilih satuan"
                                name="uom_id"
                                required
                                error={errors.uom_id}
                            >
                                {uoms.map((uom) => (
                                    <option key={uom.id} value={uom.id}>
                                        {uom.code}, {uom.name}
                                    </option>
                                ))}
                            </SelectField>
                            <NumberField
                                label="Harga pokok standar"
                                name="standard_cost"
                                prefix="Rp"
                                defaultValue="0"
                                error={errors.standard_cost}
                            />
                            <NumberField
                                label="Harga jual"
                                name="selling_price"
                                prefix="Rp"
                                defaultValue="0"
                                error={errors.selling_price}
                            />
                        </>
                    )}
                </SheetForm>
            }
        >
            <DataTable
                label="Daftar produk"
                rows={products}
                columns={columns}
                empty={
                    <Empty title="Belum ada produk">
                        Tambahkan barang yang Anda beli dan jual, lengkap dengan satuan dan harganya.
                    </Empty>
                }
            />
        </AppLayout>
    );
}
