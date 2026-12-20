# Rencana Implementasi Fitur Login (Authentication)

Dokumen ini berisi rencana implementasi fitur login lengkap untuk aplikasi Laravel for Go (`go.laravel.com v0.2.0`) dengan frontend Inertia v3 + React + TypeScript + Tailwind CSS v4.

## Prinsip & Skill Acuan
- **`auth-and-authorization`**: Menggunakan `auth.Session[models.User]{}` yang sudah terdaftar, `models.CurrentUser(r)`, route name `"login"`, rate limiting pada endpoint login, serta menjaga `json:"-"` pada field sensitif.
- **`validation-and-input`**: Menggunakan typed input struct dengan `r.Validate[T]()` dan `validation.For(...)`.
- **`inertia-frontend`**: Menggunakan `inertia.Render`, shared props di `bootstrap/app.go`, komponen `<Form>` dan `<Link>` dari `@inertiajs/react`, serta Tailwind CSS v4.
- **`writing-laravel-go-apps`**: Mengacu pada dokumentasi resmi `go.laravel.com v0.2.0` untuk API auth, routing, dan middleware.
- **`testing-laravel-go-apps`**: Menggunakan `tests.New(t)` untuk HTTP feature test.

---

## Tahap 1: Database dan Model User

### Tujuan
Memastikan skema database, model `User`, factory, dan seeder siap digunakan untuk autentikasi tanpa membuat ulang struktur yang sudah ada.

### Kondisi Saat Ini (Sudah Tersedia)
- `models/user.go` sudah memiliki struct `User` (`ID`, `Name`, `Email`, `EmailVerifiedAt`, `Password` dengan `json:"-"`, `RememberToken` dengan `json:"-"`, `CreatedAt`, `UpdatedAt`) serta fungsi `CurrentUser(ctx)`.
- `database/migrations/0001_01_01_000000_create_users_table.go` sudah tersedia.
- `database/factories/user.go` sudah tersedia.

### File yang Akan Dibuat atau Diubah
- **Diubah (Opsional):** `database/seeders/seeders.go` — Menambahkan seeder akun demo (misalnya `test@example.com`) hanya jika diperlukan untuk pengujian lokal.

### Kriteria Selesai & Verifikasi
- Model `User` memiliki field autentikasi yang diperlukan dan field sensitif (`Password`, `RememberToken`) bertag `json:"-"`.
- Migrasi dan seeder (jika ditambahkan) dapat dijalankan tanpa error melalui `go run . migrate` / `go run . db:seed`.

---

## Tahap 2: Backend Authentication dan Session Management

### Tujuan
Menyediakan endpoint `GET /login` dan `POST /login` beserta validasi input, verifikasi kredensial, manajemen session, rate limiting, dan guest middleware.

### File yang Akan Dibuat atau Diubah
- **Dibuat:** `handlers/auth/login.go`
  - `Show(r *web.Request) *web.Response`: Merender halaman `Auth/Login` via `inertia.Render`.
  - `Store(r *web.Request) *web.Response`: Memvalidasi `email`, `password`, dan `remember` menggunakan `r.Validate`, melakukan autentikasi via `auth.Attempt`, lalu redirect ke `/dashboard` (atau intended URL).
- **Diubah:** `routes/web.go`
  - Mendaftarkan `GET /login` dengan `.Name("login")` dan `POST /login` di dalam grup middleware guest serta rate limiter.
- **Diubah:** `bootstrap/app.go`
  - Memperbarui fungsi `share(r)` untuk membagikan `auth: inertia.Props{"user": models.CurrentUser(r)}` ke seluruh halaman Inertia.

### Kriteria Selesai & Verifikasi
- `go vet ./...` dan `go build ./...` berhasil tanpa error.
- `go run . route:list` menampilkan route `GET /login` (named `login`) dan `POST /login`.
- Request `POST /login` dengan kredensial valid mengembalikan redirect (302/303) dan menyimpan session user; kredensial invalid mengembalikan error validasi.

---

## Tahap 3: Login Page dan Frontend Integration

