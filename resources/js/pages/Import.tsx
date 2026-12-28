import ButtonLink from '../components/ButtonLink';
import FileForm from '../components/FileForm';
import AppLayout from '../layouts/AppLayout';

interface Props {
    kind: { slug: string; name: string; back: string };
    columns: { name: string; label: string; required: boolean; type: string }[];
}

export default function Import({ kind, columns }: Props) {
    return (
        <AppLayout title={`Impor ${kind.name.toLowerCase()}`} parent={{ label: kind.name, href: kind.back }}>
            <ol className="max-w-2xl space-y-8">
                <li>
                    <h2 className="heading text-xl">1. Isi templat</h2>
                    <p className="mt-1 mb-4 text-muted">
                        Satu baris untuk satu data. Judul kolom di baris pertama jangan diubah. Paling banyak 5.000
                        baris.
                    </p>
                    <ButtonLink variant="quiet" download href={`/imports/${kind.slug}/template`}>
                        Unduh templat Excel
                    </ButtonLink>
                    <details className="mt-4">
                        <summary className="cursor-pointer font-medium text-carbon">Lihat daftar kolom</summary>
                        <ul className="mt-2 columns-1 text-sm sm:columns-2">
                            {columns.map((column) => (
                                <li key={column.name} className="py-0.5">
                                    {column.label}
                                    {column.required && <span className="text-muted"> (wajib)</span>}
                                </li>
                            ))}
                        </ul>
                    </details>
                </li>
                <li>
                    <h2 className="heading text-xl">2. Unggah dan periksa</h2>
                    <p className="mt-1 mb-4 text-muted">
                        Belum ada yang tersimpan sampai Anda memeriksa pratinjaunya dan menekan Impor.
                    </p>
                    <FileForm action={`/imports/${kind.slug}`} label="Periksa file" accept=".xlsx,.csv" />
                </li>
            </ol>
        </AppLayout>
    );
}
