export interface User {
    id: number;
    name: string;
    email: string;
}

export interface MenuSection {
    label: string;
    items: { label: string; href: string }[];
}

export interface Workplace {
    company: number;
    companyName: string;
    companies: { id: number; name: string }[];
    branch: number | null;
    branches: { id: number; name: string }[];
    allBranches: boolean;
}

export interface SharedProps {
    name: string;
    status?: string | null;
    problem?: string | null;
    auth: { user: User | null };
    navigation?: MenuSection[];
    workplace?: Workplace;
    [key: string]: unknown;
}

export type ColumnType =
    | 'text'
    | 'code'
    | 'money'
    | 'qty'
    | 'percent'
    | 'date'
    | 'datetime'
    | 'status'
    | 'bool'
    | 'integer'
    | 'select'
    | 'textarea';

export interface Column {
    key: string;
    label: string;
    type: ColumnType;
    secondary?: boolean;
}

/** A row as the server built it. `id`, `href`, `level`, and `strong` steer how it looks. */
export type Row = Record<string, unknown>;

export interface TableData {
    columns: Column[];
    rows: Row[] | null;
    totals?: Row;
}

export interface Option {
    value: string | number;
    label: string;
    [key: string]: unknown;
}

export interface FormField {
    name: string;
    label: string;
    type: ColumnType;
    required?: boolean;
    hint?: string;
    options?: Option[] | null;
    default?: unknown;
}

export type Values = Record<string, unknown>;
