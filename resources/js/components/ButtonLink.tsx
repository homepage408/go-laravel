import { Link } from '@inertiajs/react';
import type { ReactNode } from 'react';

const base =
    'inline-flex min-h-10 items-center justify-center rounded px-4 text-sm font-semibold transition-colors duration-120 pointer-coarse:min-h-11';
const variants = {
    primary: 'bg-carbon text-white hover:bg-carbon-deep',
    quiet: 'border border-control bg-white text-ink hover:border-muted hover:bg-canvas',
};

interface Props {
    href: string;
    variant?: keyof typeof variants;
    /** A file download, which the browser handles instead of Inertia. */
    download?: boolean;
    children: ReactNode;
}

export default function ButtonLink({ href, variant = 'primary', download, children }: Props) {
    if (download) {
        return (
            <a href={href} className={`${base} ${variants[variant]}`}>
                {children}
            </a>
        );
    }

    return (
        <Link href={href} viewTransition className={`${base} ${variants[variant]}`}>
            {children}
        </Link>
    );
}
