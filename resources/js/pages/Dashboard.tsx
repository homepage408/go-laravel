import { Link } from '@inertiajs/react';
import Movements from '../components/Movements';
import AppLayout from '../layouts/AppLayout';
import { formatIDR } from '../lib/format';
import type { Product, StockEntry, Warehouse } from '../types';

interface Props {
    company: string;
    stockValue: string;
    productCount: number;
    outOfStock: Product[];
    outOfStockCount: number;
    entries: StockEntry[];
    products: Product[];
    warehouses: Warehouse[];
}

export default function Dashboard({
    company,
    stockValue,
    productCount,
    outOfStock,
    outOfStockCount,
    entries,
    products,
    warehouses,
}: Props) {
    return (
        <AppLayout title="Dasbor">
            <div className="grid gap-x-10 gap-y-8 xl:grid-cols-[1fr_20rem]">
                <section aria-labelledby="nilai-stok" className="min-w-0">
                    <h2 id="nilai-stok" className="text-muted">
                        Nilai stok {company}
                    </h2>
                    <p className="heading mt-1 text-[clamp(2rem,6vw,3.75rem)] break-words tabular-nums">
                        {formatIDR(stockValue)}
                    </p>

                    <div className="mt-10 mb-4 flex items-baseline justify-between gap-4">
                        <h2 className="heading text-xl">Pergerakan terakhir</h2>
                        <TextLink href="/inventory">Buka stok</TextLink>
                    </div>
                    <Movements entries={entries} products={products} warehouses={warehouses} />
                </section>

                <OutOfStock products={outOfStock} total={outOfStockCount} hasProducts={productCount > 0} />
            </div>
        </AppLayout>
    );
}

function OutOfStock({ products, total, hasProducts }: { products: Product[]; total: number; hasProducts: boolean }) {
    if (!hasProducts) {
        return (
            <section className="self-start rounded border border-line bg-white p-5">
                <h2 className="heading text-xl">Mulai dari produk</h2>
                <p className="mt-2 mb-4 text-muted">
                    Daftarkan barang dan gudang, lalu catat stok awalnya. Ringkasan ini terisi dengan sendirinya.
                </p>
                <TextLink href="/products">Tambah produk</TextLink>
            </section>
        );
    }

    if (total === 0) {
        return (
            <section className="self-start rounded border border-line bg-white p-5">
                <h2 className="heading text-xl">Semua produk tersedia</h2>
                <p className="mt-2 text-muted">Produk yang stoknya habis akan muncul di sini.</p>
            </section>
        );
    }

    return (
        <section className="self-start rounded bg-ply-pink p-5">
            <h2 className="heading text-xl">{total} produk tanpa stok</h2>
            <ul className="mt-3 divide-y divide-ink/12">
                {products.map((product) => (
                    <li key={product.id} className="flex items-baseline justify-between gap-4 py-2.5">
                        <span className="min-w-0 font-medium">{product.name}</span>
                        <span className="code shrink-0 text-sm">{product.sku}</span>
                    </li>
                ))}
            </ul>
            {total > products.length && <p className="mt-3 text-sm">dan {total - products.length} produk lainnya.</p>}
        </section>
    );
}

function TextLink({ href, children }: { href: string; children: string }) {
    return (
        <Link
            href={href}
            viewTransition
            className="shrink-0 font-semibold text-carbon underline-offset-4 hover:underline"
        >
            {children}
        </Link>
    );
}
