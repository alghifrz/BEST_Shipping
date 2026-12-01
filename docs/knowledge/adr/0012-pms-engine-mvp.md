# ADR-0012: PMS Engine di MVP

Status: Diputuskan
Tanggal: 2026-11-28

## Konteks

ADR-0011 membatasi PMS MVP ke checklist bulanan saja. Tim memperluas scope: PMS Engine (interval harian/mingguan/bulanan/2 bulanan dan berbasis jam) masuk MVP agar presentasi mencerminkan daftar pekerjaan Engine yang sebenarnya (PM-1 sebagian, PM-2, PM-5, PM-7 sebagian). Keputusan checklist Deck lama kemudian digantikan oleh ADR-0013.

## Keputusan

- Model data Engine di modul `pms`: `pms_equipment_types`, `pms_task_templates` (interval + advisory), `vessel_equipment`, `pms_executions` (append-only; koreksi = baris baru atau `voided_at`).
- Tabel template checklist bulanan lama diganti nama menjadi `pms_monthly_task_templates` agar nama `pms_task_templates` dipakai Engine.
- Status jatuh tempo dihitung saat dibaca (fungsi murni di `internal/pms/due`, zona WIB); tidak disimpan. RH terkini dibaca lewat interface kecil yang diimplementasi modul `dailyreport`, bukan query langsung ke tabelnya.
- Job bulanan **akan** diubah (prompt terpisah) menjadi notifikasi ringkasan `"N tugas jatuh tempo bulan ini"` dari service `pms`, bukan membuat baris checklist. Kode scheduler belum diubah di slice ini.
- UI dan endpoint pencatatan/tampil Engine tersedia untuk KKM: pilih kategori peralatan, lihat status per interval, dan catat eksekusi. Deck, matriks, dan centang Daily Report tetap di luar model Engine MVP.
- Perubahan checkbox disimpan per kategori melalui tombol "Simpan checklist"; uncheck eksekusi tersimpan memakai `voided_at` dan audit.

## Alasan

- Checklist bulanan tidak cukup untuk interval jam dan kalender bergulir yang ada di daftar Engine.
- Due on read mengikuti ADR-0005 (status turunan tidak disimpan).
- Memisahkan rename tabel bulanan menghindari bentrok skema tanpa mematikan alur demo checklist yang sudah ada.
- Menunda ubah scheduler menjaga slice ini kecil dan bisa direview (data + aturan + seed dulu).

## Konsekuensi

- Seed Engine memuat teks sumber BEST di satu file (`internal/pms/seed/engine_templates.go`) dengan `TODO(Q-8, Q-15)`; NDA masih terbuka (Q-8).
- Asumsi jatuh tempo (pekan, ambang 10%, MONTHS bergulir, baseline kosong) ditulis di Q-16 sampai Q-19.
- ADR-0011 tetap berlaku untuk penundaan Redis, WhatsApp, RH ledger, dll.; bagian "PMS hanya checklist bulanan" digantikan oleh keputusan ini untuk Engine.
- Checklist bulanan lama tidak lagi dibuat setelah ADR-0013. Monitoring Engine untuk admin tetap slice terpisah.
