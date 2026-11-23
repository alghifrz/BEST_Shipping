# ADR-0007: Redis dan worker untuk job asinkron

Status: Diputuskan
Tanggal: 2026-11-13

## Konteks

Beberapa pekerjaan tidak boleh menahan request pengguna: hitung ulang PMS setelah koreksi RH, rekap bulanan, kompres foto, notifikasi terjadwal, dan backup.

## Keputusan

Redis sebagai broker dan cache, library queue asynq (usulan), worker berjalan dari binary yang sama dengan mode berbeda.

## Alasan

- Pemisahan beban berat dari jalur request.
- Satu codebase dan satu image Docker.

## Konsekuensi

- Job harus idempotent karena bisa diulang.
- Satu komponen tambahan yang dipantau dan di-backup bila memuat data penting. Data bisnis tetap di PostgreSQL; Redis hanya antrean dan cache.
