# ADR-0013: PMS Deck berbasis kategori dan interval

Status: Diputuskan
Tanggal: 2026-11-29

## Konteks

Checklist Deck bulanan lama tidak mewakili jadwal pekerjaan sebenarnya. Sumber operasional memiliki 21 kategori dan 84 pekerjaan dengan interval harian, mingguan, dua mingguan, bulanan, tiga bulanan, enam bulanan, dan tahunan.

Data sumber adalah data BEST dan tidak boleh disimpan di Git selama status NDA belum jelas.

## Keputusan

- PMS Deck memakai model yang sama dengan PMS Engine: `pms_equipment_types`, `pms_task_templates`, `vessel_equipment`, dan `pms_executions`.
- `pms_equipment_types.department` membedakan kategori `engine` dan `deck`.
- Interval dua mingguan memakai `WEEKS(2)`. Interval tiga, enam, dan dua belas bulan memakai `MONTHS(n)`.
- Status dan batas berikutnya dihitung saat dibaca dari eksekusi aktif terakhir.
- KKM memilih satu dari 21 kategori, mengubah checkbox sebagai draft, lalu menyimpan satu kategori. Checkbox dapat dibatalkan sebelum disimpan; pembatalan eksekusi tersimpan memakai `voided_at`.
- Template berlaku untuk semua kapal aktif.
- Checklist bulanan lama tidak lagi dibuat. Tabel dan riwayatnya tidak dihapus.
- Data kategori dan pekerjaan diimpor dari CSV eksternal melalui `cmd/import-deck-pms`. File sumber dan CSV tidak disimpan di repository.

## Konsekuensi

- Penambahan kapal baru memerlukan importer Deck dijalankan ulang agar 21 kategori dibuat untuk kapal tersebut.
- Koreksi eksekusi tetap memakai mekanisme append-only atau `voided_at`.
- Admin monitoring kategori Deck dapat memakai endpoint baca dengan parameter kapal; UI admin lanjutan tetap slice terpisah.
