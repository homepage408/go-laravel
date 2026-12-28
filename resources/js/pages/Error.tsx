import { Head } from '@inertiajs/react';
import AuthLayout from '../layouts/AuthLayout';

const texts: Record<number, [string, string]> = {
    403: ['Tidak diizinkan', 'Peran Anda tidak mencakup halaman atau tindakan ini.'],
    404: ['Tidak ditemukan', 'Halaman ini tidak ada, atau datanya milik perusahaan atau cabang lain.'],
    419: ['Sesi berakhir', 'Muat ulang halaman, lalu coba lagi.'],
    429: ['Terlalu sering', 'Tunggu sebentar sebelum mencoba lagi.'],
    503: ['Sedang dirawat', 'Aplikasi akan kembali sebentar lagi.'],
};

export default function ErrorPage({ error }: { error: { status: number; message: string } }) {
    const [title, text] = texts[error.status] ?? [
        'Terjadi kesalahan',
        'Permintaan ini gagal diproses. Tidak ada data yang tersimpan sebagian.',
    ];

    return (
        <AuthLayout title={title}>
            <Head title={title} />
            <p className="mt-4 text-muted">{text}</p>
            <p className="mt-4 text-sm text-muted">Kode {error.status}</p>
            <a
                href="/dashboard"
                className="mt-6 inline-flex min-h-11 items-center font-semibold text-carbon underline-offset-4 hover:underline"
            >
                Kembali ke dasbor
            </a>
        </AuthLayout>
    );
}
