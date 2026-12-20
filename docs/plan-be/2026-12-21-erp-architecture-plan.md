# Backend Architecture & Implementation Plan: Sistem ERP (Laravel for Go)

- **Tanggal:** 2026-12-21
- **Sumber:** [prd.md](../../prd.md) (Draft v1.0)
- **Stack Aktual Repo:** `go.laravel.com` (Laravel for Go) + PostgreSQL + Inertia v3 + Built-in Queues/Events/Auth

---

## 1. Rekonsiliasi Arsitektur (PRD vs Repo Aktual)

PRD awalnya merancang arsitektur *hybrid* dua runtime (Laravel PHP + Go microservices + gRPC/RabbitMQ). Karena repository ini menggunakan **Laravel for Go (`go.laravel.com`)**:

- **Rekomendasi Utama:** Jalankan sebagai **Modular Monolith dalam 1 binary Go** (`go.laravel.com`).
- **Keuntungan:**
  - Menghilangkan risiko sinkronisasi antar-bahasa (PRD §7) tanpa kehilangan kecepatan pengembangan ala Laravel.
  - Performa & konkurensi Go langsung tersedia untuk *Inventory Ledger Engine*, *Accounting Auto-Posting Engine*, dan *Bulk Export* via **built-in Queue Jobs** + transaksi **PostgreSQL ACID**.
  - Mengurangi beban operasional awal (tanpa gRPC/Kafka/RabbitMQ di Fase 1–2).
- **Kapan Memisah Layanan:** Hanya ekstrak worker Go terpisah jika trafik *webhook/POS sync* atau *bulk reporting* terbukti menjadi bottleneck di Fase 3+.

---

## 2. Status Implementasi Saat Ini (Verified)

| Komponen | Status | Lokasi |
| :--- | :--- | :--- |
| Auth (Login, Register, Logout) | Implemented | `handlers/auth/login.go`, `handlers/auth/register.go`, `routes/web.go` |
| User Model & Migrations | Implemented | `models/user.go`, `database/migrations/` (`users`, `cache`, `jobs`) |
| Dashboard Route | Stub (`web.Text`) | `routes/web.go` |
| RBAC / Roles & Permissions | Missing | — |
| Multi-Company / Multi-Branch | Missing | — |
| Master Data (Products, Warehouses, Customers, Vendors) | Missing | — |
| Inventory Ledger Engine | Missing | — |
| Procurement (PR, PO, GRN, Bill, 3-Way Match) | Missing | — |
| Sales (Quotation, SO, DO, Invoice, Payment) | Missing | — |
| Accounting (CoA, Journal, AP/AR, Reports) | Missing | — |
| Audit Trail (Immutable) | Missing | — |

---

## 3. Strategi Data & Integritas (PostgreSQL + Idempotency)

### Prinsip Wajib
1. **Multi-tenant / Multi-branch scoping:** Semua tabel operasional memiliki `company_id` (dan `branch_id` bila relevan). Query wajib ter-scope oleh context user aktif.
2. **Inventory Ledger (Append-Only):**
   - Jangan mengubah kolom `stock` secara langsung tanpa baris ledger.
   - Tabel `stock_ledger_entries` mencatat `qty_in`, `qty_out`, `unit_cost`, `batch_no`, `expiry_date`, `reference_type`, `reference_id`, `idempotency_key` (UNIQUE).
   - Gunakan **row-level locking** (`SELECT ... FOR UPDATE`) atau transaksi serializable saat memotong stok untuk mencegah *race condition* / stok minus.
3. **Accounting Posting Engine (Double-Entry, Append-Only):**
   - Setiap dokumen operasional (GRN, DO, Invoice, Payment) memicu **queued job** dengan `idempotency_key` (UNIQUE pada `journal_entries`).
   - Invariant wajib: `SUM(debit) == SUM(credit)` divalidasi sebelum commit transaksi.
   - Koreksi jurnal dilakukan via *reversal entry*, bukan `UPDATE`/`DELETE`.
4. **Audit Trail (Immutable):**
   - Tabel `audit_logs` mencatat `user_id`, `company_id`, `action`, `entity_type`, `entity_id`, `old_values` (JSONB), `new_values` (JSONB), `created_at`.

### Rancangan Skema Database per Fase

