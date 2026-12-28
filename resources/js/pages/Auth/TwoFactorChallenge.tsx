import { Form, Head } from '@inertiajs/react';
import Button from '../../components/Button';
import { TextField } from '../../components/Field';
import AuthLayout from '../../layouts/AuthLayout';

export default function TwoFactorChallenge() {
    return (
        <AuthLayout title="Masukkan kode">
            <Head title="Masukkan kode" />
            <p className="mt-4 text-muted">Buka aplikasi autentikator, atau pakai salah satu kode pemulihan.</p>
            <Form action="/two-factor-challenge" method="post" className="mt-6 space-y-5">
                {({ errors, processing }) => (
                    <>
                        <TextField
                            label="Kode"
                            name="code"
                            autoComplete="one-time-code"
                            autoFocus
                            required
                            error={errors.code}
                        />
                        <Button type="submit" disabled={processing} className="w-full">
                            {processing ? 'Memeriksa…' : 'Lanjut'}
                        </Button>
                    </>
                )}
            </Form>
        </AuthLayout>
    );
}
