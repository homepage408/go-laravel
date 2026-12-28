import { Head, Link } from '@inertiajs/react';
import AuthLayout from '../layouts/AuthLayout';

export default function NoAccess() {
    return (
        <AuthLayout title="Belum punya akses">
            <Head title="Belum punya akses" />
            <p className="mt-4 text-muted">
                Akun Anda sudah ada, tetapi belum punya peran di perusahaan mana pun. Minta administrator memberikannya,
                lalu muat ulang halaman ini.
            </p>
            <Link
                href="/logout"
                method="post"
                as="button"
                className="mt-6 min-h-11 cursor-pointer font-semibold text-carbon underline-offset-4 hover:underline"
            >
                Keluar
            </Link>
        </AuthLayout>
    );
}
