import { Form, router } from '@inertiajs/react';
import Button from '../../components/Button';
import { TextField } from '../../components/Field';
import AppLayout from '../../layouts/AppLayout';

interface Props {
    enabled: boolean;
    setup: { qrCode: string; key: string } | null;
    recoveryCodes: string[] | null;
}

export default function TwoFactor({ enabled, setup, recoveryCodes }: Props) {
    return (
        <AppLayout title="Verifikasi dua langkah">
            <div className="max-w-xl space-y-7">
                <p className="text-muted">
                    Setelah kata sandi, Anda juga diminta kode dari aplikasi autentikator di ponsel. Akun tetap aman
                    walau kata sandinya bocor.
                </p>

                {recoveryCodes && recoveryCodes.length > 0 && (
                    <section className="rounded bg-ply-yellow p-5">
                        <h2 className="heading text-xl">Kode pemulihan</h2>
                        <p className="mt-1">
                            Simpan sekarang di tempat aman. Kode ini hanya tampil sekali, dan masing-masing dapat
                            dipakai sekali saat ponsel Anda hilang.
                        </p>
                        <ul className="mt-3 grid gap-1 sm:grid-cols-2">
                            {recoveryCodes.map((code) => (
                                <li key={code} className="code">
                                    {code}
                                </li>
                            ))}
                        </ul>
                    </section>
                )}

                {!enabled && !setup && (
                    <Button onClick={() => router.post('/settings/two-factor')}>Mulai menyiapkan</Button>
                )}

                {!enabled && setup && (
                    <>
                        <div>
                            <p className="mb-3 font-medium">Pindai dengan aplikasi autentikator</p>
                            <img
                                src={`data:image/svg+xml;utf8,${encodeURIComponent(setup.qrCode)}`}
                                alt="Kode QR untuk aplikasi autentikator"
                                className="size-48 bg-white p-2"
                            />
                            <p className="mt-3 text-sm text-muted">
                                Tidak bisa memindai? Masukkan kunci ini:{' '}
                                <span className="code text-ink break-all whitespace-normal">{setup.key}</span>
                            </p>
                        </div>
                        <Form action="/settings/two-factor/confirm" method="post" className="max-w-xs space-y-4">
                            {({ errors, processing }) => (
                                <>
                                    <TextField
                                        label="Kode dari aplikasi"
                                        name="code"
                                        inputMode="numeric"
                                        autoComplete="one-time-code"
                                        required
                                        error={errors.code}
                                    />
                                    <Button type="submit" disabled={processing}>
                                        Aktifkan
                                    </Button>
                                </>
                            )}
                        </Form>
                    </>
                )}

                {enabled && (
                    <Form action="/settings/two-factor" method="delete" className="max-w-xs space-y-4">
                        {({ errors, processing }) => (
                            <>
                                <p className="font-medium text-carbon">Verifikasi dua langkah aktif.</p>
                                <TextField
                                    label="Kata sandi"
                                    name="password"
                                    type="password"
                                    autoComplete="current-password"
                                    required
                                    error={errors.password}
                                />
                                <Button type="submit" variant="danger" disabled={processing}>
                                    Matikan
                                </Button>
                            </>
                        )}
                    </Form>
                )}
            </div>
        </AppLayout>
    );
}
