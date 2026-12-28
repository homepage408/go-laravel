import { useForm } from '@inertiajs/react';
import Button from './Button';

/** Sends one file. The server decides whether it accepts the content. */
export default function FileForm({ action, label, accept }: { action: string; label: string; accept: string }) {
    const { data, setData, post, processing, errors } = useForm<{ file: File | null }>({ file: null });

    return (
        <form
            onSubmit={(event) => {
                event.preventDefault();
                const form = event.currentTarget;
                post(action, {
                    preserveScroll: true,
                    onSuccess: () => {
                        form.reset();
                        setData('file', null);
                    },
                });
            }}
        >
            <div className="flex flex-wrap items-center gap-3">
                <input
                    type="file"
                    aria-label={label}
                    accept={accept}
                    required
                    onChange={(event) => setData('file', event.target.files?.[0] ?? null)}
                    className="max-w-full text-sm file:mr-3 file:min-h-10 file:cursor-pointer file:rounded file:border file:border-control file:bg-white file:px-3 file:font-semibold"
                />
                <Button type="submit" disabled={processing || !data.file}>
                    {processing ? 'Membaca…' : label}
                </Button>
            </div>
            {errors.file && (
                <p role="alert" className="mt-2 text-sm text-danger">
                    {errors.file}
                </p>
            )}
        </form>
    );
}
