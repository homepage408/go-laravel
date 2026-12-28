# Frontend Architecture & UI Plan: Sistem ERP (Inertia + React + Tailwind)

- **Tanggal:** 2026-12-21
- **Sumber:** [prd.md](../../prd.md) (Draft v1.0)
- **Stack Aktual Repo:** Inertia v3 + React 19 + TypeScript + Tailwind CSS v4 + Vite Plus

> Identitas visual di bagian 2 digantikan oleh [desain-ui.md](../plans/desain-ui.md) sejak 2026-12-29.

---

## 1. Status Frontend Saat Ini (Verified)

| Halaman / Komponen | Status | Lokasi |
| :--- | :--- | :--- |
| Landing Page (`Welcome`) | Implemented | `resources/js/pages/Welcome.tsx` |
| Auth Layout (Ambient, non-boxy) | Implemented | `resources/js/layouts/AuthLayout.tsx` |
| Login & Register (1 halaman, CSS motion) | Implemented | `resources/js/pages/Auth/Login.tsx` |
| Error Page | Implemented | `resources/js/pages/Error.tsx` |
| App Shell / ERP Layout (Sidebar + Header) | Missing | — |
| Dashboard Analitik / Operasional | Missing | — |
| Master Data, Inventory, Procurement, Sales, Finance UI | Missing | — |

---

## 2. Prinsip Desain & Arsitektur UI (Anti-AI-Slop)

1. **Konsisten dengan identitas visual yang sudah ada:** Gunakan palet hangat-netral (`stone-50`, `stone-900`), tipografi `Instrument Sans` (data/tabel/form) + `Instrument Serif` (heading utama), whitespace lega, dan minim border/shadow berlebihan.
2. **Alur Kerja HTML-to-React:** Setiap modul dapat dimulai dari template HTML + Tailwind di folder `design/` (opsional), lalu dikonversi menjadi komponen TypeScript reusable di `resources/js/components/` dan halaman Inertia di `resources/js/pages/`.
3. **Dense tapi rapi untuk ERP:** Tabel dan form operasional harus mudah dipindai (alignment angka rata kanan `tabular-nums`, status badge minimal, sticky table header, filter bar bersih).
4. **Frontend bukan trust boundary:** Sembunyikan tombol/menu berdasarkan `permissions` dari Inertia shared props untuk UX, namun backend tetap menjadi penentu akses.
5. **Aksesibilitas & Motion:** Semantic HTML (`<nav>`, `<main>`, `<table>`, `<label>`), keyboard focus ring yang jelas, responsif mobile/tablet/desktop, dan selalu dukung `motion-reduce:`.

---

## 3. Struktur Folder Frontend yang Direncanakan

```text
resources/js/
├── layouts/
│   ├── AuthLayout.tsx          # (sudah ada)
│   └── AppLayout.tsx           # Sidebar collapsible + topbar + breadcrumb + user menu
├── components/
│   ├── DataTable.tsx           # Tabel reusable (sort, pagination, empty state, loading)
│   ├── StatusBadge.tsx         # Badge status seragam (Draft, Pending, Approved, Paid, dll)
│   ├── ConfirmDialog.tsx       # Dialog konfirmasi aksi destruktif/approval
│   └── FormField.tsx           # Wrapper label + input + error message Inertia
├── pages/
│   ├── Welcome.tsx             # (sudah ada)
│   ├── Auth/Login.tsx          # (sudah ada)
│   ├── Dashboard.tsx           # Ringkasan KPI & aktivitas terbaru
│   ├── Master/                 # Products, Warehouses, Customers, Vendors
│   ├── Inventory/              # Stock Ledger, Adjustments, Transfers, Opname
│   ├── Procurement/            # PR, PO, GRN, Vendor Bills
│   ├── Sales/                  # Quotations, SO, DO, Invoices
│   ├── Finance/                # CoA, Journals, AP/AR, Financial Reports
│   └── Settings/               # Companies, Branches, Roles, Audit Logs
```

---

## 4. Rencana Implementasi Bertahap

### Fase 1: Foundation & Operasional (Bulan 1–3)
- [ ] **1.1 App Shell (`AppLayout.tsx`)**: Sidebar navigasi per modul (collapse di mobile), switcher cabang/perusahaan, dropdown profil + tombol Logout (`POST /logout`).
- [ ] **1.2 Shared UI Primitives**: `DataTable`, `StatusBadge`, `FormField`, `ConfirmDialog`, serta toast/flash notification dari `status` shared prop.
- [ ] **1.3 Dashboard Awal (`Dashboard.tsx`)**: Ganti stub `web.Text("Dashboard")` dengan halaman Inertia yang menampilkan ringkasan stok, PO/SO aktif, dan aksi cepat.
- [ ] **1.4 Master Data UI**: List + Create/Edit form untuk Produk, Gudang, Customer, dan Vendor.
- [ ] **1.5 Inventory UI**: Kartu stok (*stock ledger*) read-only dengan filter produk/gudang/tanggal, form adjustment, transfer, dan stock opname.
- [ ] **1.6 Procurement & Sales UI**: Form multi-line item (tambah/hapus baris barang dinamis dengan kalkulasi subtotal/pajak real-time) untuk PR/PO/GRN dan Quotation/SO/DO.

### Fase 2: Keuangan & Laporan (Bulan 4–5)
- [ ] **2.1 CoA & Journal Viewer**: Struktur akun hierarkis dan detail jurnal debit/kredit seimbang.
- [ ] **2.2 3-Way Matching & AP/AR UI**: Tampilan perbandingan PO ↔ GRN ↔ Bill dan tabel umur hutang/piutang.
- [ ] **2.3 Laporan Keuangan & Export**: Filter periode, preview Neraca/Laba Rugi/Buku Besar, tombol trigger export async + indikator status download.

### Fase 3: Eksekutif & Optimasi (Bulan 6+)
- [ ] **3.1 Executive Dashboard**: Ringkasan analitik read-only untuk manajemen.
- [ ] **3.2 Settings 2FA & Audit Log Viewer**: Filter & diff `old_values` vs `new_values`.

---

## 5. Kontrak Data & State Management

- Gunakan **Inertia `Form` / `useForm`** untuk semua mutasi data agar error validasi dari backend langsung ter-map ke field yang sesuai.
- State filter, search, sort, dan pagination disimpan di **URL query string** (`router.get(..., { preserveState: true, replace: true })`) agar link bisa di-bookmark dan di-refresh.
- Selalu sediakan 4 state pada setiap halaman data: **loading**, **empty**, **error**, dan **success**.

---

## 6. Strategi Verifikasi

- `npm run types:check` (TypeScript strict check)
- `npm run check` (lint + formatting Vite Plus)
- `npm run build` (verifikasi bundle production)
- Cek manual alur kritis: navigasi mobile sidebar, validasi form error, filter/pagination tabel, dan akses berdasarkan role.
