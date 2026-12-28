# Rencana: Sisa Fase 0

Status: `done` (disetujui dan selesai 2026-12-29)

## Tujuan

Menutup [fase 0](../erp/roadmap.md#fase-0-perbaikan-fondasi): framework terbaru, uang tanpa `float64`, dan CI yang menjaga keduanya.

**Di luar cakupan:** hak akses, perusahaan aktif pengganti `DEFAULT`, dan ubah master data (fase 1). Tampilan ada di [desain-ui.md](desain-ui.md).

## Yang sudah diperiksa

- Rilis terbaru `go.laravel.com` adalah v0.7.0; project memakai v0.2.0.
- Upgrade langsung ke v0.7.0 dicoba di salinan sementara. Hanya satu error kompilasi: `models.User` belum memenuhi `auth.Authenticatable`. Setelah tiga method dari panduan ditambahkan, `go vet` dan seluruh test lulus.
- `float64` tersisa di `models/{master,operations,finance}.go` serta form produk dan pelanggan. Kolom databasenya sudah `decimal`, jadi tidak perlu migrasi.
- `numeric.Decimal` dikirim ke frontend sebagai string, jadi tipe TypeScript ikut berubah.
- Form produk dan pelanggan belum menolak harga atau limit negatif.

## Langkah

Setiap langkah menjadi satu commit.

1. **Upgrade ke v0.7.0**
   - Tambahkan `AuthIdentifier`, `AuthPassword`, dan `AuthRememberToken` di `models/user.go`.
   - Hapus pembatas login buatan sendiri di `handlers/auth/login.go`, karena `auth.Attempt` sejak v0.6.0 sudah membatasi lima percobaan per menit.
   - Baca semua bagian v0.3.0 sampai v0.7.0 di `docs/upgrade.md` dan cocokkan dengan kode.
   - *Lulus jika:* vet dan test lulus, dan ada test bahwa percobaan login keenam ditolak.
2. **Ganti `float64` dengan `numeric.Decimal`**
   - Ubah model, form, dan tipe TypeScript. Tambahkan batas minimal 0 dan maksimal 2 desimal pada harga dan limit kredit.
   - Pastikan satuan produk milik perusahaan yang sama, dan SKU ganda menghasilkan pesan validasi.
   - *Lulus jika:* `grep float64` pada kode aplikasi kosong; test membuktikan `0.10` tersimpan persis, serta harga negatif, satuan perusahaan lain, dan SKU ganda ditolak.
3. **CI di GitHub Actions**
   - `.github/workflows/ci.yml` untuk push dan PR ke `dev` dan `master`.
   - Job frontend: `npm ci`, `types:check`, `check`, `build`. Job backend dengan PostgreSQL 18: `gofmt`, `go vet`, `go test`.
   - Izin token hanya `contents: read`; action dikunci ke commit SHA; tanpa secret.
   - *Lulus jika:* workflow hijau di GitHub setelah push.

## Risiko

| Risiko | Penanganan |
| :--- | :--- |
| Framework masih beta dan dapat berubah lagi | Versi terkunci di `go.mod`; upgrade adalah commit terpisah yang bisa di-revert |
| Perilaku berubah walau test lulus | Uji manual login, logout, dan setiap halaman setelah langkah 1 |
| PostgreSQL di CI (18) lebih baru dari server lokal (16) | Terbukti berguna: CI menemukan kode error `23001` yang tidak muncul di versi 16 |
