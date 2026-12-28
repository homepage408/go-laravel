# Rencana: Fase 1a, Hak Akses dan Perusahaan Aktif

Status: `done` (2026-12-29). Digabung ke [rilis 1](rilis-1.md). Izin diperiksa oleh middleware di rute, bukan policy di bawah model.

## Tujuan

Setiap pengguna hanya dapat melihat dan melakukan hal yang diizinkan perannya, di perusahaan yang diberikan kepadanya. Memenuhi CORE-02, sebagian CORE-04, dan CORE-05 di [PRD](../../prd.md).

**Masalah sekarang:** semua pengguna yang login dapat membuka dan mengubah semua modul. Tabel peran sudah ada tetapi tidak dipakai, dan perusahaan `DEFAULT` tertulis tetap di setiap handler.

**Di luar cakupan (fase 1b dan seterusnya):** cabang aktif, halaman perusahaan dan cabang, ubah dan nonaktifkan master data, nomor dokumen, persetujuan bertingkat, impor data, 2FA.

## Desain

**Izin.** Nama izin ditulis di kode, misalnya `product.view`, `product.manage`, `inventory.view`, `inventory.post`, `inventory.view_cost`, `partner.manage`, `user.manage`, `audit.view`. Policy ditulis di bawah modelnya, sesuai konvensi repo.

**Peran.** Sepuluh peran di PRD bagian 3 beserta izinnya ditetapkan di kode dan disinkronkan ke database oleh seeder. Satu pengguna boleh memegang beberapa peran.

**Perusahaan aktif.** Disimpan di session. Middleware memeriksa di setiap permintaan bahwa pengguna masih punya peran di perusahaan itu, lalu menaruh perusahaan dan izinnya di context. Handler membaca dari context, bukan lagi `DEFAULT`. Pengguna dengan beberapa perusahaan dapat berpindah dari menu.

**Penolakan.** Tanpa izin menghasilkan `403`. Data milik perusahaan lain menghasilkan `404`, supaya keberadaannya tidak terungkap. Pengguna tanpa peran melihat halaman yang menjelaskan harus menghubungi administrator.

**Harga untuk Staf Gudang.** Tanpa `inventory.view_cost`, server tidak mengirim harga rata-rata, nilai stok, maupun harga pokok. Menyembunyikan kolom di browser saja tidak cukup.

Aturan bisnisnya: Staf Gudang yang mencatat barang masuk tidak mengisi harga, jadi barang masuk manual memerlukan `inventory.view_cost`. Barang masuk biasa akan lewat GRN di fase 3.

**Jejak audit.** Perubahan pengguna, peran, dan master data tercatat dalam transaksi yang sama: pelaku, waktu, nilai lama, dan nilai baru. Trigger database menolak ubah dan hapus pada `audit_logs`.

**Pilihan utama:** peran ditetapkan di kode, bukan disusun bebas lewat halaman. Lebih sederhana, dapat dites, dan pemisahan tugas tetap terjaga. Kekurangannya, mengubah isi peran memerlukan perubahan kode.

## Langkah

Setiap langkah menjadi satu commit dan menyertakan test.

1. **Database dan perintah**
   - Migrasi `user_roles`: kunci `id` dan aturan unik, supaya nanti mendukung peran per cabang. Tambah `users.deactivated_at`, nama pelaku di `audit_logs`, dan trigger-nya.
   - Seeder untuk izin dan sepuluh peran.
   - Perintah `user:grant` untuk memberi peran, dan `user:create` menanyakan peran.
   - *Lulus jika:* migrasi berjalan di database yang sudah berisi data, pada PostgreSQL 16 dan 18.
2. **Perusahaan aktif dan izin di context**
   - *Lulus jika:* `DEFAULT` hanya tersisa di seeder dan perintah; mencabut peran langsung berlaku di permintaan berikutnya.
3. **Policy di semua handler**, termasuk dasbor dan harga.
   - *Lulus jika:* satu test berbentuk tabel memeriksa setiap rute terhadap setiap peran, dan gagal bila ada rute baru yang belum didaftarkan.
4. **Halaman Pengguna:** daftar, tambah, atur peran, nonaktifkan.
   - Administrator tidak dapat mengubah peran sendiri. Kombinasi peran yang melanggar [pemisahan tugas](../erp/aturan-bisnis.md#7-pemisahan-tugas) ditampilkan sebagai peringatan dan tercatat.
   - Pengguna yang dinonaktifkan langsung keluar dari semua perangkat.
5. **Halaman Jejak Audit**, hanya baca, untuk Auditor dan Super Admin.
6. **Menu dan tombol mengikuti izin**, ditambah pemilih perusahaan.

## Risiko

| Risiko | Penanganan |
| :--- | :--- |
| **Pengguna yang sudah ada terkunci**, karena belum punya peran | Setelah migrasi, jalankan `user:grant` untuk akun Anda. Perintah lengkapnya ditulis di hasil kerja, dan peran tidak diberikan otomatis |
| Ada rute yang lupa dilindungi | Test tabel di langkah 3 |
| Super Admin tidak bisa mencatat transaksi (sesuai PRD) | Beri peran tambahan pada akun yang sama selama project masih dikerjakan sendiri |
| Trigger audit menghalangi hapus perusahaan atau pengguna | Disengaja: keduanya dinonaktifkan, bukan dihapus |

**Batal:** setiap langkah dapat di-revert. Migrasi repo ini hanya maju, jadi pembatalan skema memakai migrasi baru. Kolom lama tidak dihapus.

## Yang perlu diputuskan

1. Peran ditetapkan di kode (usulan), atau dapat disusun lewat halaman?
2. Pelanggaran pemisahan tugas cukup diperingatkan (usulan), atau ditolak?
