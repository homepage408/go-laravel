# Roadmap Pengerjaan

Fase disusun menurut ketergantungan. PRD v1 mencantumkan perkiraan bulan, tetapi jumlah pengerja dan jam kerjanya belum diketahui, jadi perkiraan itu dihapus. Kolom ukuran membandingkan fase satu sama lain, bukan durasi.

| Fase | Isi | Ukuran | Hasil |
| :---: | :--- | :---: | :--- |
| 0 | Perbaikan fondasi | S | Aplikasi aman dan bug terbukti hilang |
| 1 | Hak akses dan master data | L | Banyak pengguna dan perusahaan dapat bekerja dengan benar |
| 2 | Mesin stok dan jurnal | L | Setiap pergerakan stok langsung terjurnal |
| 3 | Pembelian | L | Dari PR sampai pembayaran vendor |
| 4 | Penjualan | L | Dari penawaran sampai uang diterima |
| 5 | Tutup buku, pajak, laporan | L | Satu bulan dapat ditutup di dalam sistem |
| 6 | Pilot dan go-live | M | Dipakai untuk operasional nyata |
| 7 | Pengembangan lanjutan | — | Dipilih menurut kebutuhan |

Fase 3 dan 4 dapat dikerjakan bersamaan setelah fase 2 lulus.

## Fase 0: Perbaikan fondasi

