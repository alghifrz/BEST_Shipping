---
name: add-migration
description: Tambah migrasi PostgreSQL yang aman untuk BEST Fleet Monitoring (soft delete, audit, constraint, tanpa data asli). Pakai saat mengubah skema database.
---

# Tambah migrasi

## Langkah

1. **Tentukan perubahan.** Satu perubahan skema per file. Jangan mengedit migrasi yang sudah dipakai; buat yang baru.
2. **Beri nama berurutan.** `migrations/NNNN_deskripsi.sql` dengan bagian up dan down sesuai alat migrasi yang dikunci di Sprint 0.
3. **Terapkan konvensi.**
   - `timestamptz` untuk waktu, disimpan UTC (`created_at`, `updated_at`).
   - Primary key konsisten dengan skema yang ada.
   - Data bisnis: tambahkan `is_active` atau `archived_at`; jangan beri hak DELETE.
   - Tabel audit dan ledger RH: append-only, tanpa UPDATE dan DELETE untuk role aplikasi.
4. **Letakkan aturan di database.**
   - Unik (vessel_id, report_date) untuk Daily Report.
   - CHECK untuk enumerasi (status RH, status PMS, Position SL atau STBY).
   - Foreign key dalam modul yang sama.
5. **Indeks.** Hanya untuk kolom filter dan join yang jelas dipakai (kapal, tanggal, mesin). Ukur dengan `EXPLAIN`.
6. **Jangan simpan nilai turunan.** Flag purifier dan status PMS dihitung lewat query atau view.
7. **Seed.** Hanya data dummy. Tidak ada data asli BEST.
8. **Uji.** Jalankan up dan down di database kosong, lalu jalankan test integrasi. Pastikan migrasi aman diulang bila menyentuh data.
9. **Regenerasi sqlc** bila query atau skema berubah, dan commit hasilnya.

## Pemeriksaan

- Tidak ada DROP atau DELETE data bisnis tanpa alasan tertulis dan persetujuan.
- Migrasi besar tidak mengunci tabel lama lebih lama dari perlu.
- Perubahan skema yang memengaruhi aturan domain diperbarui di `docs/knowledge/domain-rules.md`.
