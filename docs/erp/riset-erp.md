# Riset Kebutuhan ERP

Tanggal riset: 2026-12-23. Riset memakai pencarian web, kode repo ini, dan dokumentasi framework yang terpasang.

**Cara membaca:** sebagian besar sumber regulasi adalah media pajak, firma hukum, dan blog penyedia jasa. Naskah resminya belum dibaca langsung. Bagian bertanda ⚠️ harus dipastikan ke sumber resmi atau konsultan sebelum dipakai perusahaan nyata.

**Untuk project pribadi ini**, hanya aturan yang jelas dan didukung beberapa sumber yang dikerjakan. Daftarnya ada di [keputusan K-07](keputusan.md#k-07-hanya-regulasi-yang-jelas-yang-dikerjakan-disetujui).

## 1. Kesimpulan

1. **Inti ERP adalah transaksi yang terhubung ke buku besar**, bukan banyaknya halaman input. Beli, simpan, jual, dan bukukan harus utuh lebih dulu.
2. **Mesin stok dan jurnal dibangun sebelum layar pembelian dan penjualan**, karena keduanya bergantung pada mesin itu.
3. **Data dan orang adalah risiko besar.** Sumber implementasi berulang kali menyebut data kotor, ruang lingkup berubah, dan jadwal tidak realistis sebagai penyebab kegagalan.
4. **Tiga kewajiban Indonesia memengaruhi desain sejak awal:** Coretax, penyimpanan pembukuan 10 tahun, dan pelindungan data pribadi.

## 2. Peta modul ERP

| Modul | Fungsi | Bergantung pada | Rilis 1 |
| :--- | :--- | :--- | :---: |
| Fondasi | Perusahaan, hak akses, persetujuan, audit | — | Ya |
| Master data | Produk, vendor, pelanggan, gudang | Fondasi | Ya |
| Buku besar | Akun, jurnal, periode | Fondasi | Ya |
| Stok | Kartu stok, nilai, transfer, opname | Master data, buku besar | Ya |
| Pembelian | Dari PR sampai bayar | Stok, buku besar | Ya |
| Penjualan | Dari penawaran sampai terima uang | Stok, buku besar | Ya |
| Kas dan bank | Pembayaran, rekonsiliasi | Buku besar | Ya |
| Pajak | PPN, PPh, ekspor Coretax | Pembelian, penjualan | Ya |
| Laporan | Keuangan dan operasional | Semua di atas | Ya |
| Aset tetap | Penyusutan, pelepasan | Buku besar | Nanti |
| CRM | Prospek dan peluang | Penjualan | Nanti |
| POS dan marketplace | Penjualan ritel dan online | Penjualan, stok | Nanti |
| HR dan payroll | Karyawan, absensi, gaji | Buku besar, pajak | Nanti |
| Manufaktur | BOM, perintah produksi, biaya | Stok, buku besar | Nanti |
| Proyek dan jasa | Biaya dan penagihan proyek | Buku besar | Nanti |

## 3. Siklus bisnis utama

| Siklus | Langkah | Titik kontrol |
| :--- | :--- | :--- |
| Procure to pay | PR → PO → terima → tagihan → bayar | Persetujuan, pencocokan tiga arah |
| Order to cash | Penawaran → SO → kirim → faktur → terima uang | Limit kredit, diskon, stok tersedia |
| Stok | Masuk → simpan → pindah → hitung → keluar | Tidak boleh minus, opname |
| Record to report | Jurnal → rekonsiliasi → tutup buku → laporan | Kunci periode, akun kontrol |

**GRNI.** Pada sistem perpetual, barang dicatat saat diterima walaupun tagihan belum datang. Kewajibannya ditampung di akun Barang Diterima Belum Ditagih. Akun ini belum ada di seed repo, padahal wajib untuk alur PO, GRN, dan tagihan.

## 4. Regulasi Indonesia

### 4.1 PPN dan faktur pajak ⚠️

| Temuan | Dampak ke sistem |
| :--- | :--- |
| Barang dan jasa non-mewah: 12% × DPP nilai lain 11/12, dengan kode transaksi 04. Barang mewah 12% penuh. | Harga, DPP, dan tarif harus kolom terpisah |
| Tidak ditemukan perubahan tarif untuk 2026, tetapi ketiadaan hasil bukan kepastian | Tarif sebagai data bertanggal |
| Coretax menerima impor faktur keluaran dalam XML | Buat ekspor XML dari faktur |
| Batas unggah e-Faktur tanggal 20 bulan berikutnya (PER-11/PJ/2025) | Pengingat dan daftar faktur belum diunggah |
| Nomor seri diberikan otomatis saat unggah | Simpan nomor setelah Coretax menyetujui |
| Integrasi langsung melalui PJAP. Status aturan host-to-host berbeda antar sumber | Rilis 1 memakai XML, PJAP menyusul |

### 4.2 PPh potong pungut ⚠️

- Sewa harta selain tanah dan bangunan: PPh 23 sebesar 2%.
- Sewa tanah dan bangunan: PPh Final Pasal 4 ayat (2) sebesar 10%.
- Keduanya memakai bukti potong unifikasi di Coretax. Penyetoran paling lambat tanggal 10 dan pelaporan paling lambat tanggal 20 bulan berikutnya.

### 4.3 Standar akuntansi

- SAK EP menggantikan SAK ETAP mulai 1 Januari 2025. SAK EMKM tersedia untuk usaha mikro, kecil, dan menengah yang memenuhi syarat.
- FIFO dan rata-rata tertimbang diperbolehkan, sedangkan LIFO tidak. ⚠️ Didukung sumber sekunder, bukan naskah SAK EP.
- Persediaan perlu diturunkan nilainya jika nilai realisasi neto lebih rendah dari biaya. Rilis 1 menanganinya dengan jurnal manual.

### 4.4 Penyimpanan pembukuan

UU KUP Pasal 28 ayat (11) mewajibkan buku, catatan, dan dokumen disimpan 10 tahun di Indonesia, termasuk hasil pengolahan data elektronik.

**Dampak:** tidak ada penghapusan permanen transaksi, pilih server dan backup di Indonesia, dan sediakan arsip yang tetap terbaca. ⚠️ Pastikan apakah salinan di luar negeri diperbolehkan.

### 4.5 Pelindungan data pribadi ⚠️

PP 33/2026, aturan pelaksana UU PDP, dilaporkan diundangkan 16 Juli 2026 dan **berlaku mulai 16 Januari 2027**. Isinya antara lain notifikasi kebocoran 3×24 jam, penilaian dampak, dan petugas pelindungan data untuk kriteria tertentu. Lembaga pengawasnya dilaporkan belum terbentuk.

**Dampak:** catat data pribadi yang disimpan, batasi aksesnya, siapkan prosedur kebocoran, dan samarkan data pribadi di log. Jejak audit yang tidak boleh diubah dan permintaan hapus data perlu dirancang bersama.

### 4.6 Payroll, jika nanti dibangun ⚠️

PPh 21 memakai tarif efektif rata-rata Januari sampai November dan perhitungan ulang di Desember. Iuran BPJS punya batas upah yang berubah, misalnya Jaminan Pensiun dilaporkan naik menjadi Rp11.086.300 sejak Maret 2026.

Aturannya sering berubah dan salah hitung langsung merugikan karyawan. Pertimbangkan integrasi dengan aplikasi payroll yang sudah ada.

## 5. Pelajaran dari ERP lain

| Topik | Temuan | Keputusan kita |
| :--- | :--- | :--- |
| Nilai stok | ERPNext dan Odoo mendukung rata-rata dan FIFO | Mulai dari rata-rata bergerak |
| Stok minus | ERPNext menyarankan opsi stok minus dimatikan | Dilarang di database dan kode |
| Tanggal mundur | ERPNext menghitung ulang seluruh entri setelahnya | Tidak dihitung ulang di rilis 1 |
| Toleransi pencocokan | Sebaiknya per kategori, bukan satu angka global | Dapat dikonfigurasi |
| Pemisahan tugas | Hak menumpuk seiring waktu | Laporan tinjauan hak akses berkala |

## 6. Praktik implementasi

1. Tetapkan tujuan, pemilik keputusan, dan batas ruang lingkup.
2. Petakan proses nyata bersama pengguna, termasuk pengecualiannya.
3. Bersihkan data lebih awal. Pindahkan hanya yang diperlukan.
4. Uji bertahap: unit, integrasi, lalu UAT oleh pengguna.
5. Latih peralihan sistem secara penuh minimal sekali sebelum go-live.
6. Cocokkan neraca saldo lama dan baru sebelum transaksi pertama.
7. Dampingi pengguna sampai tutup buku pertama selesai.

Sumber berbeda pendapat soal menjalankan dua sistem bersamaan. Saran untuk proyek ini: go-live di awal bulan, lalu tutup satu bulan secara paralel.

## 7. Kemampuan framework

Diperiksa dari dokumentasi `go.laravel.com` v0.2.0 yang terpasang.

| Kebutuhan ERP | Tersedia | Catatan |
| :--- | :---: | :--- |
| Transaksi dan coba ulang deadlock | Ya | `db.Transaction`, `db.TransactionWithAttempts` |
| Kunci baris | Ya | `LockForUpdate` |
| Desimal eksak | Ya | `numeric.Decimal`, dikirim ke frontend sebagai string |
| `CHECK` di database | Ya | `table.Check` |
| Hak akses | Ya | Policy dengan `auth.Ability` |
| Persetujuan yang berjalan berhari-hari | Ya | Workflow |
| Antrean setelah commit | Ya | Job dari dalam transaksi menunggu commit |
| Jadwal, email, notifikasi, file | Ya | |
| 2FA siap pakai | Tidak ditemukan | Perlu dibangun atau memakai library |
| Pembuat Excel dan PDF | Tidak ditemukan | Perlu memilih library Go |

Framework ini masih beta dan versi sebelum 1.0 dapat mengubah API. Repo memakai v0.2.0, sedangkan v0.5.0 sudah tersedia. Satu media melaporkan rilis stabil ditargetkan 4 Januari, tetapi itu target, bukan kepastian.

## 8. Sumber

**Pajak**
- [DDTC: PPN 12% dengan DPP 11/12](https://news.ddtc.co.id/berita/nasional/1808011/ppn-12-dihitung-dengan-dpp-1112-faktur-pajaknya-sudah-via-coretax)
- [Ortax: faktur DPP nilai lain di Coretax](https://ortax.org/membuat-faktur-pajak-dpp-nilai-lain-pada-aplikasi-coretax)
- [DJP: langkah impor XML](https://pajak.go.id/id/coretaxpedia/step-by-step-xml)
- [DDTC: batas unggah e-Faktur tanggal 20](https://news.ddtc.co.id/berita/nasional/1811050/per-11pj2025-terbit-batas-upload-e-faktur-diundur-jadi-tanggal-20)
- [Sipajak: jalur integrasi Coretax](https://www.sipajak.com/post/integrasi-faktur-coretax-manual-pjap-host-to-host)
- [DDTC: bukti potong sewa harta](https://news.ddtc.co.id/literasi/tips-trik/1820279/cara-buat-bukti-potong-atas-sewa-harta-di-coretax-djp)
- [DJP: PPh final sewa tanah dan bangunan](https://pajak.go.id/id/coretaxpedia/pph-final-sewa-tanah-dan-bangunan)
- [DDTC: penyimpanan dokumen 10 tahun](https://news.ddtc.co.id/berita/nasional/1805429/alasan-dokumen-dasar-pembukuan-wajib-disimpan-selama-10-tahun)
- [DJP: naskah UU KUP](https://www.pajak.go.id/sites/default/files/2021-11/SDSN%20UU%20KUP%20stdtd%20UU%20HPP.pdf)

**Akuntansi**
- [Rödl: SAK EP](https://www.roedl.com/insights/newsflash-asean/2025_02/indonesia-new-financial-accounting-standard-private-entities)
- [KPMG: SAK Indonesia, Oktober 2026](https://assets.kpmg.com/content/dam/kpmgsites/id/pdf/2026/10/sak-indonesia-oct-2026.pdf)
- [DDTC: mengapa LIFO tidak dipakai](https://news.ddtc.co.id/berita/nasional/1805509/mengapa-pencatatan-persediaan-metode-lifo-tidak-lagi-dipakai)

**Data pribadi dan payroll**
- [Hukumonline: PP 33/2026](https://pro.hukumonline.com/a/lt6a97c3fe4527c/pemerintah-akhirnya-terbitkan-kerangka-implementasi-pelindungan-data-pribadi--berlaku-mulai-16-januari-2027)
- [SIP Law Firm: kewajiban korporasi](https://siplawfirm.id/resources/pp-33-2026-pelindungan-data-pribadi-kewajiban-korporasi)
- [Payrollbozz: iuran BPJS 2026](https://www.payrollbozz.com/artikel/cara-menghitung-iuran-bpjs-karyawan/)

**Praktik ERP**
- [ERPNext: penilaian persediaan](https://docs.frappe.io/erpnext/stock/setup/inventory-valuation)
- [Odoo: penilaian persediaan](https://www.odoo.com/documentation/19.0/applications/finance/accounting/get_started/inventory_valuation.html)
- [Infor: rekonsiliasi GRNI](https://docs.infor.com/ln/10.5.1/en-us/lnolh/help/tf/integrations/400036.html)
- [Oracle: pemisahan tugas procure to pay](https://blogs.oracle.com/erp-ace/post/how-to-secure-data-access-to-procure-to-pay-transactions-in-oracle-cloud-erp)
- [NetSuite: fase implementasi](https://www.netsuite.com/portal/resource/articles/erp/erp-implementation-phases.shtml)
- [Umbrex: peralihan dan stabilisasi](https://umbrex.com/resources/finance-erp-playbook/cutover-go-live-hypercare-and-stabilization/)

**Framework**
- [Laravel for Go: panduan upgrade](https://laravel.com/go/docs/upgrading)
- [Tech Insider: status beta dan target rilis stabil](https://tech-insider.org/laravel-go-beta-v0-4-0-14-days-pre-1-0-breaking-changes/)
