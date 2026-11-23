# PROJECT_CONTEXT.md

> **Scope saat ini:** isi dokumen ini adalah visi jangka panjang dari brief BEST. Yang dikerjakan sekarang hanya [docs/knowledge/mvp.md](docs/knowledge/mvp.md). Rule `.cursor/rules/05-mvp-scope.mdc` menang bila bertentangan soal apa yang dibangun sekarang.

Konteks proyek untuk manusia dan AI. Sumber utama: brief "Brief Kebutuhan & Alur Kerja Sistem - Draft 2.0" dari Raditya Demas (Divisi Technical PT BEST Shipping Lines) kepada Diuk Solution, 6 November 2026.

## Pihak

- Klien: PT BEST Shipping Lines, Divisi Technical. Penyusun brief: Raditya Demas.
- Pembuat: Diuk Solution.
- Pengguna: KKM (Kepala Kamar Mesin) di kapal, admin kantor, technical team.

## Masalah yang diselesaikan

Data teknik tersebar di beberapa file Excel (Daily Report PM, PMS Engine, PMS Deck, OVMS Purifier) dan WDR kertas. Kapal mengisi informasi yang hampir sama di lebih dari satu tempat. Admin kantor memindahkan data manual dari grup WhatsApp ke Excel, menduplikasi sheet tiap bulan, dan menghitung hari purifier tidak dipakai secara manual. WDR tidak terstruktur dan tidak terhubung ke downtime.

## Tujuan

1. KKM mengisi satu form per hari. Data mengalir ke PMS, dashboard, dan analisis downtime.
2. Laporan tetap masuk walau RH tidak terbaca (indikator macet atau error). Kantor melengkapi kemudian.
3. Kantor bisa mengoreksi data dan setiap koreksi tercatat (siapa, kapan, sumber).
4. Semua tersimpan permanen. Riwayat per kapal, bulan, dan tahun bisa dibandingkan.
5. Semua modul saling terhubung.

## Cakupan

- 63 tugboat terdaftar di List Tugboat & Barge. 30 kapal tercatat di dashboard Daily Report saat ini.
- Modul: Master Data, Daily Report, Running Hours, PMS Engine dan Deck, OVMS Purifier, Downtime Analysis, Arsip WDR, Dashboard, Penyimpanan dan Riwayat.

## Alur harian yang diinginkan

1. KKM membuka web di HP, login, mengisi satu form Daily Report: info umum, RH ME dan AE, checklist 9 item, status operasional, dan tugas PMS yang jatuh tempo (sudah muncul otomatis, tinggal dicentang). Lalu kirim.
2. Sistem menyimpan laporan, menambah RH kumulatif, menghitung ulang jatuh tempo PMS, mencatat tugas PMS selesai, dan menaikkan flag bila ada item "Kurang Baik" atau kapal "Tidak bisa berlayar".
3. Jika hour meter macet atau error, KKM memilih "Tidak terbaca", menulis alasan, dan tetap mengirim. RH ditandai "Menunggu verifikasi kantor".
4. Admin kantor membuka daftar "RH perlu dilengkapi", membaca RH dari web OVMS, dan memasukkannya. Status menjadi "Dikoreksi kantor - sumber OVMS" dan PMS dihitung ulang.
5. Admin kantor menginput RH purifier dan Position (SL atau STBY) per kapal per hari. Sistem memberi flag merah atau kuning dan catatan otomatis.
6. Jika ada temuan atau kerusakan, sistem membuat draft event downtime yang terhubung ke laporan harian.
7. Setelah perbaikan, technical team mengunggah WDR dan mengisi data intinya. WDR dikaitkan ke event downtime, durasi dan waktu tunggu parts dihitung, event ditutup.
8. Dashboard terbarui otomatis. Notifikasi dikirim untuk laporan belum masuk, PMS overdue, dan flag purifier.

Berkala: mingguan peninjauan kapal belum lapor dan PMS overdue; bulanan rekap otomatis dan penguncian data; tahunan perbandingan tahun ke tahun.

## Keputusan arsitektur (ringkas)

- Modular monolith Go; binary dipisah (`cmd/server`, `cmd/worker`, `cmd/migrate`, `cmd/seed`) dari codebase yang sama; satu image Docker, perintah berbeda.
- PostgreSQL untuk data transaksi. Object storage S3-compatible untuk foto dan WDR (ditunda pasca-MVP).
- React dengan PWA offline-first untuk KKM (offline penuh ditunda; MVP: draft di localStorage). Pengiriman laporan idempotent.
- RH sebagai ledger (pasca-MVP); di MVP RH hanya angka opsional pada Daily Report. Audit append-only. Soft delete saja.
- Status turunan (flag purifier, status PMS, dashboard) dihitung saat dibaca.
- Notifikasi WhatsApp lewat provider (menunggu keputusan budget). Web push sebagai cadangan. MVP: notifikasi di dalam aplikasi saja.

Detail di [docs/knowledge/architecture.md](docs/knowledge/architecture.md) dan [docs/knowledge/adr](docs/knowledge/adr).

## Cara kerja tim

Agile, bukan waterfall. Backlog dipotong vertikal (vertical slice). Slice 1: login dan seed 3 akun. Slice 2: Daily Report (di MVP, RH = kolom angka opsional, bukan ledger). Lihat [docs/knowledge/backlog.md](docs/knowledge/backlog.md) dan [docs/knowledge/mvp.md](docs/knowledge/mvp.md).

## Batasan dan peringatan

- NDA dengan BEST belum ditandatangani. Jangan memasukkan data asli ke repo. Pakai data dummy.
- Brief PDF memiliki beberapa kata yang rusak akibat find-and-replace, mis. "iwaya", "iwayat" yang kemungkinan berasal dari "riwayat". Baca sesuai konteks.
- Bagian 4.6 brief (Downtime Analysis) hanya berbunyi "Sesuai Excel". Struktur file TB Master dan BG Master belum terlihat.
- Brief merujuk "Bab 5" untuk aturan pemetaan periode OVMS 10:00 sampai 10:00, tetapi Bab 5 sampai 13 tidak ada di dokumen yang diterima.

## Glosarium

Lihat [docs/knowledge/glossary.md](docs/knowledge/glossary.md).

## Pertanyaan terbuka

Lihat [docs/knowledge/open-questions.md](docs/knowledge/open-questions.md).
