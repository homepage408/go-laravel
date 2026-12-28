# Rencana: Desain Ulang UI

Status: `in progress` (disetujui 2026-12-29). Semua halaman sudah diubah secara lokal dan menunggu tinjauan pemilik repo (langkah 3) sebelum di-push

## Tujuan

Tampilan yang punya karakter sendiri, modern, dan nyaman untuk kerja data seharian, dengan motion yang sederhana dan elegan.

**Cakupan:** login, kerangka aplikasi, dashboard, produk, gudang, pelanggan, vendor, dan inventori.

**Di luar cakupan:** mode gelap, halaman fitur yang belum ada, dan halaman `Welcome`.

## Masalah tampilan sekarang

- Krem, abu hangat, dan heading serif dengan label kecil huruf besar adalah gaya yang sangat umum. Tidak ada yang menunjukkan bahwa ini aplikasi dagang dan gudang.
- Dashboard berisi angka nol tetap dan roadmap pengembang, bukan data.
- Setiap halaman menyalin sendiri tabel, input, tombol, dan format Rupiah.
- Hapus data memakai `window.confirm` bawaan browser.

## Arah: nota rangkap

Idenya diambil dari nota rangkap tiga yang dipakai toko dan distributor di Indonesia: lembar putih, merah muda, dan kuning, dengan tulisan biru karbon. ERP mengerjakan hal yang sama: satu transaksi, beberapa salinan yang harus cocok.

| Unsur | Keputusan |
| :--- | :--- |
| Latar | Putih dingin `#F6F8FA`, permukaan kerja putih, garis `#DCE2E8` |
| Teks | Tinta `#131B2A`, teks sekunder `#56627A` |
| Aksen | Biru karbon `#2438B8`, hanya untuk aksi utama, fokus, dan posisi aktif |
| Lembar | Merah muda `#F9D9E0` dan kuning `#FBEFA8`, hanya untuk makna: perlu perhatian dan baru berubah |
| Huruf | Satu keluarga, Archivo Variable (OFL). Lebar untuk judul, normal untuk isi, angka `tabular-nums`. Disimpan sendiri, tidak lagi dari CDN |
| Bentuk | Sudut kecil 4px, garis tipis, hampir tanpa bayangan. Tepi berlubang seperti nota hanya di panel form |
| Tata letak | Navigasi ringkas di kiri, tabel selebar layar kerja, judul dan aksi dalam satu baris |

**Elemen khas:** form tambah data terbuka sebagai lembar nota dari sisi kanan, dengan tepi lembar merah muda dan kuning terlihat di belakangnya. Tabel tetap terlihat. Hanya elemen ini yang dibuat menonjol.

## Motion

Setiap gerakan menjelaskan perubahan. Tidak ada animasi berulang atau elemen yang muncul saat scroll.

| Kejadian | Gerakan | Durasi |
| :--- | :--- | :---: |
| Buka form | Tiga lembar bergeser masuk, selisih 30 ms | 260 ms |
| Berhasil simpan | Panel menutup, baris baru berwarna kuning lalu memudar | 200 ms + 1,6 dtk |
| Pindah halaman | Isi berganti halus, penanda menu bergeser ke posisi baru | 180 ms |
| Tombol, baris, input | Perubahan warna atau garis fokus | 120 ms |

Memakai CSS dan opsi `viewTransition` dari Inertia yang sudah terpasang, tanpa library animasi. Browser yang tidak mendukungnya berpindah halaman seperti biasa. Hanya `transform` dan `opacity` yang digerakkan untuk posisi, dan `prefers-reduced-motion` mematikan pergerakan.

## Langkah

1. **Fondasi:** token warna dan huruf di `app.css`; komponen `Button`, `Field`, `MoneyInput`, `DataTable`, `SheetForm`, `DeleteButton`, dan satu modul format angka. Panel dan dialog memakai `<dialog>` bawaan.
   *Lulus jika:* fokus terkunci di panel, Escape menutup, dan fokus kembali ke tombol asal.
2. **Kerangka aplikasi dan login.** Menu yang belum ada fiturnya disembunyikan.
   *Lulus jika:* dapat dipakai penuh dengan keyboard dan pada lebar 320px.
3. **Inventori** sebagai halaman acuan. Tunjukkan hasilnya kepada pemilik repo sebelum lanjut.
   *Lulus jika:* perlindungan kirim ganda tetap bekerja dan pesan error tampil di samping input.
4. **Produk, gudang, pelanggan, vendor** dengan komponen yang sama, termasuk tampilan kosong dan gagal.
5. **Dashboard dengan data nyata:** nilai stok, produk yang stoknya habis, dan pergerakan terakhir, melalui `handlers/dashboard`.
   *Lulus jika:* test membuktikan angkanya cocok dengan ledger dan hanya milik perusahaan aktif.
6. **Pemeriksaan akhir:** kontras WCAG AA, keyboard, zoom 200%, lebar 320/768/1440, `prefers-reduced-motion`, serta tangkapan layar setiap halaman.

## Asumsi dan pertanyaan

- Teks antarmuka diganti ke Bahasa Indonesia, karena penggunanya perusahaan contoh di Indonesia. Disetujui 2026-12-29.
- Pencarian, filter, dan halaman tabel tetap di fase 1 karena memerlukan perubahan server.
- Dependensi baru hanya paket font Archivo. Dukungan sumbu lebar pada paketnya dicek di langkah 1.
- `StatusBadge` ditunda sampai ada dokumen berstatus (fase 3), karena belum ada halaman yang memakainya.

## Risiko

| Risiko | Penanganan |
| :--- | :--- |
| Gaya nota terasa seperti hiasan | Dibatasi pada panel form; dinilai di langkah 3 sebelum diterapkan ke halaman lain |
| Perubahan menyentuh semua halaman | Satu commit per langkah, props dari server tidak berubah kecuali dashboard |
| Bertentangan dengan `docs/plan-fe` | Rencana ini menggantikan bagian identitas visualnya; catatan ditambahkan di dokumen lama |
