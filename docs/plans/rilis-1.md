# Rencana: Rilis 1, Aplikasi Utuh

Status: `done` (disetujui 2026-12-29: "kerjakan sampai selesai jadi 1 aplikasi penuh, rekomendasi langsung diimplementasikan")

Mencakup [fase 1a](fase-1a-hak-akses.md) dan seluruh sisa fase 1 sampai 6 yang bertanda **W** di [PRD](../../prd.md).

## Cakupan

**Dikerjakan:** hak akses, perusahaan dan cabang, master data, nomor dokumen, persetujuan bertingkat, lampiran, impor, mesin stok dan jurnal, pembelian, penjualan, kas dan bank, pajak, laporan, tutup buku, ekspor, 2FA, data contoh, panduan pakai dan backup.

**Tidak dikerjakan (S atau N di PRD):** daftar harga, lokasi di dalam gudang, notifikasi email, batch dan FEFO, titik pesan ulang, biaya tambahan pembelian, aset tetap, anggaran, POS, PJAP, payroll.

## Keputusan desain

**Satu tabel dokumen.** Enam belas jenis dokumen (PR, PO, GRN, tagihan, pembayaran, dan seterusnya) memakai `documents` dan `document_lines`, dibedakan kolom `kind`. Alasannya: nomor, status, persetujuan, lampiran, audit, jurnal, cetak, dan halaman daftar berperilaku sama untuk semuanya. Kaitan antar dokumen cukup satu kolom, `source_line_id`, dan sisa yang belum diterima, dikirim, atau ditagih selalu dihitung dari dokumen turunannya.

Kekurangannya, banyak kolom yang kosong untuk jenis tertentu. Aturan per jenis dijaga di satu tempat di kode, ditambah `CHECK`, kunci unik, dan foreign key majemuk `(id, company_id)`. Tabel lama per dokumen dari Desember masih kosong dan dihapus oleh migrasi; migrasi menolak berjalan jika ternyata berisi data.

**Hak akses di rute.** Setiap rute menyebut izinnya lewat middleware, bukan policy per handler seperti di rencana 1a. Satu test membaca daftar rute dan gagal bila ada rute tanpa izin.

**Halaman digerakkan server.** Daftar, formulir, dan detail dokumen memakai tiga halaman React yang menerima definisi kolom dari server. Laporan yang sama dipakai untuk layar, Excel, dan PDF.

**Pengajuan memposting langsung** untuk dokumen tanpa persetujuan (GRN, DO, faktur, penerimaan uang). Untuk yang memerlukan persetujuan, persetujuan terakhir yang memposting.

## Langkah

1. Skema, peran dan izin, perusahaan aktif, perintah `user:grant`.
2. Mesin inti: nomor, periode, jurnal, stok, pajak, persetujuan, audit.
3. Dokumen stok, pembelian, penjualan, dan keuangan beserta contoh hitungan sebagai test.
4. Halaman dokumen, master data, impor, lampiran, dan cetak.
5. Laporan, kas dan bank, pajak, tutup buku, ekspor, rekonsiliasi harian.
6. Pengguna, audit, 2FA, data contoh, panduan.
7. Verifikasi: seluruh skenario penerimaan PRD bagian 7, PostgreSQL 16 dan 18, browser.

## Risiko

| Risiko | Penanganan |
| :--- | :--- |
| Pengguna lama tidak punya peran | Jalankan `user:grant` sekali setelah migrasi |
| Aturan jurnal salah | Contoh hitungan di aturan bisnis dan rekonsiliasi semua akun kontrol menjadi test |
| Kode satuan dan format Coretax berubah | Kode satuan adalah data, dan hasil ekspor harus dicoba di Coretax sebelum dipakai |

Pembatalan skema memakai migrasi baru, karena migrasi repo ini hanya maju.

## Hasil (2026-12-29)

Semua langkah selesai. Uji otomatis berjalan di PostgreSQL 16 dan 18. Uji serentak menemukan *deadlock* saat beberapa orang mengirim pesanan yang sama; penyebabnya diperbaiki dengan `FOR NO KEY UPDATE`.

Sisa yang diketahui:

- File Coretax belum pernah diunggah ke Coretax. Lihat [panduan](../panduan.md#faktur-pajak-dan-coretax).
- Nota retur belum ikut diekspor ke Coretax.
- Satu baris mutasi bank hanya dapat dicocokkan dengan satu baris jurnal.
- Uji beban dengan data besar belum dilakukan.
- Pemulihan folder lampiran belum dilatih.
