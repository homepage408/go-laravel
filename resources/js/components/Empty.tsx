import type { ReactNode } from 'react';

export default function Empty({ title, children }: { title: string; children?: ReactNode }) {
    return (
        <div className="max-w-prose">
            <p className="font-semibold text-ink">{title}</p>
            {children && <p className="mt-1 text-muted">{children}</p>}
        </div>
    );
}
