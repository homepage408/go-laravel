import DataTable, { type Column } from '../../components/DataTable';
import DeleteButton from '../../components/DeleteButton';
import Empty from '../../components/Empty';
import { TextField } from '../../components/Field';
import SheetForm from '../../components/SheetForm';
import AppLayout from '../../layouts/AppLayout';
import type { Warehouse } from '../../types';

export default function Warehouses({ warehouses }: { warehouses: Warehouse[] }) {
    const columns: Column<Warehouse>[] = [
        { header: 'Kode', cell: (row) => <span className="code">{row.code}</span> },
        { header: 'Nama', cell: (row) => <span className="font-medium">{row.name}</span> },
        { header: 'Alamat', cell: (row) => <span className="text-muted">{row.address}</span>, secondary: true },
        {
            header: 'Tindakan',
            hideHeader: true,
            numeric: true,
            cell: (row) => <DeleteButton kind="gudang" name={row.name} href={`/warehouses/${row.id}`} />,
        },
    ];

    return (
        <AppLayout
            title="Gudang"
            action={
                <SheetForm trigger="Tambah gudang" title="Gudang baru" action="/warehouses" submitLabel="Simpan gudang">
                    {(errors) => (
                        <>
                            <TextField label="Kode" name="code" required maxLength={50} error={errors.code} />
                            <TextField label="Nama" name="name" required maxLength={255} error={errors.name} />
                            <TextField
                                label="Alamat (opsional)"
                                name="address"
                                maxLength={255}
                                error={errors.address}
                            />
                        </>
                    )}
                </SheetForm>
            }
        >
            <DataTable
                label="Daftar gudang"
                rows={warehouses}
                columns={columns}
                empty={
                    <Empty title="Belum ada gudang">
                        Tambahkan lokasi tempat barang disimpan agar stok dapat dicatat.
                    </Empty>
                }
            />
        </AppLayout>
    );
}
