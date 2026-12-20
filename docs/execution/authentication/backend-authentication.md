# Execution Log: Backend Authentication

Tanggal: 2026-12-06

## File yang Dibuat atau Diubah
- **Dibuat:** `handlers/auth/login.go`
  - `Show`: Render halaman `Auth/Login` via `inertia.Render`.
  - `Store`: Validasi typed struct `Login` (`email`, `password`, `remember`), rate limiting 5 percobaan per menit (`rate.PerMinute(5)`), verifikasi kredensial dengan `auth.Attempt`, dan redirect ke route `dashboard`.
  - `Destroy`: Logout session via `auth.Logout(r)` dan redirect ke route `login`.
- **Diubah:** `bootstrap/app.go`
  - Menambahkan `auth.user` (`models.CurrentUser(r)`) ke `share(r)`.
- **Diubah:** `routes/web.go`
  - Menambahkan `GET /login` (`.Name("login")`) dan `POST /login`.
  - Menambahkan grup route terproteksi `auth.Authenticate{}` untuk `GET /dashboard` (`.Name("dashboard")`) dan `POST /logout` (`.Name("logout")`).
- **Dibuat:** `tests/feature/auth_test.go`
  - `TestLoginPageRendersForGuest`
  - `TestUserCanLoginWithValidCredentials`
  - `TestUserCannotLoginWithInvalidPassword`
  - `TestGuestIsRedirectedFromProtectedRoute`
  - `TestAuthenticatedUserCanLogout`

## Hasil Verifikasi
- `go vet ./...`: **Lolos** tanpa error atau peringatan.
- `go test -v ./tests/feature -run "TestLoginPageRendersForGuest|..."`: **Kompilasi berhasil**, namun eksekusi test gagal karena `DATABASE_URL` belum dikonfigurasi di environment (`RefreshDatabase needs a database: set DATABASE_URL, such as postgres://postgres@127.0.0.1/laravel`).
