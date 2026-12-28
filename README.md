# ERP

ERP untuk usaha dagang di Indonesia: pembelian, penjualan, stok, kas dan bank, pajak, dan pembukuan. Dibuat dengan [Laravel for Go](https://laravel.com/go/docs), React, dan PostgreSQL.

- [Panduan pakai](docs/panduan.md)
- [Backup dan pemulihan](docs/backup.md)
- [Rencana rilis 1](docs/plans/rilis-1.md), [PRD](prd.md), dan [keputusan](docs/erp/keputusan.md)

## Menjalankan di komputer sendiri

Perlu Go (versi di `go.mod`), Node.js 22, dan PostgreSQL 16 atau lebih baru.

```sh
cp .env.example .env          # lalu isi DATABASE_URL
npm ci
go run . key:generate
go run . migrate
go run . db:seed erp          # perusahaan DEFAULT, bagan akun, pajak, dan peran
npm run build
```

Buat administrator pertama:

```sh
go run . user:create
go run . user:grant anda@example.com super-admin
```

Jalankan, lalu buka http://localhost:8000:

```sh
go run . serve
```

### Mencoba dengan data contoh

```sh
go run . erp:demo
```

Perintah ini membuat perusahaan terpisah, PT Kopi Demo, dengan dua bulan transaksi dan satu pengguna untuk setiap peran. Kata sandinya acak dan hanya ditampilkan sekali. Perintah ini menolak berjalan jika `APP_ENV=production`.

## Menjalankan untuk dipakai sungguhan

```sh
npm ci && npm run build && go build -o erp .
./erp migrate
```

Tiga proses harus terus berjalan, misalnya sebagai layanan systemd:

| Perintah | Gunanya |
| --- | --- |
| `./erp serve` | Aplikasi web |
| `./erp queue:work` | Menyiapkan ekspor laporan yang panjang |
| `./erp schedule:work` | Rekonsiliasi harian dan menghapus ekspor lama |

Atur `APP_ENV=production`, `APP_DEBUG=false`, dan `APP_URL` ke alamat HTTPS. Pasang [backup harian](docs/backup.md) sebelum data pertama masuk.

## Perintah

| Perintah | Gunanya |
| --- | --- |
| `user:create` | Membuat pengguna |
| `user:grant EMAIL PERAN [PERUSAHAAN]` | Memberi peran |
| `erp:demo` | Membuat perusahaan contoh |
| `erp:reconcile` | Mencocokkan akun kontrol dengan dokumennya sekarang juga |

## Pengembangan

```sh
go test ./...
go vet ./...
npm run check
npm run types:check
```
