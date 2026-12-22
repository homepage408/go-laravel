# PRD: Sistem ERP Terintegrasi

| Atribut | Detail |
| :--- | :--- |
| Status | Draft v2.0 (2026-12-23), menggantikan Draft v1.0 |
| Pemilik keputusan | Pemilik repo. Ini project pribadi, belum ada klien |
| Stack | Laravel for Go (`go.laravel.com`), PostgreSQL, Inertia, React, TypeScript, Tailwind |
| Arsitektur | Modular monolith, satu binary Go |

**Dokumen pendukung**

| Dokumen | Isi |
| :--- | :--- |
| [riset-erp.md](docs/erp/riset-erp.md) | Hasil riset: siklus ERP, regulasi Indonesia, praktik implementasi, sumber |
| [aturan-bisnis.md](docs/erp/aturan-bisnis.md) | Status dokumen, jurnal otomatis, rumus stok dan pajak, pemisahan tugas |
| [model-data.md](docs/erp/model-data.md) | Tabel yang ada, yang kurang, dan yang harus diubah |
| [kondisi-kode.md](docs/erp/kondisi-kode.md) | Hasil pemeriksaan kode saat ini dan bug yang ditemukan |
| [roadmap.md](docs/erp/roadmap.md) | Urutan pengerjaan, syarat lulus tiap fase, pengujian, go-live |
| [keputusan.md](docs/erp/keputusan.md) | Keputusan arsitektur dan asumsi perusahaan contoh |

Jika dokumen lama di `docs/plan-be/` atau `docs/plan-fe/` bertentangan dengan PRD ini, PRD ini yang berlaku.

---

## 1. Ringkasan

ERP ini menyatukan pembelian, stok, penjualan, dan akuntansi dalam satu sistem. Setiap transaksi operasional langsung memperbarui stok dan buku besar, sehingga laporan keuangan tidak perlu disusun ulang secara manual.

**Masalah yang diselesaikan**

- Data gudang, penjualan, dan keuangan terpisah sehingga angkanya berbeda.
- Transaksi diinput berulang kali untuk operasional dan akuntansi.
- Tutup buku lama karena selisih baru dicari di akhir bulan.

**Batasan proyek.** Ini project pribadi tanpa klien, jadi memakai perusahaan contoh dan hanya regulasi yang aturannya jelas dan terbuka di internet. Rinciannya ada di [keputusan.md](docs/erp/keputusan.md).

1. Perusahaan contoh adalah perusahaan dagang atau distribusi di Indonesia.
2. Perusahaan contoh berstatus PKP dan memungut PPN.
3. Mata uang rilis pertama hanya Rupiah.
4. Satu instalasi dapat memuat beberapa perusahaan dan cabang milik satu grup, bukan SaaS untuk umum.

## 2. Tujuan dan ukuran keberhasilan

| Tujuan | Ukuran | Target |
| :--- | :--- | :--- |
| Stok dapat dipercaya | Selisih stok sistem terhadap hasil opname | Di bawah 0,5% |
| Buku selalu cocok | Selisih nilai stok, piutang, utang, dan GRNI terhadap akun kontrolnya | Rp0 setiap hari |
| Tutup buku lebih cepat | Hari kerja untuk menutup satu bulan | Turun minimal 50% dari baseline |
| Aplikasi responsif | Waktu respons p95 transaksi standar | Di bawah 200 ms |
| Laporan cepat | Laporan bulanan pada volume data yang disepakati | Di bawah 10 detik |

Baseline tutup buku baru dapat diukur jika sudah ada pengguna nyata. Untuk sekarang, uji performa memakai volume data contoh.

## 3. Pengguna

