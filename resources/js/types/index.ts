export interface User {
    id: number;
    name: string;
    email: string;
    email_verified_at: string | null;
    created_at: string;
    updated_at: string;
}

export interface SharedProps {
    name: string;
    status?: string | null;
    auth: {
        user: User | null;
    };
    [key: string]: unknown;
}

export interface UOM {
    id: number;
    code: string;
    name: string;
}

export interface Product {
    id: number;
    sku: string;
    name: string;
    uom_id: number;
    standard_cost: string;
    selling_price: string;
}

export interface Warehouse {
    id: number;
    code: string;
    name: string;
    address: string | null;
}

export interface Customer {
    id: number;
    code: string;
    name: string;
    email: string | null;
    phone: string | null;
    credit_limit: string;
}

export interface Vendor {
    id: number;
    code: string;
    name: string;
    email: string | null;
    phone: string | null;
    payment_terms_days: number;
}

export interface StockBalance {
    id: number;
    product_id: number;
    warehouse_id: number;
    qty_on_hand: string;
    avg_cost: string;
    total_value: string;
}

export interface StockEntry {
    id: number;
    product_id: number;
    warehouse_id: number;
    qty_in: string;
    qty_out: string;
    notes: string | null;
    created_at: string;
}
