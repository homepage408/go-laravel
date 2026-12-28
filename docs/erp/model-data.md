# Model Data

> Rancangan awal. Skema yang dibangun memakai satu tabel dokumen, lihat [K-08](keputusan.md) dan migrasi `2026_12_29_000001`.

Target skema untuk rilis 1. Migrasi yang sudah ada tidak diubah. Semua perubahan memakai migrasi baru.

## 1. Aturan skema

1. Semua tabel milik perusahaan memiliki `company_id`. Untuk tabel penting, pakai foreign key gabungan `(company_id, id)` supaya database menolak data lintas perusahaan.
2. Uang `decimal(18,2)`, jumlah `decimal(18,4)`, dan biaya per unit `decimal(18,6)`. Di Go selalu `numeric.Decimal`.
3. Tanggal bisnis memakai `date`. Waktu kejadian memakai `timestamptz` dalam UTC.
4. Foreign key transaksi memakai `RESTRICT`, bukan `CASCADE`.
5. Tabel buku besar, kartu stok, dan audit hanya menerima `INSERT`. Cabut hak `UPDATE` dan `DELETE` dari pengguna database aplikasi.
6. Baris dokumen menyimpan salinan harga, tarif pajak, dan konversi satuan saat transaksi.

## 2. Tabel yang harus diubah

| Tabel | Perubahan |
| :--- | :--- |
| `user_roles` | Kunci utama harus mendukung peran yang sama di beberapa cabang |
| `audit_logs` | Larang ubah dan hapus. Simpan nama pelaku supaya tetap terbaca |
| `products` | Tambah barcode, jenis, metode nilai, dan kategori akun |
| `customers`, `vendors` | Tambah NPWP/NIK, NITKU, nama wajib pajak. Termin untuk pelanggan |
| `stock_ledger_entries` | Tambah tanggal posting, nilai total, saldo sesudah transaksi, dan referensi baris dokumen |
| `stock_balances` | Tambah nilai total dan jumlah dipesan. `CHECK` jumlah fisik tidak boleh minus |
| `stock_adjustments`, `stock_transfers` | Tambah tabel baris barang, penyetuju, dan waktu posting |
| `purchase_orders`, `sales_orders` | Tambah subtotal, diskon, pajak, termin, penyetuju, dan revisi |
| `purchase_order_items`, `sales_order_items` | Tambah satuan, konversi, diskon, pajak, dan jumlah ditagih |
| `goods_receipts`, `delivery_orders` | Tambah tabel baris barang. Saat ini belum ada |
| `vendor_bills`, `customer_invoices` | Tambah tabel baris, pajak, dan nomor eksternal. Izinkan satu faktur untuk banyak DO |
| `payments` | Pindahkan referensi dokumen ke tabel alokasi. Tambah rekening bank |
| `chart_of_accounts` | Tambah saldo normal, penanda akun kontrol, dan klasifikasi arus kas |
| `journal_entries` | Tambah periode dan referensi jurnal balik. Status awal menjadi draf |
| `journal_lines` | Tambah cabang, pihak terkait, dan nomor baris. `CHECK` hanya satu sisi yang terisi |

## 3. Tabel baru

| Kelompok | Tabel |
| :--- | :--- |
| Fondasi | `document_sequences`, `approval_rules`, `approval_requests`, `approval_steps`, `attachments`, `idempotency_keys` |
| Master data | `uom_conversions`, `payment_terms`, `partner_bank_accounts`, `warehouse_locations`, `price_lists`, `price_list_items` |
| Pajak | `tax_codes`, `tax_rates`, `tax_invoices`, `withholding_slips` |
| Stok | `stock_reservations`, `stock_adjustment_items`, `stock_transfer_items`, `stock_counts`, `stock_count_items` |
| Pembelian | `purchase_requests`, `purchase_request_items`, `goods_receipt_items`, `vendor_bill_items`, `purchase_returns`, `purchase_return_items` |
| Penjualan | `quotations`, `quotation_items`, `delivery_order_items`, `customer_invoice_items`, `sales_returns`, `sales_return_items`, `credit_notes`, `debit_notes` |
| Keuangan | `fiscal_periods`, `account_mappings`, `bank_accounts`, `payment_allocations`, `bank_statements`, `bank_statement_lines`, `reconciliation_runs` |

## 4. Hubungan utama

```mermaid
erDiagram
    PURCHASE_REQUEST ||--o{ PURCHASE_ORDER : "menjadi"
    VENDOR ||--o{ PURCHASE_ORDER : "menerima"
    PURCHASE_ORDER ||--o{ GOODS_RECEIPT : "diterima lewat"
    GOODS_RECEIPT ||--o{ VENDOR_BILL_ITEM : "ditagih oleh"
    VENDOR_BILL ||--|{ VENDOR_BILL_ITEM : "berisi"
    CUSTOMER ||--o{ SALES_ORDER : "memesan"
    SALES_ORDER ||--o{ DELIVERY_ORDER : "dikirim lewat"
    DELIVERY_ORDER ||--o{ CUSTOMER_INVOICE_ITEM : "difakturkan oleh"
    CUSTOMER_INVOICE ||--|{ CUSTOMER_INVOICE_ITEM : "berisi"
    PAYMENT ||--|{ PAYMENT_ALLOCATION : "dibagi ke"
    VENDOR_BILL ||--o{ PAYMENT_ALLOCATION : "dilunasi"
    CUSTOMER_INVOICE ||--o{ PAYMENT_ALLOCATION : "dilunasi"
    GOODS_RECEIPT ||--o{ STOCK_LEDGER_ENTRY : "menulis"
    DELIVERY_ORDER ||--o{ STOCK_LEDGER_ENTRY : "menulis"
    JOURNAL_ENTRY ||--|{ JOURNAL_LINE : "berisi"
    ACCOUNT ||--o{ JOURNAL_LINE : "dipakai"
```

## 5. Akun yang harus ditambahkan

Seed saat ini berisi 8 akun. Jurnal otomatis juga membutuhkan:

- Barang Diterima Belum Ditagih (GRNI)
- Persediaan Dalam Perjalanan
- PPN Masukan dan PPN Keluaran
- Utang PPh dan PPh Dibayar di Muka
- Uang Muka Pembelian dan Uang Muka Pelanggan
- Piutang Belum Ditagih
- Selisih Harga Pembelian dan Selisih Persediaan
- Retur Penjualan dan Diskon Penjualan
- Selisih Pembulatan dan Beban Administrasi Bank
- Laba Ditahan, Laba Tahun Berjalan, dan Saldo Awal

Pisahkan juga akun Kas dari Bank, dengan satu akun buku besar per rekening.
