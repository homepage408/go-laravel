# Keputusan dan Pertanyaan Terbuka

## Keputusan arsitektur

Status **Usulan** berarti belum disetujui pemilik proyek.

### K-01. Modular monolith dalam satu binary Go (Usulan)

PRD v1 merancang Laravel PHP ditambah layanan Go, gRPC, dan Kafka. Repo ini memakai Laravel for Go, jadi pemisahan itu tidak memberi manfaat dan membuat stok serta jurnal sulit konsisten. Layanan baru dipisah hanya jika ada hambatan yang terukur.

### K-02. Jurnal diposting dalam transaksi yang sama (Usulan)

Rencana backend 2026-12-21 memposting jurnal lewat antrean. Usulan ini menggantinya. Semua data berada di satu database, sehingga satu transaksi menjamin stok dan buku besar selalu cocok, tanpa jeda dan tanpa job gagal yang harus dikejar. Antrean dipakai untuk email, ekspor, dan integrasi.

### K-03. Rata-rata bergerak lebih dulu (Usulan)

Hanya perlu satu nilai berjalan per produk dan gudang. FIFO memerlukan pelacakan lapisan biaya dan dapat ditambah nanti. Mengganti metode setelah go-live memerlukan persetujuan akuntan.

### K-04. Mesin stok dan jurnal mendahului pembelian (Usulan)

PRD v1 menempatkan akuntansi setelah pembelian dan penjualan. Akibatnya, transaksi yang sudah berjalan harus dijurnal belakangan. Urutan baru membuat setiap GRN dan DO langsung terjurnal sejak hari pertama.

### K-05. Ekspor XML Coretax lebih dulu, PJAP belakangan (Usulan)

XML adalah jalur resmi tanpa kontrak pihak ketiga. PJAP dipertimbangkan saat volume faktur membuat unggah manual tidak praktis.

### K-06. Kunci lalu tingkatkan versi framework di fase 0 (Usulan)

Kode masih sedikit, jadi biaya peningkatan paling rendah sekarang.

### K-07. Hanya regulasi yang jelas yang dikerjakan (Disetujui)

Diputuskan pemilik proyek pada 2026-12-23. Ini project pribadi tanpa klien, jadi tidak ada konsultan yang meninjau.

| Dikerjakan | Alasan |
| :--- | :--- |
| PPN 12% dengan DPP nilai lain 11/12, dan 12% penuh untuk barang mewah | Rumus dan contohnya konsisten di banyak sumber |
| Ekspor XML faktur keluaran Coretax | Template dan panduan disediakan DJP |
| PPh 23 atas sewa harta 2% dan PPh final sewa tanah atau bangunan 10% | Dijelaskan DJP dan DDTC |
| Penyimpanan dokumen 10 tahun | Tertulis di UU KUP |
| Rata-rata bergerak, tanpa LIFO | Konsisten di beberapa sumber |

| Ditunda | Alasan |
| :--- | :--- |
| Integrasi PJAP | Status aturannya berbeda antar sumber dan memerlukan kontrak |
| Payroll, PPh 21, dan BPJS | Aturannya banyak dan batas upahnya sering berubah |
| Kepatuhan penuh PP 33/2026 | Naskah resminya belum dibaca. Praktik keamanan dasarnya tetap diterapkan |

Sebelum dipakai perusahaan nyata, aturan jurnal dan pajak tetap harus ditinjau akuntan dan konsultan pajak.

### K-08. Satu tabel untuk semua dokumen (Disetujui)

Semua jenis dokumen memakai `documents` dan `document_lines`, menggantikan tabel per dokumen di [model data](model-data.md). Nomor, status, persetujuan, lampiran, dan jurnal jadi berperilaku sama. Kekurangannya, sebagian kolom kosong untuk jenis tertentu. Disetujui pemilik proyek pada 2026-12-29 lewat [rilis 1](../plans/rilis-1.md).

### K-09. Isi peran ditetapkan di kode (Disetujui)

Izin tiap peran ada di `access/roles.go`, bukan disusun lewat halaman, supaya dapat dites dan pemisahan tugas terjaga. Gabungan peran yang berisiko diperingatkan dan dicatat, tidak dilarang, karena usaha kecil sering tidak punya cukup orang. Disetujui 2026-12-29.

### K-10. Kode Coretax mengikuti contoh resmi (Disetujui)

Kode negara memakai `IND` seperti di contoh XML DJP v1.4, walau kode ISO untuk Indonesia adalah `IDN`. Harus dibuktikan dengan mengunggah satu faktur. Diputuskan 2026-12-29.

## Pertanyaan terbuka

Jawaban di bawah adalah asumsi untuk perusahaan contoh. Tinjau ulang semuanya jika nanti ada klien.

| No | Pertanyaan | Jawaban yang dipakai |
| :---: | :--- | :--- |
| 1 | Bidang usaha? | Dagang atau distribusi |
| 2 | Untuk satu grup atau dijual sebagai SaaS? | Satu grup perusahaan |
| 3 | Apakah PKP? | Ya |
| 4 | Ada kedaluwarsa atau nomor batch? | Tidak di rilis 1 |
| 5 | Volume data untuk uji beban? | Belum ditentukan, diputuskan di fase 5 |
| 6 | Batas nominal persetujuan? | Dapat diatur, dengan nilai contoh di seeder |
| 7 | Lokasi server? | Belum relevan selama berjalan lokal |

## Mencatat keputusan baru

Tambahkan nomor berikutnya dengan isi singkat: keputusan, alasan, pilihan yang ditolak, tanggal, dan siapa yang menyetujui. Keputusan lama tidak dihapus, cukup ditandai "Digantikan oleh K-xx".
