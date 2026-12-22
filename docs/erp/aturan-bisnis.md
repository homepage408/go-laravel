# Aturan Bisnis ERP

Dokumen ini menjadi acuan kode dan test. Untuk project pribadi, bagian jurnal dan pajak boleh langsung diimplementasikan. Sebelum dipakai perusahaan nyata, keduanya **harus ditinjau akuntan dan konsultan pajak**.

## 1. Aturan umum

1. Dokumen berstatus draf boleh diubah. Dokumen yang sudah diposting tidak boleh diubah atau dihapus.
2. Koreksi selalu memakai dokumen balik yang menunjuk ke dokumen asal.
3. Dokumen, pergerakan stok, dan jurnal disimpan dalam **satu transaksi database**.
4. Email, ekspor, dan integrasi berjalan di antrean setelah transaksi tersimpan.
5. Setiap perintah posting membawa kunci idempotensi yang tetap, misalnya `goods_receipt:125:post`. Kunci berbasis waktu tidak mencegah duplikasi.
6. Nomor dokumen diberikan saat dokumen diajukan. Dokumen batal tetap memegang nomornya.

## 2. Status dokumen

| Dokumen | Alur status |
| :--- | :--- |
| PR | draf → diajukan → disetujui / ditolak → sebagian dipesan → selesai |
| PO | draf → diajukan → disetujui / ditolak → sebagian diterima → diterima penuh → ditutup |
| GRN | draf → diposting → dibalik |
| Tagihan vendor | draf → dicocokkan / tertahan → diposting → sebagian dibayar → lunas |
| Penawaran | draf → dikirim → diterima / ditolak / kedaluwarsa |
| SO | draf → diajukan → tertahan kredit / dikonfirmasi → sebagian dikirim → dikirim penuh → ditutup |
| DO | draf → disiapkan → diposting → dibalik |
| Faktur | draf → diposting → sebagian dibayar → lunas |
| Pembayaran | draf → diajukan → disetujui → diposting → dibalik |
| Transfer stok | draf → dikirim → sebagian diterima → diterima |
| Opname | draf → penghitungan → ditinjau → disetujui → diposting |

- PO dan SO hanya dapat dibatalkan untuk sisa yang belum diterima atau dikirim.
- Mengubah PO yang sudah disetujui membuat revisi baru dan mengulang persetujuan.
- "Lewat jatuh tempo" dihitung dari tanggal, bukan disimpan sebagai status.

## 3. Stok

**Rata-rata bergerak**

```text
Barang masuk:  nilai_baru = nilai_lama + (qty_masuk × harga_masuk)
               rata_rata  = nilai_baru / qty_baru
Barang keluar: nilai_keluar = qty_keluar × rata_rata saat itu
               rata_rata tidak berubah
Stok habis:    sisa nilai pembulatan ikut dikeluarkan sampai nilai = 0
```

Contoh: masuk 10 @ Rp100, lalu masuk 10 @ Rp200. Nilainya Rp3.000 untuk 20 unit, jadi rata-ratanya Rp150.

**Ketersediaan:** `tersedia = fisik − dipesan`. Konfirmasi SO menambah "dipesan". Posting DO mengurangi "fisik" dan "dipesan" sekaligus.

**Urutan saat posting stok**

1. Mulai transaksi, lalu catat kunci idempotensi. Jika kunci sudah ada, kembalikan hasil lama.
2. Pastikan baris saldo ada, lalu kunci dengan `SELECT ... FOR UPDATE`.
3. Untuk banyak baris, kunci selalu dengan urutan produk lalu gudang agar tidak deadlock.
4. Periksa jumlah, hitung nilai, tulis kartu stok, perbarui saldo, dan tulis jurnal.
5. Tandai dokumen sebagai diposting, lalu simpan.

**Tanggal mundur:** boleh selama periodenya terbuka, tetapi nilai dihitung menurut urutan posting. Riwayat nilai tidak dihitung ulang. ERPNext memilih menghitung ulang seluruh entri setelahnya, yang lebih akurat tetapi berat dan rumit.

