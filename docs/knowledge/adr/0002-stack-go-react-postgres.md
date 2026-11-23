# ADR-0002: Stack Go, React, PostgreSQL

Status: Diputuskan
Tanggal: 2026-11-13

## Konteks

Aplikasi data-heavy dengan banyak perhitungan turunan (RH, jatuh tempo PMS, flag purifier), input grid cepat, dan pemakaian di HP dengan sinyal lemah.

## Keputusan

- Backend Go (chi, pgx, sqlc, goose; nama library dikunci di Sprint 0).
- Database PostgreSQL.
- Frontend React dan TypeScript (Vite). PWA untuk KKM, satu codebase dengan web admin.
- Redis untuk queue dan cache (lihat ADR-0007).

## Alasan

- Go: preferensi dan keahlian tim Diuk Solution; satu binary memudahkan deploy.
- sqlc: query SQL ditulis tangan dan type-safe, cocok untuk perhitungan RH dan PMS di SQL.
- PostgreSQL: relasi kuat, window function, constraint unik untuk satu laporan per kapal per hari.
- PWA: tanpa app store, mendukung offline.

## Konsekuensi

- Perhitungan berat diutamakan di SQL, bukan di memori aplikasi.
- Library UI untuk grid (AG Grid) dan grafik (ECharts) diusulkan; tinjau lisensi AG Grid sebelum dikunci.
