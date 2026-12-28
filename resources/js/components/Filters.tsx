import { router } from '@inertiajs/react';
import { type FormEvent, type ReactNode, useState } from 'react';
import Button from './Button';

interface Props {
    href: string;
    values: Record<string, string>;
    searchLabel?: string;
    children?: (values: Record<string, string>, set: (name: string, value: string) => void) => ReactNode;
}

/** Search and filters. They live in the URL, so a filtered list can be bookmarked and shared. */
export default function Filters({ href, values: initial, searchLabel, children }: Props) {
    const [values, setValues] = useState(initial);

    const visit = (next: Record<string, string>) =>
        router.get(href, Object.fromEntries(Object.entries(next).filter(([, value]) => value !== '')), {
            preserveState: true,
            preserveScroll: true,
        });

    const submit = (event: FormEvent) => {
        event.preventDefault();
        visit(values);
    };

    const set = (name: string, value: string) => {
        const next = { ...values, [name]: value };
        setValues(next);
        visit(next);
    };

    return (
        <form onSubmit={submit} role="search" className="mb-4 flex flex-wrap items-end gap-3">
            {searchLabel && (
                <div className="flex min-w-60 flex-1 gap-2 sm:max-w-md">
                    <input
                        type="search"
                        aria-label={searchLabel}
                        placeholder={searchLabel}
                        value={values.q ?? ''}
                        onChange={(event) => setValues({ ...values, q: event.target.value })}
                        className="control"
                    />
                    <Button type="submit" variant="outline">
                        Cari
                    </Button>
                </div>
            )}
            {children?.(values, set)}
        </form>
    );
}