- **Fase 1A — Foundation (Core & RBAC):**
  - `companies`, `branches`
  - `roles`, `permissions`, `role_permissions`, `user_roles`
  - `audit_logs`
- **Fase 1B — Master Data:**
  - `uoms`, `product_categories`, `products`, `product_variants`
  - `warehouses`, `customers`, `vendors`, `price_lists`, `price_list_items`
- **Fase 1C — Inventory Ledger:**
  - `stock_ledger_entries`, `stock_balances` (materialized/summary table di-update dalam transaksi yang sama)
  - `stock_adjustments`, `stock_transfers`, `stock_opnames`
- **Fase 1D — Procurement & Sales Dasar:**
  - `purchase_requests`, `purchase_orders`, `purchase_order_items`, `goods_receipts`, `goods_receipt_items`
  - `quotations`, `sales_orders`, `sales_order_items`, `delivery_orders`, `delivery_order_items`
- **Fase 2 — Finance & Accounting:**
  - `chart_of_accounts`, `journal_entries`, `journal_lines`
  - `vendor_bills`, `customer_invoices`, `payments`, `credit_notes`, `debit_notes`

---

## 4. Rencana Implementasi Bertahap

### Fase 1: MVP (Core & Operasional) — Bulan 1–3
- [ ] **1.1 Foundation & RBAC**: Migrasi `companies`, `branches`, `roles`, `permissions`, `audit_logs`; middleware & policy authorization menggunakan `auth.Ability`.
- [ ] **1.2 Master Data CRUD**: Resource handler standar (`Index`, `Show`, `Create`, `Store`, `Edit`, `Update`, `Destroy`) untuk Produk, UoM, Gudang, Customer, Vendor.
- [ ] **1.3 Inventory Ledger Engine**: Transaksi stok masuk/keluar/transfer/adjustment dengan `idempotency_key` dan locking anti-race-condition.
- [ ] **1.4 Procurement Dasar**: PR → Approval → PO → GRN (memicu stock ledger masuk).
- [ ] **1.5 Sales Dasar**: Quotation → SO → DO (memicu stock ledger keluar & cek credit limit).

### Fase 2: Keuangan & Otomasi — Bulan 4–5
- [ ] **2.1 CoA & Journal Engine**: Queue job idempotent untuk *auto-posting* jurnal dari GRN, DO, Invoice, dan Payment.
- [ ] **2.2 3-Way Matching & AP/AR**: Validasi PO ↔ GRN ↔ Vendor Bill; pelacakan umur hutang/piutang (*aging*) dan pembayaran parsial.
- [ ] **2.3 Laporan & Bulk Export**: Neraca, Laba Rugi, Arus Kas, Buku Besar, dan export Excel/PDF asinkron via queue.

### Fase 3: Integrasi & Skalabilitas — Bulan 6+
- [ ] **3.1 External Integrations**: Webhook/API sync untuk POS, e-commerce, dan payment gateway dengan retry & DLQ.
- [ ] **3.2 Executive Analytics & 2FA**: Dashboard agregasi KPI dan 2FA untuk role Finance/Executive.

---

## 5. Keamanan & Kontrol Akses

- **RBAC Enforcement:** Semua route ERP wajib dilindungi `auth.Authenticate{}` + pengecekan policy server-side (`auth.Ability`). Frontend hanya menyembunyikan menu, bukan sebagai trust boundary.
- **Anti-IDOR:** Setiap query `Show`/`Update`/`Destroy` wajib menyertakan filter `company_id` milik user yang sedang login.
- **Validasi Input:** Gunakan `r.Validate[T]()` dengan `validation.For` pada semua mutasi data.
- **Rate Limiting:** Terapkan `rate.Check` pada endpoint login, approval sensitif, dan export massal.

---

## 6. Strategi Verifikasi & Testing

- Feature tests di `tests/feature/` menggunakan `tests.New(t)` untuk alur auth, RBAC, CRUD master data, dan state transition PR→PO→GRN / SO→DO.
- Concurrency test khusus pada **Inventory Ledger** (simulasi pemotongan stok paralel untuk memastikan tidak ada stok minus dan `idempotency_key` mencegah duplikasi).
- Unit/direct test untuk **Accounting Posting Engine** (memastikan `SUM(debit) == SUM(credit)` dan retry aman).
- Jalankan `go vet ./...` dan `go test ./...` pada setiap milestone.