**Transfer:** nilai barang berpindah tanpa laba atau rugi. Selama perjalanan, barang berada di gudang transit.

## 4. Jurnal otomatis

| Kejadian | Debit | Kredit |
| :--- | :--- | :--- |
| Terima barang (GRN) | Persediaan | Barang Diterima Belum Ditagih (GRNI) |
| Tagihan vendor atas GRN | GRNI, PPN Masukan | Utang Usaha |
| Selisih harga tagihan dan PO | Selisih Harga Pembelian (jika lebih mahal) | Selisih Harga Pembelian (jika lebih murah) |
| Tagihan jasa | Beban, PPN Masukan | Utang Usaha, Utang PPh (yang dipotong) |
| Uang muka ke vendor | Uang Muka Pembelian, PPN Masukan | Bank |
| Bayar vendor | Utang Usaha | Bank |
| Retur beli, sebelum ditagih | GRNI | Persediaan |
| Retur beli, sesudah ditagih | Utang Usaha | Persediaan, PPN Masukan |
| Kirim barang (DO) | Harga Pokok Penjualan | Persediaan |
| Faktur pelanggan | Piutang Usaha | Penjualan, PPN Keluaran |
| Uang muka pelanggan | Bank | Uang Muka Pelanggan, PPN Keluaran |
| Terima pembayaran | Bank, PPh Dibayar di Muka (jika dipotong) | Piutang Usaha |
| Nota kredit | Retur Penjualan, PPN Keluaran | Piutang Usaha |
| Barang retur kembali ke stok | Persediaan | Harga Pokok Penjualan |
| Kirim transfer | Persediaan Dalam Perjalanan | Persediaan gudang asal |
| Terima transfer | Persediaan gudang tujuan | Persediaan Dalam Perjalanan |
| Opname kurang | Selisih Persediaan | Persediaan |
| Opname lebih | Persediaan | Selisih Persediaan |

**Catatan penting**

- **DO dan faktur beda bulan:** HPP dan penjualan harus jatuh di periode yang sama. Buat faktur saat DO diposting. Jika belum bisa, buat jurnal akrual piutang belum ditagih di akhir bulan.
- **Retur beli:** persediaan keluar dengan nilai rata-rata. Selisihnya terhadap harga beli masuk ke Selisih Harga Pembelian.
- **Retur jual:** barang masuk kembali dengan HPP pada DO asal, bukan rata-rata hari ini.
- **Selisih harga beli:** jika nilainya material, akuntan perlu membaginya antara persediaan yang tersisa dan HPP di akhir periode.
- **Waktu pengakuan PPh potongan** dapat berbeda menurut jenis transaksi dan waktu pembayaran. Di project ini, potongan diakui saat tagihan diposting.
- **Perusahaan non-PKP:** PPN pembelian menjadi bagian biaya, bukan PPN Masukan.

## 5. Contoh lengkap untuk uji penerimaan

Saldo awal nol. Barang non-mewah, harga belum termasuk PPN. Memakai DPP nilai lain 11/12 dan tarif 12%.

| Langkah | Jurnal | Debit | Kredit |
| :--- | :--- | ---: | ---: |
| Terima 100 @ Rp10.000 | Persediaan | 1.000.000 | |
| | GRNI | | 1.000.000 |
| Tagihan vendor | GRNI | 1.000.000 | |
| | PPN Masukan | 110.000 | |
| | Utang Usaha | | 1.110.000 |
| Bayar vendor | Utang Usaha | 1.110.000 | |
| | Bank | | 1.110.000 |
| Kirim 40 unit | HPP | 400.000 | |
| | Persediaan | | 400.000 |
| Faktur 40 @ Rp15.000 | Piutang Usaha | 666.000 | |
| | Penjualan | | 600.000 |
| | PPN Keluaran | | 66.000 |
| Terima pembayaran | Bank | 666.000 | |
| | Piutang Usaha | | 666.000 |

**Saldo akhir**

