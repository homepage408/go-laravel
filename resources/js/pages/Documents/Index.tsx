import ButtonLink from '../../components/ButtonLink';
import Empty from '../../components/Empty';
import Filters from '../../components/Filters';
import Pagination from '../../components/Pagination';
import ServerTable from '../../components/ServerTable';
import AppLayout from '../../layouts/AppLayout';
import { statusLabel } from '../../lib/status';
import type { TableData } from '../../types';

interface Props {
    kind: { slug: string; name: string; href: string };
    table: TableData;
    filters: { q: string; status: string; from: string; to: string; page: number };
    pages: number;
    matches: number;
    canCreate: boolean;
    canImport: boolean;
}

const statuses = [
    'draft',
    'submitted',
    'held',
    'approved',
    'confirmed',
    'partial',
    'posted',
    'paid',
    'received',
    'delivered',
    'closed',
    'rejected',
    'cancelled',
    'reversed',
];

export default function DocumentsIndex({ kind, table, filters, pages, matches, canCreate, canImport }: Props) {
    const { q, status, from, to, page } = filters;
    const filtered = q !== '' || status !== '' || from !== '' || to !== '';

    return (
        <AppLayout
            title={kind.name}
            action={
                <>
                    {canImport && (
                        <ButtonLink variant="quiet" href="/imports/opening-stock">
                            Impor stok awal
                        </ButtonLink>
                    )}
                    {canCreate && <ButtonLink href={`${kind.href}/create`}>Buat {kind.name.toLowerCase()}</ButtonLink>}
                </>
            }
        >
            <Filters href={kind.href} values={{ q, status, from, to }} searchLabel="Cari nomor, pihak, atau catatan">
                {(values, set) => (
                    <>
                        <select
                            aria-label="Status"
                            value={values.status}
                            onChange={(event) => set('status', event.target.value)}
                            className="control w-auto"
                        >
                            <option value="">Semua status</option>
                            {statuses.map((one) => (
                                <option key={one} value={one}>
                                    {statusLabel(one)}
                                </option>
                            ))}
                        </select>
                        <input
                            type="date"
                            aria-label="Dari tanggal"
                            value={values.from}
                            onChange={(event) => set('from', event.target.value)}
                            className="control w-auto flex-1 sm:flex-none"
                        />
                        <input
                            type="date"
                            aria-label="Sampai tanggal"
                            value={values.to}
                            onChange={(event) => set('to', event.target.value)}
                            className="control w-auto flex-1 sm:flex-none"
                        />
                    </>
                )}
            </Filters>
            <ServerTable
                label={kind.name}
                table={table}
                empty={
                    filtered ? (
                        <Empty title="Tidak ada yang cocok">Ubah kata pencarian atau filternya.</Empty>
                    ) : (
                        <Empty title={`Belum ada ${kind.name.toLowerCase()}`}>
                            {canCreate ? 'Buat yang pertama lewat tombol di atas.' : 'Dokumen akan muncul di sini.'}
                        </Empty>
                    )
                }
            />
            <Pagination page={page} pages={pages} matches={matches} />
        </AppLayout>
    );
}
