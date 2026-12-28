import { Form, Head, usePage } from '@inertiajs/react';
import { useState } from 'react';
import Button from '../../components/Button';
import { TextField } from '../../components/Field';
import AuthLayout from '../../layouts/AuthLayout';
import type { SharedProps } from '../../types';

export default function Login() {
    const { status } = usePage<SharedProps>().props;
    const [showPassword, setShowPassword] = useState(false);

    return (
        <AuthLayout title="Masuk">
            <Head title="Masuk" />

            {status && (
                <p role="status" className="mt-4 text-sm font-medium text-carbon">
                    {status}
                </p>
            )}

            <Form action="/login" method="post" className="mt-8 space-y-5">
                {({ errors, processing }) => (
                    <>
                        <TextField
                            label="Email"
                            name="email"
                            type="email"
                            autoComplete="email"
                            required
                            error={errors.email}
                        />
                        <TextField
                            label="Kata sandi"
                            name="password"
                            type={showPassword ? 'text' : 'password'}
                            autoComplete="current-password"
                            required
                            error={errors.password}
                        />

                        <div className="flex flex-wrap gap-x-6 gap-y-2 text-sm">
                            <label className="inline-flex min-h-6 cursor-pointer items-center gap-2">
                                <input
                                    type="checkbox"
                                    checked={showPassword}
                                    onChange={(event) => setShowPassword(event.target.checked)}
                                    className="size-4 accent-carbon"
                                />
                                Tampilkan kata sandi
                            </label>
                            <label className="inline-flex min-h-6 cursor-pointer items-center gap-2">
                                <input name="remember" type="checkbox" value="true" className="size-4 accent-carbon" />
                                Ingat saya
                            </label>
                        </div>

                        <Button type="submit" disabled={processing} className="w-full">
                            {processing ? 'Memeriksa…' : 'Masuk'}
                        </Button>
                    </>
                )}
            </Form>

            <p className="mt-6 text-sm text-muted">Belum punya akun? Minta administrator membuatkannya.</p>
        </AuthLayout>
    );
}
