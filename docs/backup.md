# Backup dan Pemulihan

Ada dua hal yang harus disimpan, dan keduanya perlu dari waktu yang berdekatan:

1. **Database PostgreSQL**, tempat semua transaksi.
2. **Folder `storage/`**, tempat lampiran dokumen.

Simpan juga `APP_KEY` dari `.env` di pengelola kata sandi. Tanpa kunci itu, verifikasi dua langkah semua pengguna harus dibuat ulang.

## Backup

`pg_dump` harus sama atau lebih baru dari versi server PostgreSQL.

```sh
tanggal=$(date +%F)
pg_dump -Fc "$DATABASE_URL" > "erp-$tanggal.dump"
tar czf "erp-$tanggal-storage.tar.gz" storage
```

Jalankan setiap malam lewat cron, dan salin hasilnya ke mesin lain. Backup di mesin yang sama ikut hilang saat mesinnya rusak.

## Pemulihan

Pulihkan ke database **baru**, periksa, baru arahkan aplikasi ke sana. Jangan menimpa database yang masih dipakai.

```sh
createdb erp_pulih
pg_restore --exit-on-error --no-owner -d erp_pulih erp-2026-12-29.dump
DATABASE_URL=postgres://…/erp_pulih ./erp erp:reconcile
tar xzf erp-2026-12-29-storage.tar.gz
```

`erp:reconcile` harus menjawab `everything matches` untuk setiap perusahaan. Setelah itu ubah `DATABASE_URL` di `.env` dan jalankan ulang aplikasinya.

## Latihan

Ulangi pemulihan di atas setiap bulan. Backup yang belum pernah dipulihkan belum tentu bisa dipakai.

Latihan terakhir: 2026-12-29, PostgreSQL 18, data contoh. Jumlah baris jurnal, total debit, dokumen, dan jejak audit sama persis dengan aslinya, dan rekonsiliasi cocok. Yang dilatih hanya database, belum folder `storage/`.
