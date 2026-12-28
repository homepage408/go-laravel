# Panduan Pakai

## Menyiapkan perusahaan

Masuk sebagai Super Admin. Dasbor menampilkan langkah yang belum selesai.

1. **Pengaturan → Perusahaan**: nama, alamat, NPWP 16 angka, dan status PKP. Batas diskon dan toleransi harga juga di sini.
2. **Pengaturan → Cabang** (jika ada) dan **Data → Gudang**.
3. **Pengaturan → Pengguna**: beri peran. Peran dapat dibatasi ke satu cabang.
4. Staf Pembelian mengisi **Produk** dan **Vendor**, Staf Penjualan mengisi **Pelanggan**. Ketiganya dapat diimpor dari Excel.
5. **Stok awal** dicatat oleh Staf Keuangan lewat **Stok → Penyesuaian Stok**, jenis stok awal, dengan harga pokoknya. Untuk banyak barang, tekan **Impor stok awal** di halaman yang sama.
6. Akuntan mencatat saldo awal kas, piutang, utang, dan modal lewat **Jurnal Umum**.

## Peran

Satu orang boleh punya beberapa peran. Jika gabungannya berisiko, misalnya mencatat tagihan sekaligus menyetujui pembayarannya, aplikasi memperingatkan dan mencatat keputusan Anda di jejak audit. Untuk usaha satu orang ini wajar.

Pembuat dokumen tidak bisa menyetujui dokumennya sendiri. **Jadi perlu sedikitnya dua akun** agar pembelian dan pembayaran bisa berjalan. Batas nilai dan siapa yang menyetujui diatur di **Aturan persetujuan**. Saat penyetuju cuti, pakai **Delegasi persetujuan**.

## Pembelian

Permintaan (opsional) → Pesanan → disetujui → **Penerimaan barang** → **Tagihan vendor** → **Pembayaran** → disetujui.

- Buka dokumennya, lalu tekan tombol langkah berikutnya. Baris dan sisanya terisi sendiri.
- Barang boleh datang bertahap. Pesanan berstatus *Sebagian* sampai lengkap.
- Tagihan yang harganya menyimpang dari pesanan ditahan sampai disetujui.
- Biaya tanpa barang, seperti listrik atau jasa, memakai **Tagihan Biaya**.
- Rekening vendor baru harus disetujui orang lain sebelum dapat dipilih.

## Penjualan

Penawaran (opsional) → Pesanan → **Pengiriman** → **Faktur** → **Penerimaan uang**.

- Pesanan memesan stok yang tersedia. Kekurangannya dapat dikirim setelah barang datang.
- Pesanan tertahan jika diskonnya melewati batas, limit kredit terlampaui, atau ada tagihan yang lewat jatuh tempo.
- Barang kembali dicatat dengan **Retur Penjualan**. Hasilnya nota yang mengurangi tagihan berikutnya atau dikembalikan uangnya.

## Salah input

Dokumen yang sudah diposting tidak bisa diubah atau dihapus. Tekan **Balik**, isi alasannya, lalu buat yang benar. Jurnal pembaliknya dibuat otomatis.

## Stok opname

Buat **Stok Opname**, pilih gudang, dan simpan draf. Jumlah di sistem dibekukan saat itu. Isi hasil hitungan, lalu ajukan. Selisihnya diposting setelah disetujui.

## Bank

Di **Rekonsiliasi bank**, unggah mutasi dalam CSV atau Excel dengan kolom Tanggal, Keterangan, dan Jumlah (atau Debit dan Kredit). Yang pasangannya jelas dicocokkan otomatis. Untuk biaya admin atau bunga, pilih barisnya lalu buat jurnal.

## Faktur pajak dan Coretax

**Keuangan → Faktur pajak** memeriksa kelengkapan faktur satu bulan dan membuat file XML untuk diimpor di Coretax. Setelah nomor faktur terbit, catat di dokumen fakturnya.

> **Uji satu faktur dulu.** Susunan file mengikuti contoh XML resmi DJP (Faktur PK v1.4), tetapi belum pernah diunggah ke Coretax. Tiga hal belum terverifikasi: kode negara `IND` (diambil dari contoh itu), kode `B` untuk jasa, dan kode satuan `UM.0033` untuk satuan yang tidak punya kode. Cocokkan dengan daftar di templat Excel DJP terbaru. Kode satuan diubah di **Data → Satuan**.

Nota retur belum ikut diekspor. Buat langsung di Coretax.

## Tutup buku

Setiap awal bulan, Akuntan membuka **Tutup buku**:

1. **Mulai menutup** bulan lalu. Sejak itu hanya Akuntan yang dapat memposting ke bulan tersebut.
2. **Akrualkan yang belum difakturkan** jika ada barang terkirim tanpa faktur.
3. Selesaikan yang masih ditandai merah muda, lalu **Kunci bulan**.

Untuk Desember, tekan **Tutup tahun** sebelum menguncinya. Bulan yang terkunci dapat dibuka lagi dengan alasan yang tercatat.

## Keamanan akun

Setiap orang dapat memasang verifikasi dua langkah lewat tautan **Dua langkah** di bawah menu. Di halaman Perusahaan, verifikasi ini bisa diwajibkan untuk administrator, keuangan, dan penyetuju.