| Peran | Pekerjaan utama | Batas penting |
| :--- | :--- | :--- |
| Super Admin | Perusahaan, cabang, pengguna, peran | Tidak otomatis boleh memposting transaksi |
| Staf Pembelian | PR, PO, permintaan penawaran | Tidak boleh menyetujui PO sendiri |
| Manajer Pembelian | Menyetujui PR dan PO | Sesuai batas nominal |
| Staf Gudang | Penerimaan, pengiriman, transfer, hitung opname | Tidak melihat harga dan tidak menyetujui penyesuaian |
| Staf Penjualan | Penawaran, SO, pelanggan | Tidak boleh mengubah limit kredit |
| Manajer Penjualan | Menyetujui diskon dan pelepasan limit kredit | Sesuai batas nominal |
| Staf Keuangan | Tagihan, faktur, pembayaran | Yang membuat pembayaran bukan yang menyetujui |
| Akuntan | Jurnal, pajak, rekonsiliasi, tutup buku | Tidak boleh mengubah rekening vendor |
| Manajemen | Dashboard, laporan, persetujuan nominal besar | Tidak menginput transaksi |
| Auditor | Membaca semua dokumen dan jejak audit | Hanya baca |

Matriks pemisahan tugas lengkap ada di [aturan-bisnis.md](docs/erp/aturan-bisnis.md#7-pemisahan-tugas).

## 4. Ruang lingkup

**Rilis 1:** fondasi dan hak akses, master data, stok, pembelian, penjualan, kas dan bank, akuntansi, pajak dasar, laporan, migrasi data.

**Setelah rilis 1:** aset tetap, anggaran, POS dan marketplace, CRM, multi mata uang, HR dan payroll, manufaktur, proyek, konsolidasi grup.

**Bukan bagian produk ini:** aplikasi mobile native, layanan SaaS untuk publik, dan pelaporan SPT langsung ke DJP.

Alasan menunda payroll dan manufaktur: keduanya punya aturan sendiri yang besar, dan tidak dibutuhkan agar siklus beli, simpan, jual, dan bukukan berjalan utuh.

## 5. Kebutuhan fungsional

Prioritas: **W** wajib di rilis 1, **S** sebaiknya ada di rilis 1, **N** setelah rilis 1. Kolom fase merujuk ke [roadmap.md](docs/erp/roadmap.md).

### 5.1 Fondasi dan hak akses

| ID | Kebutuhan | Prioritas | Fase |
| :--- | :--- | :---: | :---: |
| CORE-01 | Akun pengguna dibuat atau diundang oleh admin. Pendaftaran publik ditutup. | W | 0 |
| CORE-02 | Pengguna memiliki satu atau beberapa peran pada perusahaan dan cabang tertentu. | W | 1 |
| CORE-03 | Setiap aksi diperiksa di server. Data perusahaan lain tidak dapat dibaca atau diubah. | W | 1 |
| CORE-04 | Pengguna dapat memilih perusahaan dan cabang aktif sesuai haknya. | W | 1 |
| CORE-05 | Jejak audit mencatat siapa, kapan, dokumen apa, nilai lama, dan nilai baru. Tidak dapat diubah lewat aplikasi. | W | 1 |
| CORE-06 | Nomor dokumen otomatis per perusahaan, jenis dokumen, dan periode. | W | 1 |
| CORE-07 | Persetujuan bertingkat berdasarkan jenis dokumen, nominal, dan cabang, termasuk delegasi. | W | 1 |
| CORE-08 | Lampiran pada dokumen, dengan pemeriksaan hak akses saat diunduh. | W | 1 |
| CORE-09 | Notifikasi persetujuan dan jatuh tempo di aplikasi dan email. | S | 3 |
| CORE-10 | 2FA untuk admin, keuangan, dan pemberi persetujuan. | W | 6 |
| CORE-11 | Impor dan ekspor data dengan pratinjau, validasi per baris, dan laporan kesalahan. | W | 1 |

### 5.2 Master data

| ID | Kebutuhan | Prioritas | Fase |
| :--- | :--- | :---: | :---: |
| MD-01 | Produk: SKU, barcode, kategori, satuan, jenis (barang atau jasa), dan status. | W | 1 |
| MD-02 | Konversi satuan, misalnya 1 BOX = 24 PCS. Stok selalu disimpan dalam satuan dasar. | W | 1 |
| MD-03 | Pelanggan dan vendor: NPWP/NIK, NITKU, alamat, kontak, termin, dan rekening bank. | W | 1 |
| MD-04 | Perubahan rekening bank vendor memerlukan persetujuan orang kedua. | W | 1 |
| MD-05 | Gudang dan lokasi di dalam gudang. | W (gudang), S (lokasi) | 1 |
| MD-06 | Daftar harga berdasarkan pelanggan, jumlah, dan tanggal berlaku. | S | 4 |
| MD-07 | Data yang sudah dipakai transaksi dinonaktifkan, bukan dihapus. | W | 1 |
| MD-08 | Varian produk, seperti ukuran dan warna. | N | 7 |

### 5.3 Stok dan gudang

| ID | Kebutuhan | Prioritas | Fase |
| :--- | :--- | :---: | :---: |
| INV-01 | Setiap pergerakan tercatat di kartu stok yang hanya bisa ditambah. Koreksi memakai dokumen balik. | W | 2 |
| INV-02 | Stok tidak boleh minus, termasuk saat dua transaksi berjalan bersamaan. | W | 2 |
| INV-03 | Penilaian stok dengan rata-rata bergerak per perusahaan, produk, dan gudang. | W | 2 |
| INV-04 | Permintaan yang terkirim dua kali hanya diproses sekali. | W | 2 |
| INV-05 | Sistem membedakan stok fisik, stok dipesan, dan stok tersedia. | W | 4 |
| INV-06 | Transfer antar gudang dua langkah: kirim lalu terima, dengan status barang dalam perjalanan. | W | 2 |
| INV-07 | Penyesuaian stok dengan alasan dan persetujuan. | W | 2 |
| INV-08 | Stok opname: bekukan daftar hitung, input hasil, tinjau selisih, setujui, posting. | W | 2 |
| INV-09 | Pelacakan batch dan kedaluwarsa, dengan saran pengambilan FEFO. | S | 7 |
| INV-10 | Titik pemesanan ulang dan saran pembelian. | S | 7 |
| INV-11 | Biaya tambahan pembelian (ongkir, bea) dibebankan ke nilai barang. | S | 7 |

INV-09 menjadi wajib sebelum go-live jika perusahaan menjual makanan, obat, atau kosmetik.

### 5.4 Pembelian

Alur: PR, persetujuan, PO, penerimaan barang (GRN), tagihan vendor, pembayaran.

| ID | Kebutuhan | Prioritas | Fase |
| :--- | :--- | :---: | :---: |
| PUR-01 | PR multi-baris, disetujui, lalu diubah menjadi satu atau beberapa PO. | W | 3 |
| PUR-02 | PO dengan harga, diskon, pajak, termin, dan versi revisi. | W | 3 |
| PUR-03 | GRN parsial. Kelebihan terima ditolak kecuali dalam toleransi. | W | 3 |
| PUR-04 | Tagihan vendor dicocokkan per baris dengan PO dan GRN. Selisih di luar toleransi menahan pembayaran. | W | 3 |
| PUR-05 | Retur ke vendor dan nota debit. | W | 3 |
| PUR-06 | Uang muka vendor dan alokasinya ke tagihan. | W | 3 |
| PUR-07 | Tagihan jasa atau biaya tanpa GRN, dengan jalur persetujuan sendiri. | W | 3 |
| PUR-08 | Permintaan dan perbandingan penawaran beberapa vendor. | N | 7 |

### 5.5 Penjualan

Alur: penawaran, SO, pengiriman (DO), faktur, penerimaan pembayaran.

| ID | Kebutuhan | Prioritas | Fase |
| :--- | :--- | :---: | :---: |
| SAL-01 | Penawaran dengan masa berlaku, dapat diubah menjadi SO. | W | 4 |
| SAL-02 | Konfirmasi SO memesan stok dan memeriksa limit kredit. | W | 4 |
| SAL-03 | SO yang melewati limit atau punya tagihan lewat jatuh tempo ditahan sampai disetujui. | W | 4 |
| SAL-04 | DO parsial dan sisa pesanan. | W | 4 |
| SAL-05 | Faktur dari satu atau beberapa DO, serta faktur jasa. | W | 4 |
| SAL-06 | Retur pelanggan dan nota kredit. Barang diperiksa sebelum kembali ke stok jual. | W | 4 |
| SAL-07 | Uang muka pelanggan dan alokasinya. | W | 4 |
| SAL-08 | Diskon di atas batas peran memerlukan persetujuan. | W | 4 |
| SAL-09 | Cetak penawaran, surat jalan, dan faktur sebagai PDF. | W | 4 |
| SAL-10 | POS dan sinkronisasi marketplace. | N | 7 |

### 5.6 Keuangan, akuntansi, dan pajak

| ID | Kebutuhan | Prioritas | Fase |
| :--- | :--- | :---: | :---: |
| FIN-01 | Bagan akun bertingkat. Akun induk dan akun kontrol tidak dapat dijurnal manual. | W | 2 |
| FIN-02 | Pemetaan akun per kategori produk, pajak, dan jenis transaksi. | W | 2 |
| FIN-03 | Dokumen, stok, dan jurnal tersimpan bersama atau batal bersama. Debit selalu sama dengan kredit. | W | 2 |
| FIN-04 | Jurnal yang sudah diposting tidak dapat diubah. Koreksi memakai jurnal balik. | W | 2 |
| FIN-05 | Periode akuntansi: terbuka, ditutup sementara, dikunci. | W | 2 |
| FIN-06 | Satu pembayaran dapat dialokasikan ke banyak tagihan, dan sebaliknya. | W | 3 |
| FIN-07 | Umur piutang dan utang per tanggal tertentu. | W | 5 |
| FIN-08 | Kas, bank, transfer antar rekening, impor mutasi, dan rekonsiliasi. | W | 5 |
| FIN-09 | Neraca saldo, buku besar, neraca, laba rugi, dan arus kas. Angka dapat ditelusuri sampai dokumen asal. | W | 5 |
| FIN-10 | Daftar periksa tutup bulan dan jurnal penutup tahunan. | W | 5 |
| FIN-11 | Aset tetap dan penyusutan. | S | 7 |
| FIN-12 | Anggaran dibanding realisasi. | N | 7 |
| TAX-01 | Aturan pajak dengan tanggal berlaku. Tarif tidak ditulis tetap di kode. | W | 2 |
| TAX-02 | PPN keluaran dan masukan, termasuk DPP nilai lain. | W | 3 |
| TAX-03 | Ekspor faktur pajak ke XML Coretax, lalu simpan nomor seri dan status hasilnya. | W | 5 |
| TAX-04 | PPh yang dipotong dari vendor dan yang dipotong oleh pelanggan. | W | 5 |
| TAX-05 | Integrasi langsung melalui PJAP. | N | 7 |

### 5.7 Laporan dan dashboard

| ID | Kebutuhan | Prioritas | Fase |
| :--- | :--- | :---: | :---: |
| REP-01 | Dashboard sesuai peran dengan angka dari transaksi nyata. | W | 5 |
| REP-02 | Laporan stok: kartu stok, nilai stok, stok lambat bergerak. | W | 2 |
| REP-03 | Laporan pembelian dan penjualan per periode, produk, vendor, dan pelanggan. | W | 5 |
| REP-04 | Ekspor Excel dan PDF. Ekspor besar berjalan di antrean dan tautannya kedaluwarsa. | W | 5 |
| REP-05 | Laporan pencocokan harian untuk setiap akun kontrol. | W | 2 |

## 6. Kebutuhan non-fungsional

| Area | Kebutuhan |
| :--- | :--- |
| Ketepatan angka | Uang, jumlah, dan tarif memakai desimal eksak (`numeric.Decimal`), tidak pernah `float64`. |
| Integritas | Aturan penting dijaga di database lewat `CHECK`, foreign key, dan `UNIQUE`, bukan hanya di kode. |
| Konkurensi | Pengeluaran stok paralel tidak menghasilkan stok minus atau pencatatan ganda. |
| Keamanan | Hak akses di server, 2FA untuk peran sensitif, TLS, pembatasan percobaan login, rahasia di luar repo. |
| Data pribadi | Inventaris data pribadi, akses seminimal mungkin, dan prosedur notifikasi kebocoran. |
| Retensi | Dokumen pembukuan disimpan 10 tahun dan tersimpan di Indonesia. |
| Ketersediaan | Target 99,9% setelah masa stabilisasi. |
| Pemulihan | Backup harian dan PITR. Usulan awal: RPO 15 menit, RTO 4 jam. Pemulihan diuji sebelum go-live. |
| Pemantauan | Log terstruktur, peringatan job gagal, dan peringatan saat pencocokan harian berselisih. |
| Antarmuka | Bahasa Indonesia, format `Rp1.234.567,89`, zona waktu Asia/Jakarta, dapat dipakai dengan keyboard, layar gudang nyaman di tablet. |

## 7. Kriteria penerimaan rilis 1

Rilis 1 selesai jika semua skenario ini lulus dengan data contoh:

1. Beli 100 unit seharga Rp10.000, terima, catat tagihan, dan bayar. Lalu jual 40 unit seharga Rp15.000, kirim, buat faktur, dan terima pembayaran. Hasilnya harus sama dengan [contoh hitungan](docs/erp/aturan-bisnis.md#5-contoh-lengkap-untuk-uji-penerimaan).
2. Dua pengguna mengeluarkan stok terakhir secara bersamaan. Hanya satu yang berhasil.
3. Permintaan posting yang sama dikirim dua kali. Hanya ada satu pergerakan stok dan satu jurnal.
4. Pengguna Perusahaan A mencoba membuka dokumen Perusahaan B lewat URL. Akses ditolak.
5. Pembuat PO mencoba menyetujui PO miliknya sendiri. Aksi ditolak.
6. Tagihan vendor melebihi harga PO di luar toleransi. Pembayaran tertahan.
7. Transaksi bertanggal di periode terkunci ditolak.
8. Semua akun kontrol cocok dengan buku pembantunya setelah satu bulan transaksi contoh.
9. Database dipulihkan dari backup ke server lain, dan neraca saldonya sama.

## 8. Risiko

| Risiko | Dampak | Penanganan |
| :--- | :--- | :--- |
| Ruang lingkup melebar | Tidak pernah selesai | Modul di luar rilis 1 masuk fase 7. Perubahan harus tercatat di `keputusan.md`. |
| Framework masih beta | Perubahan API yang merusak | Kunci versi, tingkatkan versi lebih awal, baca `docs/upgrade.md` tiap rilis. |
| Data lama kotor | Saldo awal salah | Bersihkan data lebih awal dan lakukan beberapa kali latihan migrasi. |
| Aturan pajak berubah | Faktur ditolak | Tarif bertanggal berlaku. Tinjauan konsultan pajak wajib sebelum dipakai perusahaan nyata. |
| Pengguna kembali ke Excel | ERP tidak dipakai | Libatkan pengguna kunci sejak fase 1 dan sediakan ekspor. |
| Kesalahan jurnal otomatis | Laporan salah | Aturan jurnal dites dengan contoh hitungan, pencocokan harian otomatis. Tinjauan akuntan sebelum dipakai perusahaan nyata. |
