# Kondisi Kode Saat Ini

Diperiksa 2026-12-23 pada commit `d5139a8`. **B1 sampai B5, R1, dan R2 sudah diperbaiki pada hari yang sama** dan dijaga test di `tests/feature/`.

## 1. Ringkasan

| Bagian | Kondisi |
| :--- | :--- |
| Login dan logout | Berfungsi. Akun dibuat dengan perintah `user:create` |
| Peran dan izin | Tabel ada, tidak pernah diperiksa |
| Perusahaan dan cabang | Tabel ada, semua handler memakai perusahaan `DEFAULT` |
| Produk | Lihat, tambah, hapus. Belum bisa mengubah |
| Inventori | Stok masuk dan keluar manual berfungsi. Belum terhubung ke jurnal |
| Gudang, pelanggan, vendor | Lihat, tambah, hapus. Belum bisa mengubah |
| Pembelian dan penjualan | Hanya tabel dan model |
| Keuangan | Hanya tabel, model, dan 8 akun contoh |
| Jejak audit | Tabel ada, belum pernah diisi |
| Dashboard | Angka ditulis tetap di kode |

## 2. Bug yang ditemukan dan sudah diperbaiki

Penjelasan di bawah menggambarkan kondisi sebelum perbaikan.

### B1. Halaman Produk dan Inventori error 500

Field `UOMID` pada `models/master.go` dipetakan framework ke kolom `uomid`, sedangkan kolomnya bernama `uom_id`. Membaca maupun menyimpan produk selalu gagal.

**Perbaikan:** tag ``db:"uom_id"`` pada field tersebut.

### B2. Stok bisa minus

Stok 20 unit dikeluarkan 50 dan hasilnya **−30**. Komentar di `handlers/inventory/inventory.go` menyebut stok minus ditolak, tetapi pemeriksaannya tidak ada.

**Perbaikan:** `actions.PostStockMovement` mengunci saldo dan menolak kelebihan. Database juga menolak lewat `CHECK`. Uji 200 pengeluaran paralel atas stok 50 menghasilkan tepat 50 berhasil.

### B3. Harga rata-rata tidak dihitung

Masuk 10 @ 100 lalu 10 @ 200 menghasilkan rata-rata **100**. Seharusnya 150. Form juga tidak punya input harga, sehingga semua barang masuk bernilai 0.

**Perbaikan:** rata-rata dihitung dari nilai total stok, dan harga wajib diisi untuk barang masuk.

### B4. Arah pergerakan tidak divalidasi

Mengirim arah `sideways` diterima dan dihitung sebagai barang masuk.

**Perbaikan:** hanya `in` dan `out` yang diterima.

### B5. Siapa pun dapat mendaftar dan memakai ERP

`POST /register` terbuka dan langsung membuat pengguna masuk. Karena peran tidak diperiksa, pendaftar baru dapat menambah stok serta membuka dan menghapus master data.

**Perbaikan:** route dan form registrasi dihapus. Setiap pengguna yang masuk masih dapat mengakses semua modul sampai hak akses fase 1 selesai.

## 3. Risiko dari pembacaan kode

| ID | Temuan | Akibat |
| :--- | :--- | :--- |
| R1 | ~~Saldo stok dan kartu stok ditulis tanpa transaksi database~~ | Sudah diperbaiki |
| R2 | ~~Kunci idempotensi berisi waktu saat ini~~ | Sudah diperbaiki |
| R3 | Uang dan jumlah memakai `float64`, kecuali stok yang sudah diperbaiki | Selisih pembulatan |
| R4 | Satuan pada form produk tidak dicek milik perusahaan yang sama. Form stok sudah diperbaiki | Data antar perusahaan tercampur |
| R5 | Menghapus perusahaan ikut menghapus kartu stok dan jurnal (`CascadeOnDelete`) | Pembukuan hilang |
| R6 | Produk, pelanggan, dan vendor dihapus permanen | Riwayat hilang |
| R7 | Tanggal jurnal, faktur, dan jatuh tempo memakai `Timestamp` | Tanggal bisa bergeser karena zona waktu |
| R8 | Satu pembayaran hanya menunjuk satu dokumen | Pembayaran gabungan tidak bisa dicatat |
| R9 | Daftar dimuat seluruhnya tanpa halaman | Lambat saat data banyak |
| R10 | Framework v0.2.0, sudah ada v0.5.0 | Makin lama ditunda, makin banyak perubahan |
| R11 | Belum ada CI | Kerusakan seperti B1 tidak terdeteksi |

## 4. Yang sudah baik dan dipertahankan

- Kolom database sudah memakai `Decimal`. Yang perlu diganti hanya tipe di model Go.
- Tabel operasional utama sudah memiliki `company_id`, dan kartu stok sudah punya kunci idempotensi unik.
- Handler per modul, layout, dan pola halaman Inertia sudah konsisten.
- Pilihan modular monolith di rencana 2026-12-21 tepat untuk tahap ini.
