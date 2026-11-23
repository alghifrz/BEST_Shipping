# Pertanyaan terbuka

Hal yang belum diputuskan. Agent dan developer: jangan menebak; tulis asumsi eksplisit, isolasi di satu tempat, dan tautkan ke butir di sini.

Status: Terbuka, Ditunda, Terjawab.

| ID | Pertanyaan | Dampak | Status |
| --- | --- | --- | --- |
| Q-1 | Apakah OVMS punya API atau export? Jika ada, input RH mesin dan purifier bisa diotomatisasi. | Modul `rh` dan `ovms` fase berikutnya | Ditunda |
| Q-2 | Aturan pemetaan periode OVMS 10:00 sampai 10:00 ke tanggal kalender. Brief merujuk Bab 5 yang tidak ada di dokumen yang diterima. | Modul `ovms` (OV-2, OV-3) | Ditunda |
| Q-3 | Struktur Downtime Analysis (TB Master, BG Master, query). Brief 4.6 hanya "Sesuai Excel". | Modul `downtime`, WDR-downtime | Ditunda |
| Q-4 | Apakah riwayat Excel lama (Database sekitar 700 baris, PMS bulan lalu) diimpor? Brief menargetkan riwayat minimal 5 tahun (ST-5). | Impor data, migrasi | Ditunda |
| Q-5 | Format nomor WDR otomatis. | Modul `wdr` | Ditunda |
| Q-6 | Budget dan provider WhatsApp Business API. | Modul `notify` (DR-8) | Ditunda |
| Q-7 | Lokasi hosting: cloud atau server BEST; kebijakan data residency. Jawaban staging: **IDCloudHost Cloud VPS** + Docker Compose + Caddy (lihat `deploy/IDCLOUDHOST.md`). Data residency / server BEST untuk production masih terbuka. | Deployment | Terjawab sebagian |
| Q-8 | Status NDA dengan BEST. Sebelum selesai, tidak ada data asli di repo. | Seluruh proyek | Terbuka |
| Q-9 | Jumlah user dan rencana pertumbuhan armada (di luar 63 tugboat). | Kapasitas | Ditunda |
| Q-10 | Daftar lengkap template PMS Engine dan Deck per jenis mesin (isi pekerjaan dan interval). Perlu file PMS versi anonim. | Modul `pms`, master | Ditunda |
| Q-11 | Tiga akun MVP: apakah 1 admin dan 2 KKM? Satu KKM satu kapal? Jawaban: ya, 1 admin dan 2 KKM, satu KKM satu kapal. | Seed dan penugasan kapal | Terjawab |
| Q-12 | Isi notifikasi PMS bulanan. Jawaban: harus ada daftar pekerjaan dan daftar yang diisi KKM, jadi MVP memakai checklist PMS bulanan. Tanggal 1 pukul 08:00 WIB masih asumsi. | Checklist PMS MVP | Terjawab sebagian |
| Q-13 | Apakah RH tetap ada di form Daily Report MVP? Jawaban: ya, tetap ada, angka opsional. | Form dan skema `daily_reports` | Terjawab |
| Q-14 | Apakah Raditya menyetujui scope MVP yang lebih kecil dari brief? Jawaban: ya, budget terbatas, MVP dipresentasikan ke tim BEST dulu. | Ekspektasi klien | Terjawab |
| Q-15 | Daftar pekerjaan PMS bulanan yang sebenarnya (dari file PMS Engine). Sampai ada file anonim, seed memakai pekerjaan dummy. Apakah satu daftar untuk semua kapal cukup di MVP? | Seed `pms_task_templates` | Terbuka |

## Cara memakai

- Jika slice menyentuh pertanyaan terbuka, kerjakan bagian yang tidak bergantung padanya dan tandai bagian lain dengan `TODO(Q-<id>)`.
- Saat pertanyaan terjawab, ubah status, catat jawabannya di sini, dan perbarui `domain-rules.md` serta ADR bila perlu.
