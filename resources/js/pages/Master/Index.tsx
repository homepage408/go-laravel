import { useState } from 'react';
import Button from '../../components/Button';
import ButtonLink from '../../components/ButtonLink';
import DeleteButton from '../../components/DeleteButton';
import Empty from '../../components/Empty';
import Filters from '../../components/Filters';
import Pagination from '../../components/Pagination';
import ServerTable from '../../components/ServerTable';
import Sheet from '../../components/Sheet';
import AppLayout from '../../layouts/AppLayout';
import { asText, format } from '../../lib/format';
import type { FormField, Row, TableData, Values } from '../../types';

interface Props {
    resource: {
        slug: string;
        name: string;
        singular: string;
        hint?: string;
        hasActive: boolean;
        searchable: boolean;
        importable: boolean;
    };
    table: TableData;
    fields: FormField[];
    filters: { q: string; status: string; page: number };
    pages: number;
    matches: number;
    canManage: boolean;
}

/** Every kind of master data uses this page. The server says which columns and inputs it has. */
export default function MasterIndex({ resource, table, fields, filters, pages, matches, canManage }: Props) {
    const [editing, setEditing] = useState<Row | 'new'>();
    const href = `/master/${resource.slug}`;
    const thing = resource.singular.toLowerCase();
    const nameOf = (row: Row) => {
        const column = table.columns.find((one) => one.key === 'name') ?? table.columns[0];

        return format(column.type, row[column.key]) || resource.singular;
    };

    return (
        <AppLayout
            title={resource.name}
            action={
                canManage && (
                    <>
                        {resource.importable && (
                            <ButtonLink variant="quiet" href={`/imports/${resource.slug}`}>
                                Impor dari Excel
                            </ButtonLink>
                        )}
                        <Button onClick={() => setEditing('new')}>Tambah {thing}</Button>
                    </>
                )
            }
        >
            {resource.hint && <p className="mb-5 max-w-prose text-muted">{resource.hint}</p>}
            {(resource.searchable || resource.hasActive) && (
                <Filters
                    href={href}
                    values={{ q: filters.q, status: filters.status }}
                    searchLabel={resource.searchable ? `Cari ${resource.name.toLowerCase()}` : undefined}
                >
                    {(values, set) =>
                        resource.hasActive && (
                            <select
                                aria-label="Status"
                                value={values.status}
                                onChange={(event) => set('status', event.target.value)}
                                className="control w-auto"
                            >
                                <option value="">Semua</option>
                                <option value="active">Aktif</option>
                                <option value="inactive">Nonaktif</option>
                            </select>
                        )
                    }
                </Filters>
            )}
            <ServerTable
                label={resource.name}
                table={table}
                empty={
                    filters.q || filters.status ? (
                        <Empty title="Tidak ada yang cocok">Ubah kata pencarian atau filternya.</Empty>
                    ) : (
                        <Empty title={`Belum ada ${thing}`}>
                            {canManage ? 'Tambahkan yang pertama lewat tombol di atas.' : undefined}
                        </Empty>
                    )
                }
                actions={
                    canManage
                        ? (row) => (
                              <>
                                  <Button
                                      variant="quiet"
                                      aria-label={`Ubah ${thing} ${nameOf(row)}`}
                                      onClick={() => setEditing(row)}
                                      className="px-2"
                                  >
                                      Ubah
                                  </Button>
                                  <DeleteButton kind={thing} name={nameOf(row)} href={`${href}/${asText(row.id)}`} />
                              </>
                          )
                        : undefined
                }
            />
            <Pagination page={filters.page} pages={pages} matches={matches} />

            {editing && (
                <Sheet
                    title={editing === 'new' ? `Tambah ${thing}` : `Ubah ${nameOf(editing)}`}
                    action={editing === 'new' ? href : `${href}/${asText(editing.id)}`}
                    method={editing === 'new' ? 'post' : 'put'}
                    submitLabel="Simpan"
                    fields={fields}
                    values={editing === 'new' ? undefined : (editing.values as Values)}
                    onClose={() => setEditing(undefined)}
                />
            )}
        </AppLayout>
    );
}
