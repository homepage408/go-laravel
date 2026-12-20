# Product Requirements Document (PRD): Sistem ERP (Arsitektur Laravel & Go)

| Atribut | Detail |
| :--- | :--- |
| **Nama Produk** | Sistem Enterprise Resource Planning (ERP) Terintegrasi |
| **Status Dokumen** | Draft v1.0 |
| **Arsitektur Utama** | Hybrid (Laravel untuk Core Business & UI, Go untuk High-Concurrency Services) |
| **Target Pengguna** | Operasional, Gudang, Pengadaan, Penjualan, Keuangan, dan Manajemen |

---

## 1. Ringkasan Eksekutif & Tujuan Bisnis

Sistem ERP ini dirancang untuk menyatukan proses bisnis inti perusahaan—mulai dari pengadaan, manajemen stok, penjualan, hingga pencatatan akuntansi—ke dalam satu platform terpusat. Pendekatan *hybrid* menggunakan **Laravel** dan **Go (Golang)** dipilih untuk menyeimbangkan kecepatan pengembangan fitur bisnis dengan performa tinggi pada pemrosesan data berskala besar.

### Tujuan Utama
* **Sentralisasi Data:** Menghilangkan silo data antar departemen (Gudang, Penjualan, dan Keuangan) dengan *single source of truth*.
* **Otomasi Pencatatan:** Mengurangi input manual melalui integrasi otomatis dari transaksi operasional ke jurnal akuntansi.
* **Akurasi & Kecepatan:** Menjamin konsistensi stok dan saldo keuangan secara *real-time* meskipun terjadi lonjakan transaksi.

### Metrik Keberhasilan (KPI)
* **Akurasi Stok:** Selisih antara stok sistem dan stok fisik (*stock opname*) di bawah 0,5%.
* **Kecepatan Tutup Buku (*Closing*):** Waktu penyusunan laporan keuangan bulanan berkurang minimal 50%.
* **Performa Sistem:** Waktu respons API di bawah 200ms untuk transaksi standar dan pemrosesan laporan massal selesai di bawah 10 detik.

---

## 2. Arsitektur Teknis (Pembagian Peran Laravel & Go)

Penggunaan dua bahasa pemrograman dipisahkan secara tegas berdasarkan karakteristik beban kerja:

| Komponen | Teknologi | Tanggung Jawab Utama |
| :--- | :--- | :--- |
| **Core Application & Backoffice** | **Laravel (PHP)** | Manajemen autentikasi & RBAC, UI/Dashboard (Livewire/Inertia/API), CRUD Master Data, alur persetujuan (*approval workflow*), dan konfigurasi sistem. |
| **High-Performance Services** | **Go (Golang)** | *Inventory Ledger Engine* (perhitungan stok *real-time* & anti-*race condition*), *Accounting Posting Engine* (jurnal otomatis), *Bulk Export/Reporting* (PDF/Excel jutaan baris), dan *Integration Worker* (sinkronisasi POS/Marketplace/Webhook). |
| **Komunikasi Antar-Layanan** | **gRPC / REST & Message Broker** | Komunikasi sinkron menggunakan gRPC/REST internal; komunikasi asinkron (event transaksi ke jurnal/stok) menggunakan RabbitMQ atau Kafka. |
| **Penyimpanan Data** | **PostgreSQL & Redis** | PostgreSQL sebagai basis data relasional utama (ACID-compliant); Redis untuk *caching*, *session*, dan *distributed locking*. |

---

## 3. Peran Pengguna & Hak Akses (RBAC)

| Peran (Role) | Tanggung Jawab & Hak Akses Utama |
| :--- | :--- |
| **Super Admin** | Konfigurasi perusahaan/cabang, manajemen peran & izin (*permission*), serta akses penuh ke *audit trail*. |
| **Procurement Staff / Manager** | Membuat *Purchase Request* (PR), *Purchase Order* (PO), mengelola data vendor, dan menyetujui pembelian. |
| **Warehouse Staff** | Mencatat penerimaan barang (GRN), pengeluaran barang (DO), mutasi antar gudang, dan *stock opname*. |
| **Sales Staff / Manager** | Membuat penawaran (*Quotation*), *Sales Order* (SO), mengelola data pelanggan, dan persetujuan diskon. |
| **Finance & Accounting** | Verifikasi tagihan (*3-way matching*), pencatatan pembayaran (AP/AR), rekonsiliasi bank, dan penutupan buku. |
| **Executive / Management** | Akses *read-only* ke *dashboard* analitik, laporan keuangan, dan persetujuan transaksi bernilai tinggi. |

---

## 4. Ruang Lingkup Modul & Kebutuhan Fungsional

### 4.1. Core System & Master Data (Laravel)
* **Multi-Company & Multi-Branch:** Mendukung pengelolaan banyak cabang atau entitas bisnis dalam satu instalasi.
* **Master Data Terpusat:** Pengelolaan katalog produk (SKU, varian, satuan/UoM bertingkat), gudang, pelanggan, pemasok, dan daftar harga (*price list*).
* **Audit Trail:** Mencatat setiap perubahan data (*who, what, when, old value, new value*) secara otomatis dan tidak dapat diubah (*immutable*).

