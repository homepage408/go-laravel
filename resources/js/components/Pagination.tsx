import { Link, usePage } from '@inertiajs/react';

export default function Pagination({ page, pages, matches }: { page: number; pages: number; matches: number }) {
    const { url } = usePage();
    if (matches === 0) return null;

    const to = (target: number) => {
        const [path, query] = url.split('?');
        const params = new URLSearchParams(query);
        params.set('page', String(target));

        return `${path}?${params.toString()}`;
    };
    const style = 'inline-flex min-h-10 items-center rounded px-3 font-semibold text-carbon hover:bg-line/50';

    return (
        <nav aria-label="Halaman" className="mt-4 flex flex-wrap items-center justify-between gap-3 text-sm">
            <p className="text-muted">
                {matches.toLocaleString('id-ID')} data{pages > 1 && `, halaman ${page} dari ${pages}`}
            </p>
            {pages > 1 && (
                <div className="flex gap-1">
                    {page > 1 && (
                        <Link href={to(page - 1)} preserveScroll className={style}>
                            Sebelumnya
                        </Link>
                    )}
                    {page < pages && (
                        <Link href={to(page + 1)} preserveScroll className={style}>
                            Berikutnya
                        </Link>
                    )}
                </div>
            )}
        </nav>
    );
}