| Akun | Saldo |
| :--- | ---: |
| Bank | −444.000 |
| Persediaan (60 unit) | 600.000 |
| PPN Masukan | 110.000 |
| **Total aset** | **266.000** |
| PPN Keluaran | 66.000 |
| Laba berjalan (600.000 − 400.000) | 200.000 |
| **Total kewajiban dan ekuitas** | **266.000** |

GRNI, Utang Usaha, dan Piutang Usaha harus kembali nol. Bank minus hanya karena contoh ini tanpa modal awal.

## 6. Pajak

- PPN barang non-mewah: `DPP nilai lain = harga × 11/12`, lalu `PPN = 12% × DPP nilai lain`. Beban efektifnya 11%.
- Barang mewah: 12% dari harga penuh.
- Simpan harga, DPP, tarif, nominal, dan versi aturan pada setiap baris dokumen. Dokumen lama tidak berubah saat tarif diganti.
- Hitung dengan presisi penuh, bulatkan sesuai aturan faktur pajak, dan simpan selisih pembulatan secara eksplisit.
- Tarif, kode transaksi, dan jenis PPh disimpan sebagai data dengan tanggal mulai dan tanggal akhir.

Contoh: harga Rp10.000.000 menghasilkan DPP nilai lain Rp9.166.667 dan PPN Rp1.100.000.

## 7. Pemisahan tugas

Satu orang tidak boleh memegang kedua tugas pada baris yang sama.

| Tugas A | Tugas B | Risiko |
| :--- | :--- | :--- |
| Mengubah vendor atau rekeningnya | Menyetujui pembayaran | Pembayaran ke vendor fiktif |
| Membuat PO | Menyetujui PO yang sama | Pembelian tanpa kontrol |
| Membuat PO | Menerima barang | Barang fiktif |
| Mencatat tagihan | Menyetujui pembayaran | Tagihan fiktif |
| Mengubah limit kredit | Membuat SO | Piutang tak tertagih |
| Membuat nota kredit | Mencatat penerimaan uang | Penggelapan pembayaran |
| Menghitung opname | Menyetujui selisih | Menutupi kehilangan |
| Membuat jurnal manual | Menyetujui jurnal yang sama | Manipulasi laporan |
| Mengatur hak akses | Menyetujui transaksi | Memberi hak kepada diri sendiri |

Perusahaan kecil mungkin tidak punya cukup orang. Dalam hal itu, izinkan pengecualian yang tercatat dan ditinjau manajemen setiap bulan.

## 8. Pencocokan tiga arah

| Pemeriksaan | Aturan awal |
| :--- | :--- |
| Jumlah ditagih | Tidak boleh melebihi jumlah diterima dikurangi yang sudah ditagih |
| Harga | Selisih maksimal 1% **dan** maksimal Rp100.000 per baris |
| Pajak | Harus sama dengan hasil hitung, dengan toleransi pembulatan |
| Nomor tagihan | Unik per vendor |

Angka toleransi ini usulan awal, bukan standar. Buat dapat diatur per kategori pembelian.

## 9. Pencocokan harian

Job harian memeriksa hal berikut dan mengirim peringatan jika ada selisih:

1. Jumlah kartu stok = saldo stok, per produk dan gudang.
2. Nilai stok = saldo akun Persediaan.
3. Total tagihan vendor terbuka = saldo Utang Usaha.
4. Total faktur terbuka = saldo Piutang Usaha.
5. Nilai GRN belum ditagih = saldo GRNI.
6. Total debit = total kredit, per jurnal dan per perusahaan.

## 10. Tutup bulan

1. Posting semua GRN, DO, tagihan, dan faktur bulan itu.
2. Selesaikan rekonsiliasi bank.
3. Tinjau GRNI yang sudah lama terbuka.
4. Posting akrual, penyusutan, dan selisih opname.
5. Pastikan semua pencocokan pada bagian 9 bernilai nol.
6. Cocokkan PPN dengan data Coretax.
7. Tinjau neraca saldo, laba rugi, dan neraca.
8. Tutup sementara, lalu kunci setelah disetujui. Membuka kembali periode memerlukan alasan dan tercatat di jejak audit.
