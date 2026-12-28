import { useForm } from '@inertiajs/react';
import Button from '../../components/Button';
import { TextField } from '../../components/Field';
import AppLayout from '../../layouts/AppLayout';

export default function Password() {
    const { data, setData, put, processing, errors, reset } = useForm({
        current_password: '',
        password: '',
        password_confirmation: '',
    });
    const field = (name: keyof typeof data) => ({
        value: data[name],
        error: errors[name],
        onChange: (event: { target: { value: string } }) => setData(name, event.target.value),
    });

    return (
        <AppLayout title="Kata sandi">
            <form
                onSubmit={(event) => {
                    event.preventDefault();
                    put('/settings/password', { preserveScroll: true, onSuccess: () => reset() });
                }}
                className="max-w-md space-y-5"
            >
                <TextField
                    label="Kata sandi sekarang"
                    type="password"
                    autoComplete="current-password"
                    required
                    {...field('current_password')}
                />
                <TextField
                    label="Kata sandi baru"
                    type="password"
                    autoComplete="new-password"
                    required
                    hint="Sedikitnya 12 karakter."
                    {...field('password')}
                />
                <TextField
                    label="Ulangi kata sandi baru"
                    type="password"
                    autoComplete="new-password"
                    required
                    {...field('password_confirmation')}
                />
                <Button type="submit" disabled={processing}>
                    {processing ? 'Menyimpan…' : 'Ganti kata sandi'}
                </Button>
            </form>
        </AppLayout>
    );
}
