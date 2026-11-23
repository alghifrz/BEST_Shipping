# ADR-0001: Modular monolith

Status: Diputuskan
Tanggal: 2026-11-13

## Konteks

63 tugboat terdaftar, sekitar 30 laporan per hari. Satu submit Daily Report memicu penyimpanan laporan, update RH, hitung ulang PMS, flag, dan draft downtime. Tim kecil dan akan diserahkan ke BEST untuk maintenance.

## Keputusan

Satu aplikasi Go dengan modul terpisah (package per modul), satu deploy, plus mode worker dari binary yang sama.

## Alasan

- Beban kecil; microservices tidak memberi manfaat teknis.
- Efek submit bisa berjalan dalam satu transaksi database.
- Satu codebase, satu deploy, debugging lebih sederhana.
- Brief menuntut konsistensi kuat (audit, koreksi RH, penguncian bulan).

## Konsekuensi

- Batas modul harus dijaga: modul tidak membaca tabel modul lain, hanya memanggil service-nya. Hanya `dashboard` yang query lintas tabel (baca saja).
- Bila satu modul kelak perlu dipisah, jalannya terbuka karena batas sudah jelas.