- [x] Perbaiki pemetaan `UOMID` dan tambahkan test halaman Produk serta Inventori (B1)
- [x] Tutup registrasi publik, sediakan perintah `user:create` (B5)
- [x] Ganti `float64` menjadi `numeric.Decimal` pada stok (R3)
- [ ] Ganti `float64` pada produk, pelanggan, pembelian, penjualan, dan keuangan (R3)
- [x] Perbaiki pencatatan stok manual (B2, B3, B4, R1, R2)
- [ ] Tingkatkan framework secara bertahap mengikuti `docs/upgrade.md` (R10)
- [ ] Pasang CI: `go vet`, `go test`, `types:check`, `check`, dan `build` (R11)
- [x] Tetapkan perusahaan contoh dan batas regulasi di [keputusan.md](keputusan.md#pertanyaan-terbuka)

**Lulus jika:** semua halaman yang ada terbuka tanpa error, CI hijau, dan orang luar tidak dapat mendaftar.

## Fase 1: Hak akses dan master data

- [ ] Perusahaan dan cabang aktif dari pengguna, menggantikan `DEFAULT`
- [ ] Policy untuk setiap aksi, dan bagikan izin ke frontend
- [ ] Halaman pengguna, peran, perusahaan, dan cabang
- [ ] Jejak audit dan nomor dokumen
- [ ] Mesin persetujuan bertingkat
- [ ] Ubah dan nonaktifkan master data, dengan halaman, pencarian, dan filter
- [ ] Konversi satuan, termin, rekening bank mitra, dan data pajak mitra
- [ ] Komponen bersama: tabel, input uang, input baris barang, badge status, dialog konfirmasi
- [ ] Impor Excel atau CSV untuk master data

**Lulus jika:** test membuktikan akses lintas perusahaan ditolak untuk setiap handler, dan data produk contoh dapat diimpor.

## Fase 2: Mesin stok dan jurnal

- [ ] Bagan akun lengkap, periode akuntansi, dan pemetaan akun
- [ ] Layanan posting jurnal: seimbang, idempoten, dan dapat dibalik
- [x] Layanan posting stok: terkunci, rata-rata bergerak, tidak pernah minus (`actions/inventory.go`)
- [ ] Hubungkan posting stok dengan jurnal dalam satu transaksi
- [ ] Aturan pajak dengan tanggal berlaku
- [ ] Penyesuaian, transfer dua langkah, dan opname
- [ ] Kartu stok, laporan nilai stok, dan pencocokan harian

**Lulus jika:** ratusan pengeluaran stok paralel menghasilkan saldo tepat, nilai stok sama dengan akun Persediaan, dan setiap baris [tabel jurnal](aturan-bisnis.md#4-jurnal-otomatis) punya test.

## Fase 3: Pembelian

- [ ] PR, persetujuan, dan PO dengan revisi
- [ ] GRN parsial dan toleransi
- [ ] Tagihan vendor, pencocokan tiga arah, PPN Masukan, dan tagihan jasa
- [ ] Pembayaran dengan alokasi, uang muka, retur, dan nota debit

**Lulus jika:** alur parsial (dua GRN, dua tagihan, satu pembayaran) berakhir dengan GRNI dan Utang Usaha nol.

## Fase 4: Penjualan

- [ ] Penawaran, SO, reservasi stok, dan limit kredit
- [ ] DO parsial, faktur, PPN Keluaran, dan cetak PDF
- [ ] Penerimaan dengan alokasi, uang muka, retur, dan nota kredit
- [ ] Daftar harga dan persetujuan diskon

**Lulus jika:** [contoh lengkap](aturan-bisnis.md#5-contoh-lengkap-untuk-uji-penerimaan) menghasilkan angka yang sama persis.

## Fase 5: Tutup buku, pajak, dan laporan

- [ ] Kas, bank, impor mutasi, dan rekonsiliasi
- [ ] Laporan keuangan dengan penelusuran sampai dokumen asal
- [ ] Umur piutang dan utang
- [ ] Ekspor XML faktur Coretax dan pencatatan PPh
- [ ] Tutup bulan dan tutup tahun
- [ ] Ekspor Excel dan PDF, serta dashboard dengan data nyata

**Lulus jika:** satu bulan data contoh dapat ditutup di dalam sistem, dan file XML sesuai template resmi DJP.

## Fase 6: Pilot dan go-live

Fase ini hanya dikerjakan jika sudah ada pengguna nyata. Untuk project pribadi, cukup keamanan, backup, dan data demo.

**Persiapan**

- [ ] 2FA, tinjauan keamanan, dan uji beban sesuai volume nyata
- [ ] Backup, PITR, dan uji pemulihan
- [ ] Prosedur kebocoran data pribadi
- [ ] UAT per peran dengan skenario nyata, termasuk retur dan pembatalan
- [ ] Panduan singkat per peran dan pelatihan
- [ ] Minimal dua kali latihan migrasi penuh

**Data yang dipindahkan:** master data aktif, saldo awal akun, tagihan dan faktur terbuka, stok per gudang beserta nilainya, serta PO dan SO yang belum selesai. Riwayat lama tetap di sistem lama sebagai arsip.

**Urutan peralihan**

1. Hentikan input di sistem lama pada akhir bulan.
2. Lakukan opname fisik.
3. Impor master data, lalu saldo awal, lalu dokumen terbuka.
4. Cocokkan neraca saldo, piutang, utang, dan nilai stok dengan sistem lama.
5. Minta persetujuan tertulis dari penanggung jawab keuangan.
6. Buka akses pengguna. Jika pencocokan gagal, kembali ke sistem lama.

**Pendampingan:** periksa pencocokan setiap hari, catat semua masalah, dan jalankan tutup buku pertama secara paralel dengan cara lama.

**Lulus jika:** tutup buku pertama selesai tanpa selisih yang tidak dapat dijelaskan.

## Fase 7: Pengembangan lanjutan

Pilih berdasarkan manfaat bagi pengguna, satu per satu: batch dan kedaluwarsa, biaya tambahan pembelian, saran pemesanan ulang, aset tetap, POS dan marketplace, integrasi PJAP, multi mata uang, CRM, anggaran, manufaktur, HR dan payroll, serta konsolidasi.

## Definisi selesai untuk setiap fitur

1. Aturan bisnis tertulis di `aturan-bisnis.md`.
2. Hak akses diperiksa di server dan dites, termasuk penolakannya.
3. Uang dan jumlah memakai `numeric.Decimal`.
4. Perubahan penting tercatat di jejak audit.
5. Test mencakup jalur normal, input salah, pengiriman ganda, dan perusahaan lain.
6. Halaman punya tampilan kosong, memuat, dan gagal.
7. `go vet`, `go test`, `types:check`, `check`, dan `build` lulus.

## Strategi pengujian

| Jenis | Yang diuji |
| :--- | :--- |
| Unit | Rata-rata bergerak, pajak, pembulatan, alokasi pembayaran |
| Fitur | Setiap handler, hak akses, dan perubahan status |
| Konkurensi | Pengeluaran stok paralel, nomor dokumen, posting ganda |
| Invarian | Debit sama dengan kredit dan semua pencocokan harian |
| Menyeluruh | Siklus beli sampai bayar dan jual sampai terima uang |
| UAT | Skenario nyata oleh pengguna setiap peran |

Test konkurensi memerlukan beberapa koneksi database sungguhan. Test bawaan berjalan di dalam satu transaksi, jadi siapkan pengaturan khusus.