### 4.2. Manajemen Inventaris & Gudang (Laravel + Go Engine)
* **Pelacakan Stok Real-Time:** Pembaruan stok menggunakan *ledger* (kartu stok) yang diproses oleh layanan Go untuk mencegah stok minus akibat transaksi bersamaan (*race condition*).
* **Operasi Gudang:** Mendukung penerimaan barang, pengeluaran barang, transfer antar gudang, penyesuaian stok (*stock adjustment*), dan *stock opname*.
* **Pelacakan Lanjutan:** Dukungan nomor *batch/lot*, tanggal kedaluwarsa (*expiry date*), dan metode penilaian stok (FIFO / Moving Average).

### 4.3. Pengadaan / Procurement (Laravel)
* **Alur Procure-to-Pay:** *Purchase Request* (PR) → *Approval* berjenjang → *Purchase Order* (PO) → *Goods Receipt Note* (GRN) → *Vendor Bill*.
* **3-Way Matching:** Validasi otomatis kesesuaian kuantitas dan harga antara PO, GRN, dan tagihan pemasok sebelum pembayaran disetujui.
* **Retur Pembelian:** Pencatatan pengembalian barang rusak/tidak sesuai ke pemasok beserta pengurangan utang (*debit note*).

### 4.4. Penjualan / Sales & Order Management (Laravel)
* **Alur Order-to-Cash:** *Quotation* → *Sales Order* (SO) → *Delivery Order* (DO) → *Customer Invoice* → *Payment Receipt*.
* **Manajemen Kredit Pelanggan:** Pembatasan otomatis (*credit limit*) jika pelanggan memiliki tagihan jatuh tempo yang melebihi batas.
* **Retur Penjualan:** Penerimaan kembali barang dari pelanggan beserta penerbitan *credit note*.

### 4.5. Keuangan & Akuntansi (Laravel + Go Posting Engine)
* **Chart of Accounts (CoA):** Struktur akun yang fleksibel sesuai standar akuntansi lokal (SAK).
* **Jurnal Otomatis:** Setiap transaksi GRN, DO, Invoice, dan Pembayaran secara otomatis memicu pembuatan jurnal umum melalui *Go Posting Engine*.
* **Hutang & Piutang (AP/AR):** Pelacakan umur hutang/piutang (*aging report*), pembayaran parsial, dan pengingat jatuh tempo.
* **Laporan Keuangan:** Neraca (*Balance Sheet*), Laba Rugi (*Profit & Loss*), Arus Kas (*Cash Flow*), dan Buku Besar (*General Ledger*) yang dapat diekspor ke Excel/PDF.

---

## 5. Kebutuhan Non-Fungsional (NFR)

* **Integritas Data & Idempotency:** Semua proses pemotongan stok dan *posting* jurnal di layanan Go harus bersifat *idempotent* (mencegah pencatatan ganda jika terjadi *retry* jaringan) dan menggunakan transaksi basis data (ACID).
* **Keamanan:** Enkripsi data saat transit (TLS 1.3) dan saat disimpan (*at rest*), proteksi CSRF/XSS/SQL Injection, serta dukungan *Two-Factor Authentication* (2FA) untuk akun level manajerial dan keuangan.
* **Skalabilitas:** Layanan Go dirancang *stateless* agar mudah di-*scale* secara horizontal (*containerized* dengan Docker/Kubernetes) saat volume transaksi meningkat.
* **Ketersediaan & Backup:** Target *uptime* 99,9% dengan *automated daily backup* dan *Point-in-Time Recovery* (PITR) pada PostgreSQL.

---

## 6. Roadmap Implementasi

| Fase | Target Waktu | Fokus & Deliverable Utama |
| :--- | :--- | :--- |
| **Fase 1: MVP (Core & Operasional)** | Bulan 1–3 | Core System (Auth, RBAC, Master Data), Modul Inventory (Go Ledger), Procurement dasar, dan Sales dasar. |
| **Fase 2: Keuangan & Otomasi** | Bulan 4–5 | Modul Finance & Accounting, Go Auto-Posting Engine, 3-Way Matching, Laporan Keuangan, dan Bulk Export. |
| **Fase 3: Integrasi & Skalabilitas** | Bulan 6+ | Integrasi pihak ketiga (POS, E-commerce, Bank/Payment Gateway), Dashboard Eksekutif, dan optimasi performa. |

---

## 7. Risiko & Mitigasi

* **Kompleksitas Sinkronisasi Laravel–Go:** *Mitigasi:* Gunakan kontrak API yang ketat (Protobuf/OpenAPI) dan *message broker* dengan *Dead Letter Queue* (DLQ) untuk menangani pesan yang gagal diproses.
* **Resistensi Pengguna saat Migrasi:** *Mitigasi:* Lakukan *User Acceptance Testing* (UAT) bersama perwakilan tiap departemen sejak Fase 1 dan sediakan fitur impor data massal dari Excel.
