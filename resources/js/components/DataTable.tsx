import { type ReactNode, useEffect, useRef } from 'react';

export interface Column<T> {
    header: string;
    cell: (row: T) => ReactNode;
    numeric?: boolean;
    /** Hidden on narrow screens. */
    secondary?: boolean;
    hideHeader?: boolean;
}

interface Props<T> {
    label: string;
    rows: T[];
    columns: Column<T>[];
    /** Changes whenever the row's content does, so a saved change can be pointed out. */
    version?: (row: T) => string;
    empty: ReactNode;
}

const cellClass = <T,>(column: Column<T>) =>
    `${column.numeric ? 'text-right tabular-nums' : ''} ${column.secondary ? 'max-md:hidden' : ''}`;

export default function DataTable<T extends { id: number }>({
    label,
    rows,
    columns,
    version = () => '',
    empty,
}: Props<T>) {
    const body = useRef<HTMLTableSectionElement>(null);
    const seen = useRef<Map<number, string>>(null);

    useEffect(() => {
        const current = new Map(rows.map((row) => [row.id, version(row)]));

        if (seen.current) {
            for (const [id, value] of current) {
                if (seen.current.get(id) === value) continue;

                body.current
                    ?.querySelector(`[data-row="${id}"]`)
                    ?.animate([{ backgroundColor: '#fbefa8' }, { backgroundColor: '#fbefa8', offset: 0.35 }, {}], {
                        duration: 1800,
                        easing: 'ease-out',
                    });
            }
        }

        seen.current = current;
    }, [rows, version]);

    if (rows.length === 0) {
        return <div className="rounded border border-line bg-white px-6 py-10">{empty}</div>;
    }

    return (
        <div className="relative overflow-x-auto rounded border border-line bg-white">
            <table className="w-full text-left" aria-label={label}>
                <thead>
                    <tr className="border-b border-line text-sm text-muted">
                        {columns.map((column) => (
                            <th
                                key={column.header}
                                scope="col"
                                className={`px-3 py-2.5 sm:px-4 font-medium whitespace-nowrap ${cellClass(column)}`}
                            >
                                {column.hideHeader ? <span className="sr-only">{column.header}</span> : column.header}
                            </th>
                        ))}
                    </tr>
                </thead>
                <tbody ref={body}>
                    {rows.map((row) => (
                        <tr
                            key={row.id}
                            data-row={row.id}
                            className="border-b border-line/70 transition-colors duration-120 last:border-0 hover:bg-canvas"
                        >
                            {columns.map((column) => (
                                <td key={column.header} className={`px-3 py-3 sm:px-4 ${cellClass(column)}`}>
                                    {column.cell(row)}
                                </td>
                            ))}
                        </tr>
                    ))}
                </tbody>
            </table>
        </div>
    );
}
