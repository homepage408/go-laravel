import { Link } from '@inertiajs/react';
import { type ReactNode, useEffect, useRef } from 'react';
import { asText, format, isNumeric } from '../lib/format';
import type { Column, Row, TableData } from '../types';
import Status from './Status';

interface Props {
    label: string;
    table: TableData;
    empty: ReactNode;
    /** Buttons at the end of each row. */
    actions?: (row: Row) => ReactNode;
}

const align = (column: Column) =>
    `${isNumeric(column.type) ? 'text-right tabular-nums' : ''} ${column.secondary ? 'max-md:hidden' : ''}`;

/** Shows a table that the server described. Rows that changed since the last visit light up briefly. */
export default function ServerTable({ label, table, empty, actions }: Props) {
    const rows = table.rows ?? [];
    const body = useRef<HTMLTableSectionElement>(null);
    const seen = useRef<Map<string, string>>(null);

    useEffect(() => {
        const current = new Map((table.rows ?? []).map((row) => [asText(row.id), JSON.stringify(row)]));

        // A new page of rows isn't a change, so only compare when some rows stayed...
        if (seen.current && [...current.keys()].some((id) => seen.current?.has(id))) {
            for (const [id, value] of current) {
                if (seen.current.get(id) === value) continue;
                body.current
                    ?.querySelector(`[data-row="${CSS.escape(id)}"]`)
                    ?.animate([{ backgroundColor: '#fbefa8' }, { backgroundColor: '#fbefa8', offset: 0.35 }, {}], {
                        duration: 1800,
                        easing: 'ease-out',
                    });
            }
        }
        seen.current = current;
    }, [table.rows]);

    if (rows.length === 0) {
        return <div className="rounded border border-line bg-white px-6 py-10">{empty}</div>;
    }

    return (
        <div className="relative overflow-x-auto rounded border border-line bg-white">
            <table className="w-full text-left" aria-label={label}>
                <thead>
                    <tr className="border-b border-line text-sm text-muted">
                        {table.columns.map((column) => (
                            <th
                                key={column.key}
                                scope="col"
                                className={`px-3 py-2.5 font-medium whitespace-nowrap sm:px-4 ${align(column)}`}
                            >
                                {column.label}
                            </th>
                        ))}
                        {actions && (
                            <th scope="col">
                                <span className="sr-only">Tindakan</span>
                            </th>
                        )}
                    </tr>
                </thead>
                <tbody ref={body}>
                    {rows.map((row, index) => (
                        <tr
                            key={asText(row.id) || index}
                            data-row={asText(row.id)}
                            className={`border-b border-line/70 transition-colors duration-120 last:border-0 hover:bg-canvas ${row.strong ? 'font-semibold' : ''}`}
                        >
                            {table.columns.map((column, position) => (
                                <td key={column.key} className={`px-3 py-2.5 sm:px-4 ${align(column)}`}>
                                    <Cell column={column} row={row} first={position === 0} />
                                </td>
                            ))}
                            {actions && (
                                <td className="px-3 py-1.5 text-right whitespace-nowrap sm:px-4">{actions(row)}</td>
                            )}
                        </tr>
                    ))}
                </tbody>
                {table.totals && (
                    <tfoot>
                        <tr className="border-t-2 border-ink/70 font-semibold">
                            {table.columns.map((column) => (
                                <td key={column.key} className={`px-3 py-3 sm:px-4 ${align(column)}`}>
                                    {format(
                                        table.totals?.[column.key] !== undefined && !isNumeric(column.type)
                                            ? 'text'
                                            : column.type,
                                        table.totals?.[column.key],
                                    )}
                                </td>
                            ))}
                            {actions && <td />}
                        </tr>
                    </tfoot>
                )}
            </table>
        </div>
    );
}

function Cell({ column, row, first }: { column: Column; row: Row; first: boolean }) {
    const value = row[column.key];
    const text = format(column.type, value);
    const href = asText(row.href);

    if (column.type === 'status' && text) return <Status value={asText(value)} />;

    // The first code or text column that has a value carries the link.
    if (href && (first || column.type === 'code') && text) {
        return (
            <Link
                href={href}
                viewTransition
                style={{ paddingLeft: first ? `${Number(row.level ?? 0) * 1.25}rem` : undefined }}
                className={`font-medium text-carbon underline-offset-4 hover:underline ${column.type === 'code' ? 'code' : ''}`}
            >
                {text}
            </Link>
        );
    }

    return (
        <span
            className={`${column.type === 'code' ? 'code' : ''} ${column.type === 'date' ? 'whitespace-nowrap' : ''}`}
            style={{ paddingLeft: first ? `${Number(row.level ?? 0) * 1.25}rem` : undefined }}
        >
            {text}
        </span>
    );
}
