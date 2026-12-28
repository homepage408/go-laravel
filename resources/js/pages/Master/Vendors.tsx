import DataTable, { type Column } from '../../components/DataTable';
import DeleteButton from '../../components/DeleteButton';
import Empty from '../../components/Empty';
import { NumberField, TextField } from '../../components/Field';
import SheetForm from '../../components/SheetForm';
import AppLayout from '../../layouts/AppLayout';
import type { Vendor } from '../../types';

export default function Vendors({ vendors }: { vendors: Vendor[] }) {
    const columns: Column<Vendor>[] = [
        { header: 'Kode', cell: (row) => <span className="code">{row.code}</span> },
        { header: 'Nama', cell: (row) => <span className="font-medium">{row.name}</span> },
        { header: 'Email', cell: (row) => row.email, secondary: true },
        { header: 'Telepon', cell: (row) => row.phone, secondary: true },
        { header: 'Termin', cell: (row) => `${row.payment_terms_days} hari`, numeric: true },
        {
            header: 'Tindakan',
            hideHeader: true,
            numeric: true,
            cell: (row) => <DeleteButton kind="vendor" name={row.name} href={`/vendors/${row.id}`} />,
        },
    ];

    return (
        <AppLayout
            title="Vendor"
            action={
                <SheetForm trigger="Tambah vendor" title="Vendor baru" action="/vendors" submitLabel="Simpan vendor">
                    {(errors) => (
                        <>
                            <TextField label="Kode" name="code" required maxLength={50} error={errors.code} />
                            <TextField label="Nama" name="name" required maxLength={255} error={errors.name} />
                            <TextField label="Email (opsional)" name="email" type="email" error={errors.email} />
                            <TextField label="Telepon (opsional)" name="phone" type="tel" error={errors.phone} />
                            <NumberField
                                label="Termin pembayaran (hari)"
                                name="payment_terms_days"
                                defaultValue="30"
                                error={errors.payment_terms_days}
                            />
                        </>
                    )}
                </SheetForm>
            }
        >
            <DataTable
                label="Daftar vendor"
                rows={vendors}
                columns={columns}
                empty={<Empty title="Belum ada vendor">Tambahkan pemasok tempat Anda membeli barang.</Empty>}
            />
        </AppLayout>
    );
}
