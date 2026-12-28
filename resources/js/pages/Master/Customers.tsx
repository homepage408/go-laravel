import DataTable, { type Column } from '../../components/DataTable';
import DeleteButton from '../../components/DeleteButton';
import Empty from '../../components/Empty';
import { NumberField, TextField } from '../../components/Field';
import SheetForm from '../../components/SheetForm';
import AppLayout from '../../layouts/AppLayout';
import { formatIDR } from '../../lib/format';
import type { Customer } from '../../types';

export default function Customers({ customers }: { customers: Customer[] }) {
    const columns: Column<Customer>[] = [
        { header: 'Kode', cell: (row) => <span className="code">{row.code}</span> },
        { header: 'Nama', cell: (row) => <span className="font-medium">{row.name}</span> },
        { header: 'Email', cell: (row) => row.email, secondary: true },
        { header: 'Telepon', cell: (row) => row.phone, secondary: true },
        { header: 'Limit kredit', cell: (row) => formatIDR(row.credit_limit), numeric: true },
        {
            header: 'Tindakan',
            hideHeader: true,
            numeric: true,
            cell: (row) => <DeleteButton kind="pelanggan" name={row.name} href={`/customers/${row.id}`} />,
        },
    ];

    return (
        <AppLayout
            title="Pelanggan"
            action={
                <SheetForm
                    trigger="Tambah pelanggan"
                    title="Pelanggan baru"
                    action="/customers"
                    submitLabel="Simpan pelanggan"
                >
                    {(errors) => (
                        <>
                            <TextField label="Kode" name="code" required maxLength={50} error={errors.code} />
                            <TextField label="Nama" name="name" required maxLength={255} error={errors.name} />
                            <TextField label="Email (opsional)" name="email" type="email" error={errors.email} />
                            <TextField label="Telepon (opsional)" name="phone" type="tel" error={errors.phone} />
                            <NumberField
                                label="Limit kredit"
                                name="credit_limit"
                                prefix="Rp"
                                defaultValue="0"
                                error={errors.credit_limit}
                            />
                        </>
                    )}
                </SheetForm>
            }
        >
            <DataTable
                label="Daftar pelanggan"
                rows={customers}
                columns={columns}
                empty={
                    <Empty title="Belum ada pelanggan">Tambahkan toko atau perusahaan yang membeli dari Anda.</Empty>
                }
            />
        </AppLayout>
    );
}