### Tujuan
Membangun tampilan halaman login menggunakan React, TypeScript, Inertia `<Form>`, dan Tailwind CSS v4 yang terintegrasi dengan shared props `auth.user`.

### File yang Akan Dibuat atau Diubah
- **Dibuat:** `resources/js/types/index.ts`
  - Mendefinisikan tipe `User` dan `SharedProps` (`name`, `status`, `auth.user`).
- **Dibuat:** `resources/js/layouts/AuthLayout.tsx`
  - Layout terpusat untuk halaman autentikasi (card container, logo/nama aplikasi, dukungan dark mode jika relevan).
- **Dibuat:** `resources/js/pages/Auth/Login.tsx`
  - Form login dengan input `email`, `password`, checkbox `remember`, tampilan error validasi per field, status flash message, dan indikator `processing` menggunakan `<Form>` dari `@inertiajs/react`.

### Kriteria Selesai & Verifikasi
- `npm run types:check` lolos tanpa error TypeScript.
- `npm run check` lolos tanpa error lint/format.
- `npm run build` berhasil membangun aset produksi.
- Halaman `/login` tampil rapi di browser dan menampilkan error validasi saat form dikirim kosong atau dengan kredensial salah.

---

## Tahap 4: Protected Dashboard dan Logout

### Tujuan
Menyediakan halaman terproteksi setelah login (`/dashboard`) dan fitur logout (`POST /logout`) yang aman.

### File yang Akan Dibuat atau Diubah
- **Dibuat:** `handlers/dashboard/dashboard.go`
  - `Show(r *web.Request) *web.Response`: Merender halaman `Dashboard` untuk user yang sudah login.
- **Diubah:** `handlers/auth/login.go` (atau dibuat `handlers/auth/logout.go`)
  - `Destroy(r *web.Request) *web.Response`: Memanggil `auth.Logout(r)` dan redirect ke `/login` atau `/`.
- **Diubah:** `routes/web.go`
  - Mendaftarkan `GET /dashboard` dan `POST /logout` di dalam grup middleware auth.
- **Dibuat:** `resources/js/layouts/AppLayout.tsx`
  - Layout aplikasi untuk user terautentikasi (navbar dengan nama user dan tombol Logout menggunakan `<Link method="post">` atau `<Form>`).
- **Dibuat:** `resources/js/pages/Dashboard.tsx`
  - Halaman dashboard sederhana yang menampilkan informasi user yang sedang login.

### Kriteria Selesai & Verifikasi
- Mengakses `/dashboard` sebagai guest otomatis diarahkan ke `/login`.
- Setelah login berhasil, user diarahkan ke `/dashboard` dan melihat data user.
- Klik tombol Logout mengakhiri session dan mengarahkan user keluar dari `/dashboard`.
- `npm run types:check`, `npm run check`, dan `npm run build` lolos.

---

## Tahap 5: Automated Testing dan Security Review

### Tujuan
Memastikan seluruh alur autentikasi teruji secara otomatis dan memenuhi standar keamanan dasar.

### File yang Akan Dibuat atau Diubah
- **Dibuat:** `tests/feature/auth_test.go`
  - Test guest dapat mengakses `GET /login`.
  - Test user dapat login dengan kredensial valid dan diarahkan ke `/dashboard`.
  - Test login gagal dengan password salah atau input tidak valid.
  - Test guest diarahkan ke `/login` saat mengakses `/dashboard`.
  - Test user yang sudah login dapat melakukan `POST /logout` dan session terhapus.

### Kriteria Selesai & Verifikasi
- `go test ./...` (termasuk `go test ./tests/feature -run Auth`) seluruhnya lolos.
- `go vet ./...` lolos tanpa peringatan.
- Security checklist terpenuhi:
  - `Password` dan `RememberToken` tetap menggunakan `json:"-"` dan tidak pernah bocor ke Inertia props.
  - Endpoint `POST /login` dilindungi rate limiting.
  - Route terproteksi menggunakan middleware auth, bukan pengecekan manual di dalam handler.
  - CSRF protection aktif melalui Inertia dan middleware web bawaan.
